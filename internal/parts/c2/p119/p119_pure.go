//go:build !arm64 && !amd64

package p119

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p118"
	"unsafe"
)

func Fn1064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, w, aP, x, y, K, z, L, A, N, B, O, aQ, aR, P int32
	var aS, Q, aT, R, i, S, aU, T, aV, U, j, aW, C, aX, D, k int32
	var V, W, l, X, E, F, G, Y, H, Z, aY, aa, aZ, ab, I, a0 int32
	var ac, a1, ad, g, a2, ae, af, a3, a4, a5, d, e, a6, ag, ah, c int32
	var a7, ai, a8, a9, aj, ak, ba, al, bb, am, bc, bd, an, be, ao, bf int32
	var ap, bg, bh, aq, ar, as, at, J, au, f, n, av, aw, o, ax, ay int32
	var p, az, aA, q, aB, aC, aD, r, bi, bj, bk, s, aE, aF, t, aG int32
	var aH, u, aI, aJ, v, aK, aL, aM, h int32
	var aN, bl, bm int64
	_, _, _ = a2, a5, bk
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	w = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bl = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	a2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	ae = g + 6388
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto y
	}
	af = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, g+122245, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aM = m.G1
	Fn1025(m, aM+90292, 20, aM+2848)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, r+122245, b+32)
	a = m.M
	goto d
a:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ai == 0 {
		goto A
	}
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, ah)
	a = m.M
	aj = a8
B:
	ak = 0
	if ak <= aj {
		goto C
	}
	J = 26
q:
	au = m.G1
	Fn1025(m, au+90292, J, au+2848)
	a = m.M
	f = ak
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		h = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		h = f
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = f
	goto c
k:
	D = 0
	switch l2 + -2 {
	case 0:
		E = D
		F = D
		goto s
	case 1:
		W = D
		goto t
	case 2:
		goto D
	default:
		goto v
	}
l:
	aQ = m.G1
	aR = Fn1065(m, l3, l1+l2<<2, b+64, b+96, l2, x, aQ+92332)
	a = m.M
	if aR < 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 0 {
		i = P
		goto E
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto F
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
F:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	i = R
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		j = S
		goto G
	}
	aU = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < T {
		goto H
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = T + 1
H:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	j = U
G:
	if 1 < uint32(l2) {
		d = j
		e = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aW == 0 {
		aD = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		d = j
		e = i
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aX == 0 {
		aD = C
		goto p
	}
	d = j
	e = i
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto n
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto o
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if F != 0 {
		I = F
		goto O
	}
	aY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aa {
		goto P
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	I = ab
O:
	if E != 0 {
		d = E
		e = I
		goto a
	}
	a0 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ac {
		goto Q
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	d = ad
	e = I
	goto a
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	E = W
	F = l
	goto s
D:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	W = k
	goto t
w:
	ae = g + 6849
	goto x
y:
	af = 2
	goto z
A:
	a9 = m.Env.PyObject_SetAttr(m, c, ag, ah)
	a = m.M
	aj = a9
	goto B
C:
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if am == 0 {
		goto T
	}
	bc = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, e)
	a = m.M
	an = bc
U:
	if 0 <= an {
		goto V
	}
	J = 27
	goto q
T:
	bd = m.Env.PyObject_SetAttr(m, c, al, e)
	a = m.M
	an = bd
	goto U
V:
	be = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ap == 0 {
		goto W
	}
	bg = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, d)
	a = m.M
	aq = bg
X:
	if 0 <= aq {
		goto Y
	}
	J = 28
	goto q
W:
	bh = m.Env.PyObject_SetAttr(m, c, ao, d)
	a = m.M
	aq = bh
	goto X
Y:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		f = ar
		goto r
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	f = at
	goto r
}
func Fn1314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aF, b, O, o, P, x, Q, y, R, z, S, aG, aH, A, T int32
	var B, U, C, V, p, aI, aJ, aK, aL, aM, W, X, D, E, aN, F int32
	var G, h, i, aO, aP, aQ, aR, Y, j, d, Z, aS, aT, aU, c, aa int32
	var ab, aV, ac, ad, ae, af, ag, aW, H, aX, k, ah, ai, aY, aZ, a0 int32
	var aj, ak, e, al, q, am, a1, a2, an, I, ao, a3, J, ap, g, aq int32
	var K, a4, r, L, ar, f, s, as, at, au, av, aw, ax, l, t, a5 int32
	var a6, a7, u, ay, az, v, aA, aB, w, aC, aD, aE, n int32
	var a8, a9 int64
	_, _ = aK, a7
	N = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == N {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 11551
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+122245, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aE = m.G1
	Fn1256(m, aE+11326, 64, aE+2682)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11551
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+122245, b+32)
	a = m.M
	goto c
y:
	l = i + 2
	goto b
z:
	l = i + 3
	goto b
A:
	l = l2 + E
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
B:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if c == 0 {
		goto C
	}
	aV = m.G5
	if c != aV {
		goto D
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		f = ac
		goto g
	}
	ae = m.G5
	af = ad + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	r = ae
	L = af
E:
	if 1073741823 < L {
		f = r
		goto g
	}
	ar = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		f = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = r
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if j == 0 {
		n = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		n = f
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = f
	goto e
r:
	W = 3
	X = l2 & W
	if X == W {
		G = l2
		goto F
	}
	D = b + 80 + l2<<2
	E = 0
G:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN == 0 {
		goto A
	}
	F = E + 1
	if X^F != 3 {
		D = D + 4
		E = F
		goto G
	}
	G = l2 + F
F:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + G<<2
	i = G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		l = i
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto I
	}
	l = i + 1
	goto b
v:
	aL = m.G1
	aM = Fn1307(m, l3, P, b+64, b+80, l2, o, aL+11551)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto r
m:
	if l2 != 3 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aG = m.G1
	aH = Fn1307(m, l3, P, b+64, b+80, l2, o, aG+11551)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto r
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto n
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto o
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto z
	}
	Y = i + 4
	if Y != 3 {
		h = h + 16
		i = Y
		goto H
	}
	goto f
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = K
	L = a4
	goto E
a:
	aq = m.G1
	Fn1256(m, aq+11326, g, aq+2682)
	a = m.M
	K = 0
	goto k
l:
	al = m.Env.PyObject_IsInstance(m, c, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == -1 {
		goto P
	}
	if 1073741823 < q {
		goto s
	}
	am = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if a2&16 != 0 {
		goto t
	}
	an = m.Env.PySequence_List(m, c)
	a = m.M
	if an != 0 {
		K = an
		goto k
	}
	g = 77
	goto a
C:
	ak = m.G1
	Fn1256(m, ak+11326, 73, ak+2682)
	a = m.M
	f = 0
	goto g
D:
	ag = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[9])))
	H = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[10])))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aW, H, aX)
	a = m.M
	if k == 0 {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		e = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	e = k
	goto l
Q:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto u
	}
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, ai, aZ)
	a = m.M
	if a0 != 0 {
		goto R
	}
	g = 76
	goto a
u:
	aj = Fn1258(m, H)
	a = m.M
	if aj != 0 {
		e = aj
		goto l
	}
	g = 76
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
P:
	J = 76
	if 1073741823 < q {
		g = J
		goto a
	}
	ap = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		g = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = J
	goto a
t:
	I = m.Env.PyList_New(m, int32(1))
	a = m.M
	if I == 0 {
		g = 78
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c
	K = I
	goto k
}
func Fn1461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aH, b, I, x, y, J, z, K, A, L, B, aI, aJ, N, aK int32
	var O, aL, P, i, aM, C, aN, j, Q, D, E, R, F, S, aO, T int32
	var aP, U, g, aQ, V, W, aR, aS, aT, e, d, aU, aV, aW, k, X int32
	var aX, Y, Z, l, G, aY, aZ, a0, aa, ab, a1, a2, c, ac, ad, ae int32
	var af, a3, a4, n, ag, H, ah, ai, aj, ak, al, a5, am, a6, an, a7 int32
	var a8, ao, ap, aq, ar, o, as, f, p, at, au, q, av, aw, r, ax int32
	var ay, az, s, a9, ba, bb, t, aA, aB, u, aC, aD, v, aE, aF, aG int32
	var h int32
	var bc, bd int64
	_, _, _ = aQ, aT, bb
	w = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == w {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	aQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	V = g + 6388
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto y
	}
	W = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, g+122245, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aG = m.G1
	Fn1351(m, aG+90902, 130, aG+4081)
	a = m.M
	h = 0
c:
	m.G0 = b + 96
	return h
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+122245, b+32)
	a = m.M
	goto d
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto A
	}
	aU = m.G1
	aV = m.G6
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+50908)
	a = m.M
	o = 135
g:
	as = m.G1
	Fn1351(m, as+90902, o, as+4081)
	a = m.M
	f = 0
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		h = f
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		h = f
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = f
	goto c
k:
	switch l2 + -2 {
	case 0:
		D = w
		goto q
	case 1:
		goto B
	default:
		goto v
	}
l:
	B = 0
	aI = m.G1
	aJ = Fn1453(m, l3, l1+l2<<2, b+64, B, b+80, l2, x, aI+92332, B)
	a = m.M
	if aJ < B {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		i = N
		goto C
	}
	aK = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < O {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = O + 1
D:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	i = P
C:
	if 1 < uint32(l2) {
		e = i
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aM == 0 {
		az = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		e = i
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aN == 0 {
		az = C
		goto o
	}
	e = i
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		e = D
		goto a
	}
	aO = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < T {
		goto J
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = T + 1
J:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	e = U
	goto a
B:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	D = j
	goto q
w:
	V = g + 6849
	goto x
y:
	W = 2
	goto z
A:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
L:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13])))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	if G != aY {
		goto M
	}
	aa = 24
N:
	ab = *(*int32)(unsafe.Add(a, uint32(l+aa)))
	if ab == 0 {
		goto r
	}
	a1 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, Y, -2147483646, 0)
	a = m.M
	c = a1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ae = 135
	if c == 0 {
		o = ae
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto j
	}
	H = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ai = H
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah
Q:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if n == 0 {
		o = ae
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	a5 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if an == 0 {
		goto R
	}
	a7 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, k, am, e)
	a = m.M
	ao = a7
S:
	if 0 <= ao {
		goto T
	}
	o = 136
	goto g
r:
	a2 = m.Env.PyObject_VectorcallDict(m, l, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto O
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if aZ&8 == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aa = a0
	goto N
R:
	a8 = m.Env.PyObject_SetAttr(m, k, am, e)
	a = m.M
	ao = a8
	goto S
T:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto p
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto p
}
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, I, aK, y, z, J, A, K, aL, aM, L, aN, N, aO, O int32
	var B, aP, r, aQ, aR, aS, s, P, Q, t, R, C, D, S, aT, T int32
	var aU, U, u, V, aV, aW, E, aX, n, W, l, aY, X, Y, Z, aZ int32
	var a0, a1, v, aa, ab, ac, ad, a2, a3, a4, ae, c, af, a5, F, a6 int32
	var o, ag, ah, a7, a8, a9, ai, d, ba, bb, G, H, aj, ak, al, am int32
	var f, e, an, ao, bc, k, ap, g, aq, ar, as, at, au, av, aw, ax int32
	var p, ay, az, h, i, aA, aB, aC, aD, aE, j, w, aF, aG, x, aH int32
	var aI, q int32
	var bd int64
	_, _, _ = aS, aY, a1
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto g
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5783
	aY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	X = l + 6388
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 1 {
		goto A
	}
	Y = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	if l2 < 1 {
		goto C
	}
	Z = l + 27185
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, l+122245, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ac = m.G1
	Fn1506(m, ac+5751, 12, ac+3853)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = j
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		q = j
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = j
	goto e
a:
	aE = m.G1
	Fn1506(m, aE+5751, 20, aE+3853)
	a = m.M
	j = 0
	goto c
j:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[19])))
	F = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a5, F, a6)
	a = m.M
	if o == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	d = o
o:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G27
	if ba == bb {
		goto F
	}
	f = c
	e = 0
	an = b + 64 | 4
	ao = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bc = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[22])))
	if k == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
I:
	g = m.Env.PyObject_Vectorcall(m, f, an, ao, k)
	a = m.M
	if e == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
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
	if g == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= p {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	if p == 1073741823 {
		j = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = g
	goto c
J:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto K
	}
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ad, a3)
	a = m.M
	if a4 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ae = Fn1508(m, E)
	a = m.M
	if ae == 0 {
		goto a
	}
	c = ae
	goto j
f:
	V = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aW, E, aX)
	a = m.M
	if n == 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		c = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
	c = n
	goto j
l:
	switch l2 + -1 {
	case 0:
		C = 0
		goto s
	case 1:
		goto L
	default:
		goto x
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
m:
	aL = m.G1
	aM = Fn1546(m, l3, l1+l2<<2, b+64, b+56, l2, y, aL+5783)
	a = m.M
	if aM < 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L != 0 {
		B = L
		goto M
	}
	aN = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < N {
		goto N
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = N + 1
N:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	B = O
M:
	if l2 != 0 {
		u = B
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP != 0 {
		u = B
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 5783
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+122245, b+32)
	a = m.M
	goto g
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	goto m
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto n
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	if C != 0 {
		u = C
		goto f
	}
	aT = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < T {
		goto R
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = T + 1
R:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	u = U
	goto f
L:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	C = t
	goto s
y:
	X = l + 6849
	goto z
A:
	Y = 1
	goto B
C:
	Z = l + 122704
	goto D
b:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if h == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto u
	}
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ah, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = 0
	i = c
	goto b
u:
	ai = Fn1508(m, F)
	a = m.M
	if ai != 0 {
		d = ai
		goto o
	}
	h = 0
	i = c
	goto b
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
F:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
U:
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	f = G
	e = H
	an = b + 64
	ao = 3
	goto G
H:
	if e == 0 {
		h = d
		i = f
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		h = d
		i = f
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		h = d
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = d
	i = f
	goto b
}
func Fn1802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aF, b, G, u, v, H, w, I, x, J, aG, aH, aI, aJ, K int32
	var aK, aL, aM, y, aN, z, L, N, A, O, B, P, aO, Q, aP, aQ int32
	var g, aR, R, S, aS, aT, aU, T, aV, C, aW, h, U, V, aX, aY int32
	var aZ, W, c, a0, X, a1, Y, a2, a3, d, k, Z, a4, a5, D, E int32
	var aa, ab, ac, ad, i, e, ae, af, a6, a7, l, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, f, n, ar, as, o, at, au, p, av, aw int32
	var ax, q, a8, a9, ba, r, ay, az, s, aA, aB, t, aC, aD, aE, j int32
	var bb, bc int64
	_, _, _ = aR, aU, ba
	F = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == F {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 52354
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	aR = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	R = g + 6388
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto A
	}
	S = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, g+122245, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aE = m.G1
	Fn1707(m, aE+52324, 122, aE+3009)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 52354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27185
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, q+122245, b+32)
	a = m.M
	goto e
b:
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aV, C, aW)
	a = m.M
	if h == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		c = h
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	c = h
p:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[27])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto D
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = a2
E:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto F
	}
	if 1073741823 < k {
		goto q
	}
	Z = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G27
	if a4 == a5 {
		goto G
	}
	i = d
	e = 0
	ae = b + 68
	af = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	l = Fn1696(m, i, ae, af)
	a = m.M
	if e == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if l == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		f = am
		goto t
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	f = ao
t:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		j = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		j = f
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = f
	goto d
k:
	switch l2 + -2 {
	case 0:
		N = 1
		goto u
	case 1:
		goto I
	default:
		goto x
	}
l:
	aG = m.G1
	aH = Fn1792(m, l3, l1+l2<<2, b+64, b+80, l2, u, aG+52354)
	a = m.M
	if aH < 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI != 0 {
		goto J
	}
	aJ = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < K {
		goto K
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = K + 1
K:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
J:
	if 1 < uint32(l2) {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aM == 0 {
		ax = l2
		goto o
	}
	y = l2 + 1
	if y == 2 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if aN == 0 {
		ax = y
		goto o
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if N == 0 {
		goto b
	}
	aO = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Q {
		goto Q
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q + 1
Q:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	goto b
I:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	N = 0
	goto u
y:
	R = g + 6849
	goto z
A:
	S = 2
	goto B
a:
	aq = m.G1
	Fn1707(m, aq+52324, 138, aq+3009)
	a = m.M
	f = 0
	goto t
C:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto S
	}
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, V, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	W = Fn1710(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto p
D:
	a3 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a3
	goto E
F:
	if 1073741823 < k {
		goto a
	}
	ap = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
T:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
U:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto v
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	i = D
	e = E
	ae = b + 64
	af = 2
	goto H
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aH, b, u, v, w, I, x, J, y, K, z, L, A, N, aI int32
	var aJ, O, aK, P, aL, Q, g, aM, aN, R, aO, aP, aQ, aR, S, aS int32
	var aT, aU, B, aV, d, C, T, U, D, V, W, X, h, Y, Z, E int32
	var aa, F, ab, G, ac, aW, ad, aX, ae, H, aY, af, aZ, a0, a1, ag int32
	var a2, a3, e, a4, ah, ai, a5, a6, a7, c, a8, aj, a9, i, ak, al int32
	var j, am, an, ao, ap, k, aq, ar, ba, l, as, bb, at, bc, bd, au int32
	var n, be, bf, bg, o, av, aw, p, ax, ay, q, az, aA, r, aB, aC int32
	var s, aD, aE, aF, f int32
	var aG, bh, bi, bj int64
	_, _, _ = a4, a7, bg
	t = 0
	aH = m.G0
	b = aH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	u = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == t {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 47227
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27185
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ah = e + 6388
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto A
	}
	ai = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, e+122245, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aF = m.G1
	Fn1707(m, aF+47197, 171, aF+3009)
	a = m.M
	f = 0
c:
	m.G0 = b + 128
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 47227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, n+122245, b+32)
	a = m.M
	goto d
a:
	a8 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aj {
		goto C
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aj + 1
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ba = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		f = ba
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = m.G5
	if 1073741823 < as {
		f = bb
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	bc = m.G5
	if at != 0 {
		f = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bd = m.G5
	f = bd
	goto c
l:
	d = 1
	switch l2 + -2 {
	case 0:
		Z = d
		E = t
		aa = d
		goto t
	case 1:
		W = d
		X = d
		goto u
	case 2:
		U = d
		goto v
	case 3:
		goto D
	default:
		goto x
	}
m:
	aI = m.G1
	aJ = Fn1792(m, l3, l1+l2<<2, b+64, b+96, l2, v, aI+47227)
	a = m.M
	if aJ < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto E
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
F:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		goto I
	}
	aR = m.G21
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < S {
		goto J
	}
	aS = m.G21
	*(*int32)(unsafe.Add(a, uint32(aS))) = S + 1
J:
	aT = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
I:
	if 1 < uint32(l2) {
		c = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aU == 0 {
		au = l2
		goto r
	}
	B = l2 + 1
	if B == 2 {
		c = g
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aV == 0 {
		au = B
		goto r
	}
	c = g
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto p
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto q
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if E != 0 {
		H = E
		goto R
	}
	aW = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ad {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	H = ae
R:
	if aa == 0 {
		goto T
	}
	aY = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < af {
		goto U
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = af + 1
U:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
T:
	if Z == 0 {
		c = H
		goto a
	}
	a1 = m.G21
	ag = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ag {
		goto V
	}
	a2 = m.G21
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag + 1
V:
	a3 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	c = H
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	Z = W
	E = h
	aa = X
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	W = U
	X = 0
	goto u
D:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	U = 0
	goto v
y:
	ah = e + 6849
	goto z
A:
	ai = 2
	goto B
}
func Fn1878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, aH, b, u, v, w, I, x, J, y, K, z, L, A, N, aI int32
	var aJ, O, aK, P, aL, Q, g, aM, aN, R, aO, aP, aQ, aR, S, aS int32
	var aT, aU, B, aV, d, C, T, U, D, V, W, X, h, Y, Z, E int32
	var aa, F, ab, G, ac, aW, ad, aX, ae, H, aY, af, aZ, a0, a1, ag int32
	var a2, a3, e, a4, ah, ai, a5, a6, a7, c, a8, aj, a9, i, ak, al int32
	var j, am, an, ao, ap, k, aq, ar, ba, l, as, bb, at, bc, bd, au int32
	var n, be, bf, bg, o, av, aw, p, ax, ay, q, az, aA, r, aB, aC int32
	var s, aD, aE, aF, f int32
	var aG, bh, bi, bj int64
	_, _, _ = a4, a7, bg
	t = 0
	aH = m.G0
	b = aH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	u = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == t {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto q
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 47227
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 27185
	a4 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	ah = e + 6388
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto A
	}
	ai = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, e+122245, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aF = m.G1
	Fn1707(m, aF+47138, 572, aF+3009)
	a = m.M
	f = 0
c:
	m.G0 = b + 128
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 47227
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, n+122245, b+32)
	a = m.M
	goto d
a:
	a8 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aj {
		goto C
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = aj + 1
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ba = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		f = ba
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = m.G5
	if 1073741823 < as {
		f = bb
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	bc = m.G5
	if at != 0 {
		f = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bd = m.G5
	f = bd
	goto c
l:
	d = 1
	switch l2 + -2 {
	case 0:
		Z = d
		E = t
		aa = d
		goto t
	case 1:
		W = d
		X = d
		goto u
	case 2:
		U = d
		goto v
	case 3:
		goto D
	default:
		goto x
	}
m:
	aI = m.G1
	aJ = Fn1792(m, l3, l1+l2<<2, b+64, b+96, l2, v, aI+47227)
	a = m.M
	if aJ < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto E
	}
	aK = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < P {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = P + 1
F:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		goto I
	}
	aR = m.G21
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < S {
		goto J
	}
	aS = m.G21
	*(*int32)(unsafe.Add(a, uint32(aS))) = S + 1
J:
	aT = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
I:
	if 1 < uint32(l2) {
		c = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aU == 0 {
		au = l2
		goto r
	}
	B = l2 + 1
	if B == 2 {
		c = g
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aV == 0 {
		au = B
		goto r
	}
	c = g
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto p
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto q
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if E != 0 {
		H = E
		goto R
	}
	aW = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ad {
		goto S
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	H = ae
R:
	if aa == 0 {
		goto T
	}
	aY = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < af {
		goto U
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = af + 1
U:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
T:
	if Z == 0 {
		c = H
		goto a
	}
	a1 = m.G21
	ag = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ag {
		goto V
	}
	a2 = m.G21
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag + 1
V:
	a3 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	c = H
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	Z = W
	E = h
	aa = X
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	W = U
	X = 0
	goto u
D:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	U = 0
	goto v
y:
	ah = e + 6849
	goto z
A:
	ai = 2
	goto B
}
func Fn2834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, I, aJ, s, J, y, K, z, L, A, aK, aL, B, N, C int32
	var O, t, aM, aN, aO, D, aP, aQ, P, E, F, Q, aR, R, S, G int32
	var j, k, aS, aT, aU, aV, T, aW, U, d, c, aX, V, aY, aZ, W int32
	var H, a0, X, a1, Y, a2, a3, e, a4, Z, a5, aa, a6, a7, ab, ac int32
	var ad, a8, ae, a9, af, ba, bb, f, bc, ag, bd, ah, be, bf, ai, aj int32
	var ak, bg, al, bh, am, bi, bj, g, bk, an, bl, ao, bm, bn, ap, aq int32
	var ar, as, at, au, l, n, av, aw, h, ax, ay, o, p, az, aA, i int32
	var u, aB, aC, q, v, bo, bp, bq, w, aD, aE, x, aF, aG, aH, r int32
	var br int64
	_, _ = aO, bq
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	br = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto i
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+122245, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aH = m.G1
	Fn2709(m, aH+86653, 57, aH+4148)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27185
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+122245, b+32)
	a = m.M
	goto c
t:
	q = j + 2
	goto b
u:
	q = j + 3
	goto b
f:
	aW = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if V == 0 {
		goto v
	}
	aY = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, d)
	a = m.M
	W = aY
w:
	H = 0
	if H <= W {
		goto x
	}
	h = 58
a:
	ax = m.G1
	Fn2709(m, ax+86653, h, ax+4148)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		i = H
		goto h
	}
	o = H
	p = ay
k:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		i = o
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		i = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		r = i
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		r = i
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = i
	goto e
l:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto y
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
z:
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR == 0 {
		q = E
		goto b
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto z
	}
	G = R
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = G
	k = b + 72 + G<<2
A:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if aS == 0 {
		q = j
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aT != 0 {
		goto B
	}
	q = j + 1
	goto b
q:
	D = 0
	aP = m.G1
	aQ = Fn2835(m, l3, J, b+56, D, b+72, l2, s, aP+92332, D)
	a = m.M
	if aQ < D {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aK = m.G1
	aL = Fn2835(m, l3, J, b+56, A, b+72, l2, s, aK+92332, A)
	a = m.M
	if aL < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
B:
	aU = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aU == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aV == 0 {
		goto u
	}
	T = j + 4
	if T != 2 {
		j = T
		k = k + 16
		goto A
	}
	goto f
v:
	aZ = m.Env.PyObject_SetAttr(m, c, U, d)
	a = m.M
	W = aZ
	goto w
x:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[35])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto G
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = a2
H:
	if e != 0 {
		goto I
	}
	h = 59
	goto a
G:
	a3 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = a3
	goto H
I:
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[36])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if aa == 0 {
		goto J
	}
	a6 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, e)
	a = m.M
	ab = a6
K:
	if 0 <= ab {
		goto L
	}
	l = e
	n = 59
m:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		h = n
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
	goto a
J:
	a7 = m.Env.PyObject_SetAttr(m, c, Z, e)
	a = m.M
	ab = a7
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	a8 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[37])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if af == 0 {
		goto M
	}
	ba = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	f = ba
N:
	if f != 0 {
		goto O
	}
	h = 60
	goto a
M:
	bb = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	f = bb
	goto N
O:
	bc = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[38])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if ah == 0 {
		goto P
	}
	be = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, f)
	a = m.M
	ai = be
Q:
	if 0 <= ai {
		goto R
	}
	l = f
	n = 60
	goto m
P:
	bf = m.Env.PyObject_SetAttr(m, c, ag, f)
	a = m.M
	ai = bf
	goto Q
R:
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
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[39])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto S
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	g = bi
T:
	if g != 0 {
		goto U
	}
	h = 61
	goto a
S:
	bj = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	g = bj
	goto T
U:
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[39])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if ao == 0 {
		goto V
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, g)
	a = m.M
	ap = bm
W:
	if 0 <= ap {
		goto X
	}
	l = g
	n = 61
	goto m
V:
	bn = m.Env.PyObject_SetAttr(m, c, an, g)
	a = m.M
	ap = bn
	goto W
X:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		o = as
		p = c
		goto k
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	o = au
	p = c
	goto k
}
func Fn2869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aO, b, aP, C, D, Q, E, aQ, aR, k, u, aS, aT, aU, v int32
	var R, c, S, l, aV, F, n, aW, T, G, w, aX, aY, aZ, U, V int32
	var W, H, X, a0, r, d, e, a1, Y, a2, Z, a3, a4, q, aa, a5 int32
	var a6, a7, ab, x, ac, ad, ae, af, ag, ah, I, ai, a8, aj, a9, ba int32
	var o, J, y, ak, al, am, p, bb, an, bc, ao, bd, be, ap, aq, ar int32
	var bf, as, bg, at, bh, bi, K, f, g, z, au, av, h, s, A, aw int32
	var ax, B, ay, az, aA, aB, aC, aD, aE, L, aF, aG, N, aH, aI, O int32
	var aJ, aK, i, j, aL, aM, aN, t int32
	var bj int64
	_, _ = aU, aZ
	P = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aP = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == P {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 102913
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122704
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+122245, b)
	a = m.M
a:
	aN = m.G1
	Fn2709(m, aN+102737, 210, aN+4148)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
n:
	a1 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if Z == 0 {
		goto v
	}
	a3 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	q = a3
w:
	if q != 0 {
		goto x
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	a5 = m.G4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = Fn2708(m, l, a6)
	a = m.M
	if a7 != 0 {
		goto y
	}
	Fn2711(m, l, d, r, e)
	a = m.M
	h = aa
	s = 212
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aC = m.G1
	Fn2709(m, aC+102737, s, aC+4148)
	a = m.M
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE != 0 {
		i = aE
		j = aD
		goto b
	}
	t = aD
	goto c
z:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
A:
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
B:
	a0 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	r = n
	d = H
	e = a0
	goto n
C:
	if k == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = aV
D:
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	if n == 0 {
		goto E
	}
	aW = m.G5
	if n != aW {
		goto z
	}
E:
	T = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if T != 0 {
		F = T
		goto D
	}
	G = 0
	r = G
	d = G
	e = G
	goto n
l:
	if l2 != 1 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	c = v
	goto i
m:
	E = 0
	aQ = m.G1
	aR = Fn2835(m, l3, l1+l2<<2, b+56, E, b+68, l2, C, aQ+102913, E)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aR < E {
		goto C
	}
	if l2 != 0 {
		c = k
		goto i
	}
	if k != 0 {
		c = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 102913
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+122245, b+32)
	a = m.M
	goto a
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto m
v:
	a4 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	q = a4
	goto w
b:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		t = j
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = j
	goto c
H:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	Fn2711(m, l, d, r, e)
	a = m.M
	i = c
	j = K
	goto b
y:
	I = m.G1
	Fn2709(m, I+102737, 212, I+4148)
	a = m.M
	Fn2710(m, l, b+56, b+76, b+72)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto I
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = a9
J:
	J = 0
	y = 214
	if o == J {
		f = J
		g = y
		goto e
	}
	ak = m.Env.PyObject_Hash(m, o)
	a = m.M
	if ak != -1 {
		goto K
	}
	f = o
	g = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2711(m, l, d, r, e)
	a = m.M
	if z == 0 {
		h = f
		s = g
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		h = f
		s = g
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		h = f
		s = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = f
	s = g
	goto d
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+92))
	x = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = r
	if x == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		i = c
		j = q
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		i = c
		j = q
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		i = c
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	j = q
	goto b
I:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = ba
	goto J
K:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	p = m.Env.PyLong_FromSsize_t(m, ak)
	a = m.M
	if p == 0 {
		f = J
		g = y
		goto e
	}
	bb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[41])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if ao == 0 {
		goto L
	}
	bd = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, p)
	a = m.M
	ap = bd
M:
	if 0 <= ap {
		goto N
	}
	f = p
	g = y
	goto e
L:
	be = m.Env.PyObject_SetAttr(m, c, an, p)
	a = m.M
	ap = be
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[41])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto O
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	K = bh
P:
	if K != 0 {
		goto H
	}
	f = 0
	g = 215
	goto e
O:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	K = bi
	goto P
}
func Fn2913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aQ, b, aR, F, G, N, H, aS, aT, l, u, aU, aV, aW, v int32
	var O, c, aX, P, aY, Q, aZ, w, a0, a1, a2, R, S, a3, f, x int32
	var T, a4, a5, a6, a7, U, V, W, X, Y, a8, Z, a9, aa, ba, bb int32
	var g, bc, bd, be, bf, ab, ac, ad, ae, af, bg, ag, bh, ah, bi, bj int32
	var j, n, bk, ai, bl, aj, bm, bn, o, I, ak, al, am, an, h, bo int32
	var ao, bp, ap, bq, br, d, bs, bt, aq, ar, as, bu, J, y, at, k int32
	var z, au, av, aw, ax, bv, ay, bw, az, bx, by, e, aA, bz, bA, aB int32
	var aC, aD, bB, aE, K, aF, aG, aH, aI, A, B, C, D, aJ, aK, aL int32
	var p, q, r, s, aM, i, E, aN, aO, aP, t int32
	var bC int64
	_, _ = aW, a2
	L = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	aR = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == L {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 14260
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122704
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+122245, b)
	a = m.M
a:
	aP = m.G1
	Fn2709(m, aP+14209, 375, aP+4148)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
k:
	x = 379
	T = 0
	if f == T {
		D = x
		goto d
	}
	a4 = m.G22
	if f == a4 {
		goto l
	}
	a5 = m.G21
	if f == a5 {
		goto l
	}
	a6 = m.G5
	if f != a6 {
		goto z
	}
l:
	a7 = m.G22
	W = base.B2i32(f == a7)
A:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if W != 0 {
		goto B
	}
	a8 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[37])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if aa == 0 {
		goto C
	}
	ba = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	g = ba
D:
	if g == 0 {
		D = x
		goto d
	}
	bc = m.G22
	if g == bc {
		goto n
	}
	bd = m.G21
	if g == bd {
		goto n
	}
	be = m.G5
	if g != be {
		goto E
	}
n:
	bf = m.G22
	ad = base.B2i32(g == bf)
F:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if ad == 0 {
		goto G
	}
B:
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[35])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto H
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	j = bi
I:
	n = 380
	if j == 0 {
		D = n
		goto d
	}
	bk = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[37])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aj == 0 {
		goto J
	}
	bm = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = bm
K:
	if o != 0 {
		goto L
	}
	A = 0
	B = j
	C = n
f:
	p = A
	q = B
	r = 0
	s = C
e:
	Fn2690(m, q)
	a = m.M
	Fn2690(m, p)
	a = m.M
	Fn2690(m, r)
	a = m.M
	aM = m.G1
	Fn2709(m, aM+14209, s, aM+4148)
	a = m.M
	i = T
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = i
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		t = i
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		t = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = i
	goto c
M:
	a3 = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = a3
	goto k
N:
	if l == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
g:
	aX = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Q == 0 {
		goto M
	}
	aZ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = aZ
	goto k
i:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	c = v
	goto g
j:
	H = 0
	aS = m.G1
	aT = Fn2835(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aS+14260, H)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT < H {
		goto N
	}
	if l2 != 0 {
		c = l
		goto g
	}
	if l != 0 {
		c = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 14260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+122245, b+32)
	a = m.M
	goto a
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto j
p:
	aL = 0
	p = aJ
	q = aL
	r = aL
	s = aK
	goto e
d:
	aJ = 0
	aK = D
	goto p
z:
	U = 0
	V = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if V < U {
		A = U
		B = f
		C = x
		goto f
	}
	W = V
	goto A
q:
	aI = 0
	p = aI
	q = aI
	r = aG
	s = aH
	goto e
G:
	bv = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[39])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if az == 0 {
		goto Q
	}
	bx = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	e = bx
R:
	aA = 382
	if e == 0 {
		D = aA
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G29
	if bz != bA {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB <= 1073741823 {
		goto T
	}
	i = e
	goto b
C:
	bb = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	g = bb
	goto D
E:
	ab = 0
	ac = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ab <= ac {
		ad = ac
		goto F
	}
	p = 0
	q = g
	r = ab
	s = x
	goto e
H:
	bj = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	j = bj
	goto I
J:
	bn = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = bn
	goto K
L:
	I = Fn2899(m, j, o)
	a = m.M
	if I == 0 {
		A = o
		B = j
		C = n
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		aG = I
		aH = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	bo = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[39])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ap == 0 {
		goto U
	}
	bq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	d = bq
V:
	if d == 0 {
		aJ = h
		aK = n
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G29
	if bs != bt {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq <= 1073741823 {
		goto X
	}
	k = d
h:
	z = m.Env.PyNumber_Add(m, h, k)
	a = m.M
	if z == 0 {
		A = h
		B = k
		C = n
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw <= 1073741823 {
		goto Y
	}
	i = z
	goto b
U:
	br = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	d = br
	goto V
u:
	if 1073741823 < J {
		k = y
		goto h
	}
	at = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		k = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = y
	goto h
W:
	as = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if as != 0 {
		goto Z
	}
	p = h
	q = 0
	r = d
	s = n
	goto e
X:
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	J = ar
	y = d
	goto u
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	J = bu
	y = as
	goto u
Y:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		i = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = z
	goto b
Q:
	by = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	e = by
	goto R
v:
	if 1073741823 < K {
		goto w
	}
	aF = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	i = aE
	goto b
S:
	aD = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if aD == 0 {
		aG = e
		aH = aA
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = aD
	K = bB
	goto v
T:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	aE = e
	K = aC
	goto v
}
func Fn2962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, F, aF, y, z, G, A, aG, aH, H, aI, I, aJ, J, i int32
	var aK, o, aL, aM, aN, p, K, L, B, N, aO, O, aP, aQ, aR, q int32
	var aS, aT, aU, r, P, Q, R, S, s, C, aV, aW, T, l, j, U int32
	var aX, t, aY, f, V, W, aZ, a0, a1, X, Y, Z, a2, a3, a4, aa int32
	var g, a5, ab, a6, ac, a7, a8, d, u, ad, ae, a9, ba, af, ag, D int32
	var ah, ai, aj, ak, al, h, bb, am, bc, an, bd, be, e, v, ao, ap int32
	var bf, bg, aq, ar, E, as, at, au, av, aw, ax, ay, c, az, k, w int32
	var aA, aB, x, aC, aD, n int32
	var bh int64
	_, _ = aN, aU
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 14128
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122704
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+122245, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	R = m.G1
	Fn2709(m, R+14115, 862, R+4148)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		n = k
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		n = k
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = k
	goto d
a:
	az = m.G1
	Fn2709(m, az+14115, c, az+4148)
	a = m.M
	k = 0
	goto g
b:
	U = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	t = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[46])))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aX, t, aY)
	a = m.M
	if l == 0 {
		goto w
	}
	if f == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		h = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
	h = f
m:
	bb = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[47])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if an == 0 {
		goto y
	}
	bd = m.T0[an].(func(*base.Module, int32, int32) int32)(m, h, am)
	a = m.M
	e = bd
z:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto A
	}
	if 1073741823 < v {
		goto n
	}
	ao = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aq = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto i
	}
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		at = E
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	at = as
C:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if aq != 0 {
		k = aq
		goto g
	}
	c = 870
	goto a
o:
	S = m.G22
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = base.B2i32(i == S)
	if i == S {
		l = C
		j = s
		goto b
	}
	aV = m.G21
	if i == aV {
		l = C
		j = s
		goto b
	}
	aW = m.G5
	if i == aW {
		l = C
		j = s
		goto b
	}
	T = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= T {
		l = T
		j = s
		goto b
	}
	c = 869
	goto a
k:
	if l2 != 1 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aO = m.G22
	O = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < O {
		goto E
	}
	aP = m.G22
	*(*int32)(unsafe.Add(a, uint32(aP))) = O + 1
E:
	aQ = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = 1
	j = aR
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
l:
	A = 0
	aG = m.G1
	aH = Fn2835(m, l3, l1+l2<<2, b+56, A, b+72, l2, y, aG+14128, A)
	a = m.M
	if aH < A {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		i = H
		goto F
	}
	aI = m.G22
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < I {
		goto G
	}
	aJ = m.G22
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I + 1
G:
	J = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	i = J
F:
	if l2 != 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 14128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, o+122245, b+32)
	a = m.M
	goto e
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto l
p:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	c = ax
	goto a
w:
	if f == 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		g = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	g = f
q:
	a5 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[47])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ac == 0 {
		goto J
	}
	a7 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	d = a7
K:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto L
	}
	if 1073741823 < u {
		goto r
	}
	ad = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	af = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto j
	}
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		ai = D
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah
N:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if af != 0 {
		k = af
		goto g
	}
	c = 871
	goto a
x:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto s
	}
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, W, a0)
	a = m.M
	if a1 != 0 {
		goto O
	}
	c = 870
	goto a
s:
	X = Fn2728(m, t)
	a = m.M
	if X != 0 {
		h = X
		goto m
	}
	c = 870
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
I:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto t
	}
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, Z, a3)
	a = m.M
	if a4 != 0 {
		goto P
	}
	c = 871
	goto a
t:
	aa = Fn2728(m, t)
	a = m.M
	if aa != 0 {
		g = aa
		goto q
	}
	c = 871
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
J:
	a8 = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	d = a8
	goto K
L:
	if !(u <= 1073741823) {
		c = 871
		goto a
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = 871
	if ak == 0 {
		ax = al
		ay = g
		goto p
	}
	c = al
	goto a
y:
	be = m.Env.PyObject_GetAttr(m, h, am)
	a = m.M
	e = be
	goto z
A:
	if !(v <= 1073741823) {
		c = 870
		goto a
	}
	av = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	aw = 870
	if av != 0 {
		c = aw
		goto a
	}
	ax = aw
	ay = h
	goto p
}
func Fn2990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, F, aK, w, x, G, y, H, z, aL, aM, I, aN, J, aO int32
	var K, A, aP, o, aQ, aR, aS, p, L, N, q, O, B, C, P, aT int32
	var Q, aU, R, r, d, S, T, aV, D, aW, j, U, i, aX, V, W int32
	var X, aY, aZ, a0, s, Y, Z, aa, ab, a1, a2, a3, ac, e, a4, ad int32
	var a5, ae, a6, a7, c, af, ag, ah, a8, g, ai, a9, ba, k, aj, ak int32
	var al, am, an, ao, ap, l, f, aq, ar, as, at, au, av, aw, ax, bb int32
	var bc, ay, az, aA, aB, aC, aD, E, aE, t, u, aF, aG, h, v, aH int32
	var aI, n int32
	var bd int64
	_, _, _ = aS, aX, a0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 57634
	aX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	V = i + 6388
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 1 {
		goto D
	}
	W = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	if l2 < 1 {
		goto F
	}
	X = i + 27185
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, i+122245, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aa = m.G1
	Fn2709(m, aa+57621, 1131, aa+4148)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		n = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		n = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = h
	goto c
o:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		h = t
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		h = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	goto d
a:
	aD = m.G1
	Fn2709(m, aD+57621, 1137, aD+4148)
	a = m.M
	E = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == E {
		h = E
		goto d
	}
	t = E
	u = aE
	goto o
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if ay != 0 {
		t = ay
		u = d
		goto o
	}
	goto a
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if f == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if f == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
t:
	l = 0
	f = ap
	goto r
e:
	ap = 0
	goto t
k:
	a4 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[47])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ae == 0 {
		goto I
	}
	a6 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	c = a6
J:
	if c != 0 {
		goto K
	}
	l = e
	f = 0
	goto r
L:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto M
	}
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ab, a2)
	a = m.M
	if a3 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ac = Fn2728(m, D)
	a = m.M
	if ac == 0 {
		goto e
	}
	e = ac
	goto k
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
N:
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[45])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[46])))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aV, D, aW)
	a = m.M
	if j == 0 {
		goto L
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		e = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	e = j
	goto k
l:
	switch l2 + -1 {
	case 0:
		B = 0
		goto u
	case 1:
		goto O
	default:
		goto A
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	z = 0
	aL = m.G1
	aM = Fn2835(m, l3, l1+l2<<2, b+64, z, b+56, l2, w, aL+57634, z)
	a = m.M
	if aM < z {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I != 0 {
		A = I
		goto P
	}
	aN = m.G21
	J = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < J {
		goto Q
	}
	aO = m.G21
	*(*int32)(unsafe.Add(a, uint32(aO))) = J + 1
Q:
	K = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	A = K
P:
	if l2 != 0 {
		r = A
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP != 0 {
		r = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 57634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, o+122245, b+32)
	a = m.M
	goto g
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	goto m
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto n
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	if B != 0 {
		r = B
		goto f
	}
	aT = m.G21
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Q {
		goto U
	}
	aU = m.G21
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q + 1
U:
	R = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	r = R
	goto f
O:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	B = q
	goto u
B:
	V = i + 6849
	goto C
D:
	W = 1
	goto E
F:
	X = i + 122704
	goto G
I:
	a7 = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	c = a7
	goto J
K:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[52])))
	if g == 0 {
		ap = c
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
X:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[54])))
	k = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), g)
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
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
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
	if k != 0 {
		goto H
	}
	goto e
	goto e
}
func Fn2996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aM, b, aN, w, x, J, y, aO, aP, i, p, aQ, aR, aS, q int32
	var K, z, L, aT, N, A, aU, O, aV, r, aW, aX, aY, P, Q, aZ int32
	var c, R, S, B, a0, T, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, s, U, V, bc, bd, g, C, W, X, Y, Z, be, D, bf, j int32
	var aa, ab, bg, bh, bi, ac, f, E, bj, bk, k, bl, bm, F, G, ad int32
	var ae, af, ag, l, ah, ai, bn, aj, n, t, ak, al, am, an, ao, ap int32
	var o, aq, ar, as, at, au, av, aw, H, ax, ay, az, aA, aB, d, e int32
	var h, u, aC, aD, aE, aF, aG, aH, aI, v, aJ, aK, aL int32
	var bo int64
	_, _ = aS, aY
	I = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aN = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == I {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 52264
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122704
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+122245, b)
	a = m.M
b:
	aL = m.G1
	Fn2709(m, aL+52251, 1176, aL+4148)
	a = m.M
c:
	m.G0 = b + 80
	return 0
k:
	R = 1180
	S = 0
	if c != 0 {
		goto x
	}
	d = 0
	e = S
	h = R
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aG = m.G1
	Fn2709(m, aG+52251, h, aG+4148)
	a = m.M
	if d == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
y:
	aZ = m.Env.PyObject_GetAttr(m, A, N)
	a = m.M
	c = aZ
	goto k
z:
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	aT = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[55])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if O == L {
		goto y
	}
	aV = m.T0[O].(func(*base.Module, int32, int32) int32)(m, A, N)
	a = m.M
	c = aV
	goto k
i:
	if l2 != 1 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	z = q
	goto g
j:
	y = 0
	aO = m.G1
	aP = Fn2835(m, l3, l1+l2<<2, b+64, y, b+60, l2, w, aO+52264, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP < y {
		goto z
	}
	if l2 != 0 {
		z = i
		goto g
	}
	if i != 0 {
		z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 52264
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+122245, b+32)
	a = m.M
	goto b
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
x:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G26
	if B != a0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
E:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[57])))
	g = Fn2919(m, b+76, bd)
	a = m.M
	if g != 0 {
		goto F
	}
	d = 0
	e = S
	h = R
	goto a
m:
	d = g
	e = 0
	h = 1181
	goto a
n:
	d = aA
	e = 0
	h = aB
	goto a
o:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aA = ax
	aB = az
	goto n
G:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at < 1073741824 {
		goto H
	}
	au = m.G1
	Fn2709(m, au+52251, 1180, au+4148)
	a = m.M
	goto d
C:
	a1 = m.G24
	if B != a1 {
		goto I
	}
	a2 = m.G24
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = a4
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	if s == 0 {
		goto G
	}
	goto E
I:
	a5 = m.G25
	if B == a5 {
		a6 = m.G25
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = a8
		goto p
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[56])))
	bb = m.Env.PyObject_Format(m, c, ba)
	a = m.M
	s = bb
	goto p
F:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	Z = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[45])))
	D = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[58])))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, be, D, bf)
	a = m.M
	if j == Y {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		f = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	f = j
r:
	E = 1181
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[59])))
	k = m.Env.PyUnicode_Concat(m, g, bk)
	a = m.M
	if k == 0 {
		d = g
		e = f
		h = E
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = m.G27
	if bl == bm {
		goto K
	}
	l = f
	ah = b + 68
	ai = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	aj = 0
	n = Fn2720(m, l, ah, ai, aj)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == aj {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if n == 0 {
		aA = g
		aB = E
		goto n
	}
	o = 0
	Fn2757(m, n, o, o, o)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		d = g
		e = o
		h = E
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = 1181
	if ar == 0 {
		ax = g
		ay = n
		az = as
		goto o
	}
	d = g
	e = o
	h = as
	goto a
J:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto M
	}
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ab, bh)
	a = m.M
	if bi == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ac = Fn2728(m, D)
	a = m.M
	if ac == 0 {
		goto m
	}
	f = ac
	goto r
K:
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
O:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	l = G
	ah = b + 64
	ai = 2
	goto L
H:
	av = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	aw = 1180
	H = 0
	if av != 0 {
		d = H
		e = H
		h = aw
		goto a
	}
	ax = H
	ay = c
	az = aw
	goto o
}
func Fn3016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aM, b, K, y, z, L, A, N, B, O, C, aN, aO, P, aP int32
	var Q, aQ, R, l, aR, D, aS, n, S, E, F, T, G, U, aT, V int32
	var aU, W, g, aV, X, Y, aW, aX, aY, h, Z, aZ, a0, a1, H, a2 int32
	var i, aa, ab, a3, a4, a5, ac, c, a6, ad, a7, ae, a8, a9, d, o int32
	var af, ba, bb, I, J, ag, ah, ai, aj, j, e, ak, al, am, p, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, f, q, ay, az, r, aA int32
	var aB, s, aC, aD, aE, t, bc, bd, be, u, aF, aG, v, aH, aI, w int32
	var aJ, aK, aL, k int32
	var bf, bg int64
	_, _, _ = aV, aY, be
	x = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 45375
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	aV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	X = g + 6388
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if l2 < 2 {
		goto A
	}
	Y = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+122245, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aL = m.G1
	Fn2709(m, aL+45362, 1409, aL+4148)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+122245, b+32)
	a = m.M
	goto e
b:
	Z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[45])))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a1, H, a2)
	a = m.M
	if i == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		c = i
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	c = i
p:
	a6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[62])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ae == 0 {
		goto D
	}
	a8 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	d = a8
E:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto F
	}
	if 1073741823 < o {
		goto q
	}
	af = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G27
	if ba == bb {
		goto G
	}
	j = d
	e = 0
	ak = b + 80 | 4
	al = -2147483645
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	am = 0
	p = Fn2720(m, j, ak, al, am)
	a = m.M
	if e == am {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if p == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		f = at
		goto t
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	f = av
t:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		k = f
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		k = f
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = f
	goto d
k:
	switch l2 + -2 {
	case 0:
		E = x
		goto u
	case 1:
		goto I
	default:
		goto x
	}
l:
	C = 0
	aN = m.G1
	aO = Fn2835(m, l3, l1+l2<<2, b+80, C, b+64, l2, y, aN+45375, C)
	a = m.M
	if aO < C {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		l = P
		goto J
	}
	aP = m.G21
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Q {
		goto K
	}
	aQ = m.G21
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Q + 1
K:
	R = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	l = R
J:
	if 1 < uint32(l2) {
		h = l
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aR == 0 {
		aE = l2
		goto o
	}
	D = l2 + 1
	if D == 2 {
		h = l
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+64+D<<2)))
	if aS == 0 {
		aE = D
		goto o
	}
	h = l
	goto b
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto m
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto n
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if E != 0 {
		h = E
		goto b
	}
	aT = m.G21
	V = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < V {
		goto Q
	}
	aU = m.G21
	*(*int32)(unsafe.Add(a, uint32(aU))) = V + 1
Q:
	W = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	h = W
	goto b
I:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	E = n
	goto u
y:
	X = g + 6849
	goto z
A:
	Y = 2
	goto B
a:
	ax = m.G1
	Fn2709(m, ax+45362, 1414, ax+4148)
	a = m.M
	f = 0
	goto t
C:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto S
	}
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ab, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ac = Fn2728(m, H)
	a = m.M
	if ac == 0 {
		goto a
	}
	c = ac
	goto p
D:
	a9 = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	d = a9
	goto E
F:
	if 1073741823 < o {
		goto a
	}
	aw = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
G:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
U:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	j = I
	e = J
	ak = b + 80
	al = 4
	goto H
}
func Fn3021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aL, b, aM, y, z, J, A, aN, aO, i, t, aP, aQ, aR, u int32
	var K, d, L, aS, B, aT, k, N, v, aU, aV, aW, O, P, Q, aX int32
	var aY, aZ, R, f, a0, S, a1, T, a2, a3, e, w, U, V, W, a4 int32
	var a5, c, X, C, Y, Z, aa, a6, ab, a7, a8, a9, ba, l, D, ac int32
	var ad, bb, ae, bc, bd, be, bf, bg, af, bh, ag, bi, n, bj, ah, E int32
	var bk, bl, ai, bm, bn, o, F, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, bo, bp, G, H, at, au, av, aw, j, ax, p, ay, az, aA, aB int32
	var aC, aD, aE, g, h, aF, q, r, aG, aH, x, aI, aJ, aK, s int32
	var bq int64
	_, _ = aR, aW
	I = 0
	aL = m.G0
	b = aL - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aM = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	if l3 == I {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 62454
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122704
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+122245, b)
	a = m.M
b:
	aK = m.G1
	Fn2709(m, aK+62441, 1456, aK+4148)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
o:
	if q == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		s = r
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		s = r
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = r
	goto c
a:
	aF = m.G1
	Fn2709(m, aF+62441, h, aF+4148)
	a = m.M
	q = g
	r = 0
	goto o
d:
	g = 0
	h = 1460
	goto a
g:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[47])))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto v
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	e = a2
w:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto x
	}
	if 1073741823 < w {
		goto p
	}
	U = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
y:
	W = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto h
	}
	C = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		Z = C
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y
z:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if c == 0 {
		goto d
	}
	a6 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[64])))
	if c == ab {
		goto i
	}
	a7 = m.G5
	if c == a7 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G26
	if a8 != a9 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != 1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = l & 32
	ac = int32(uint32(l)>>2) & 7
	if ac == 1 {
		goto B
	}
	if ac != 2 {
		goto C
	}
	if D == 0 {
		goto D
	}
	if l&64 != 0 {
		goto E
	}
	ad = 28
F:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad))))
	n = bb
e:
	if n == 126 {
		goto i
	}
j:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
G:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = m.G27
	if bo == bp {
		goto H
	}
	j = 0
	ax = b + 60
	p = d
	ay = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	az = 0
	aA = Fn2720(m, p, ax, ay, az)
	a = m.M
	if j == az {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if aA != 0 {
		q = c
		r = aA
		goto o
	}
	g = c
	h = 1463
	goto a
J:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto K
	}
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Q, aY)
	a = m.M
	if aZ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	R = Fn2728(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto g
L:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[46])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if k == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto g
m:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto l
n:
	A = 0
	aN = m.G1
	aO = Fn2835(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aN+62454, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO < A {
		goto L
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 62454
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122704
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+122245, b+32)
	a = m.M
	goto b
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto n
v:
	a3 = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	e = a3
	goto w
r:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = ap
	h = aq
	goto a
x:
	if 1073741823 < w {
		goto d
	}
	am = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	an = 1460
	ao = 0
	if am != 0 {
		g = ao
		h = an
		goto a
	}
	ap = ao
	aq = an
	ar = f
	goto r
i:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	ai = 1462
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	o = Fn2720(m, bn, b+60, -2147483647, E)
	a = m.M
	if o == E {
		g = c
		h = ai
		goto a
	}
	F = 0
	Fn2757(m, o, F, F, F)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		g = c
		h = ai
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	al = 1462
	if ak == 0 {
		ap = c
		aq = al
		ar = o
		goto r
	}
	g = c
	h = al
	goto a
A:
	bj = m.Env.PyObject_RichCompare(m, c, ab, int32(2))
	a = m.M
	ah = Fn2843(m, bj)
	a = m.M
	if 0 <= ah {
		goto O
	}
	g = c
	h = 1461
	goto a
C:
	if D == 0 {
		goto P
	}
	if l&64 != 0 {
		goto Q
	}
	af = 28
R:
	ag = c + af
S:
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	n = bi
	goto e
D:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	n = bg
	goto e
B:
	if D == 0 {
		goto T
	}
	if l&64 != 0 {
		goto U
	}
	ae = 28
V:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae))))
	n = bc
	goto e
E:
	ad = 20
	goto F
T:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	n = be
	goto e
U:
	ae = 20
	goto V
P:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ag = bh
	goto S
Q:
	af = 20
	goto R
O:
	if ah == 0 {
		goto j
	}
	goto i
H:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = at + 1
W:
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
X:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	j = H
	ax = b + 56
	p = G
	ay = 2
	goto I
}
func Fn3390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, b, f, a8, a9, ba, bb, bc, bd, k, X, g, be, Y, Z, w int32
	var s, D, E, bf, n, c, x, F, bg, bh, G, aa, y, ab, ac, o int32
	var ad, ae, bi, bj, h, af, ag, bk, bl, bm, bn, ah, ai, aj, ak, al int32
	var am, an, ao, ap, p, aq, ar, bo, bp, i, as, at, bq, br, bs, bt int32
	var au, av, aw, ax, H, ay, bu, az, z, aA, aB, l, j, aC, aD, aE int32
	var aF, bv, aG, aH, bw, d, bx, e, by, bz, bA, bB, aI, bC, aJ, I int32
	var aK, J, K, aL, aM, L, aN, bD, t, aO, N, O, aP, bE, aQ, P int32
	var q, bF, bG, bH, A, Q, aR, R, aS, bI, aT, S, aU, bJ, aV, u int32
	var T, bK, U, B, aW, aX, C, aY, aZ, a0, bL, bM, r, v, a1, a2 int32
	var bN, bO, a3, a4, a5, a6, V, W int32
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a8 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		W = 0
	}
n:
	m.G0 = b + 32
	return W
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3397(m, l0)
	a = m.M
	W = V
	goto n
a:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bv == 0 {
		goto F
	}
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if aH != 0 {
		goto G
	}
	d = 0
H:
	bx = m.G18
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	if d == e {
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+84))
	if -1 < bz {
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bA&64 == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bB)+84))
	if -1 < aI {
		goto o
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bC&64 == 0 {
		goto o
	}
	aJ = 1
	if d == e {
		t = aJ
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if I == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= aK {
		goto K
	}
	aO = 0
L:
	U = aO
p:
	if U == 0 {
		goto b
	}
I:
	Fn3371(m, aG, b+16, b+28, b+24)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 48312
	bL = m.G6
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	r = m.Env.PyObject_CallFunction(m, bM, a0+27185, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != 0 {
		goto M
	}
	if v == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 == 0 {
		a5 = v
		goto q
	}
b:
	a6 = m.G1
	Fn3370(m, a6+35496, 189, a6+3301)
	a = m.M
F:
	V = 0
	goto h
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if j == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	x = n
	F = n << 2
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg <= x {
		goto O
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(bh+F)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	if y == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
Q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	h = m.Env.PyObject_VectorcallMethod(m, bj, b+16, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	bk = m.G22
	if h == bk {
		goto u
	}
	bl = m.G21
	if h == bl {
		goto u
	}
	bm = m.G5
	if h != bm {
		goto R
	}
u:
	bn = m.G22
	an = base.B2i32(h == bn)
S:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
T:
	ar = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+16, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if i == 0 {
		goto t
	}
	bq = m.G22
	if i == bq {
		goto y
	}
	br = m.G21
	if i == br {
		goto y
	}
	bs = m.G5
	if i != bs {
		goto U
	}
y:
	bt = m.G22
	av = base.B2i32(i == bt)
V:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if av != 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		az = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = bu
W:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	W = az
	goto n
E:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	if l2 == E {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = bf
	c = D
	goto e
D:
	a9 = m.G5
	if l2 == a9 {
		goto Y
	}
	if l2 == 0 {
		goto a
	}
	ba = m.G1
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+36199)
	a = m.M
	goto a
Y:
	bd = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[70])))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
Z:
	g = m.Env.PyDict_Keys(m, k)
	a = m.M
	if g == 0 {
		l = k
		j = 0
		goto c
	}
	be = m.Env.PyList_Sort(m, g)
	a = m.M
	if be < 0 {
		l = k
		j = g
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto A
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	w = 0
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		n = w
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		n = w
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		n = w
		c = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = w
	c = g
	goto e
X:
	if D == 0 {
		goto a
	}
	l = D
	j = E
	goto c
t:
	l = c
	j = 0
	goto c
O:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto B
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		V = ak
		goto h
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	V = am
	goto h
R:
	ah = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ah {
		an = ah
		goto S
	}
	l = c
	j = h
	goto c
w:
	x = x + 1
	F = F + 4
	goto N
U:
	au = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= au {
		av = au
		goto V
	}
	l = c
	j = i
	goto c
G:
	bw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d = bw
	goto H
i:
	bK = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	U = bK
	goto p
o:
	if aI&67108864 == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= N {
		goto aa
	}
	T = 0
C:
	U = T
	goto p
d:
	aO = t
	goto L
J:
	L = d
ab:
	if L == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if aN != e {
		L = aN
		goto ab
	}
	t = aJ
	goto d
K:
	J = I + 16
	K = aK + -1
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	aM = base.B2i32(aL == e)
	if aL == e {
		t = aM
		goto d
	}
	if K != 0 {
		J = J + 4
		K = K + -1
		goto ad
	}
	t = aM
	goto d
ac:
	bD = m.G15
	t = base.B2i32(e == bD)
	goto d
aa:
	O = e + 16
	aP = N
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if d == bE {
		goto af
	}
	aQ = aP + -1
	if aQ != 0 {
		O = O + 4
		aP = aQ
		goto ae
	}
	P = 0
ag:
	q = *(*int32)(unsafe.Add(a, uint32(e+16+P<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	if -1 < bG {
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if bH&64 == 0 {
		goto f
	}
	A = 1
	if d == q {
		u = A
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if Q == 0 {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aR < 1 {
		goto f
	}
	R = Q + 16
	aS = aR
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	if bI == q {
		u = A
		goto g
	}
	aT = aS + -1
	if aT == 0 {
		goto f
	}
	R = R + 4
	aS = aT
	goto ai
af:
	T = 1
	goto C
g:
	T = u
	goto C
aj:
	u = 0
	goto g
f:
	aV = P + 1
	if aV != N {
		P = aV
		goto ag
	}
	goto aj
ah:
	S = d
ak:
	if S == 0 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aU != q {
		S = aU
		goto ak
	}
	u = A
	goto g
al:
	bJ = m.G15
	if q == bJ {
		u = A
		goto g
	}
	goto f
q:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto b
M:
	m.Env.PyException_SetCause(m, r, v)
	a = m.M
	bN = m.G6
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetObject(m, bO, r)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto b
	}
	a5 = r
	goto q
}
func Fn4383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aH, b, aI, A, B, L, aJ, aK, h, s, aL, aM, aN, t, N int32
	var e, O, aO, C, aP, p, P, u, aQ, aR, aS, Q, R, S, aT, aU int32
	var aV, T, U, f, aW, aX, D, E, V, W, X, Y, Z, q, n, aa int32
	var c, ab, ac, ad, ae, v, aY, aZ, a0, a1, af, ag, ah, ai, a2, aj int32
	var a3, ak, a4, a5, F, i, a6, G, j, a7, al, H, am, I, an, a8 int32
	var w, k, l, a9, ao, ba, ap, bb, bc, o, bd, be, bf, x, aq, ar int32
	var as, bg, J, at, bh, bi, au, av, y, aw, ax, ay, az, aA, aB, aC int32
	var aD, g, aE, d, z, aF, aG, r int32
	var bj int64
	_, _ = aN, aS
	K = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aI = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == K {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 24118
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122704
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+122245, b)
	a = m.M
c:
	U = m.G1
	Fn4266(m, U+24087, 291, U+1361)
	a = m.M
	r = 0
d:
	m.G0 = b + 64
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = d
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		r = d
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		r = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = d
	goto d
a:
	aE = m.G1
	Fn4266(m, aE+24087, g, aE+1361)
	a = m.M
	d = 0
	goto b
e:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = m.G27
	if aW == aX {
		goto t
	}
	Z = b + 60
	q = f
	n = 0
	aa = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	c = Fn4260(m, q, Z, aa)
	a = m.M
	if n == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	v = 300
	if c == 0 {
		g = v
		goto a
	}
	aY = m.G22
	if c == aY {
		goto n
	}
	aZ = m.G21
	if c == aZ {
		goto n
	}
	a0 = m.G5
	if c != a0 {
		goto v
	}
n:
	a1 = m.G22
	ag = base.B2i32(c == a1)
w:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ag == 0 {
		goto x
	}
	a2 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ak == 0 {
		goto y
	}
	a4 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	F = a4
z:
	if F != 0 {
		d = F
		goto b
	}
	g = 301
	goto a
A:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto p
	}
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, S, aU)
	a = m.M
	if aV != 0 {
		goto B
	}
	g = 300
	goto a
C:
	if h == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
g:
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[73])))
	C = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[74])))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aO, C, aP)
	a = m.M
	if p == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	f = p
	goto e
k:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	e = t
	goto g
l:
	aJ = m.G1
	aK = Fn4368(m, l3, l1+l2<<2, b+56, b+52, l2, A, aJ+24118)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto C
	}
	if l2 != 0 {
		e = h
		goto g
	}
	if h != 0 {
		e = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 24118
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122704
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+122245, b+32)
	a = m.M
	goto c
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto l
p:
	T = Fn4269(m, C)
	a = m.M
	if T != 0 {
		f = T
		goto e
	}
	g = 300
	goto a
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
t:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
F:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
G:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	Z = b + 56
	q = D
	n = E
	aa = 2
	goto u
H:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = v
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = v
	goto a
v:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if af < 0 {
		goto H
	}
	ag = af
	goto w
x:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	G = a6
I:
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if j == 0 {
		goto J
	}
	a7 = m.G5
	if j != a7 {
		goto K
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if al != 0 {
		G = al
		goto I
	}
	H = 0
	w = H
	k = H
	l = H
L:
	a9 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[75])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ap == 0 {
		goto M
	}
	bb = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	o = bb
N:
	if o != 0 {
		goto O
	}
	bd = m.G4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn4377(m, i, be)
	a = m.M
	if bf == 0 {
		goto P
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aq
	if x == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	bg = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[76])))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		au = J
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = at + 1
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[76])))
	au = bi
Q:
	Fn4378(m, i, k, w, l)
	a = m.M
	d = au
	goto b
y:
	a5 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	F = a5
	goto z
K:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
R:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
S:
	a8 = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	w = j
	k = I
	l = a8
	goto L
M:
	bc = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	o = bc
	goto N
P:
	Fn4378(m, i, k, w, l)
	a = m.M
	g = 303
	goto a
O:
	av = *(*int32)(unsafe.Add(a, uint32(i)+92))
	y = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = w
	if y == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		d = o
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		d = o
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		d = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = o
	goto b
}
func Fn5236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 74140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+122245, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn4944(m, aD+74089, 548, aD+3579)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 74140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+122245, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[79])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[81])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G27
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn4931(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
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
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn5146(m, l3, I, b+56, b+72, l2, p, aL+74140)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn5146(m, l3, I, b+56, b+72, l2, p, aG+74140)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn4944(m, au+74089, 549, au+3579)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn4947(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn5241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 74644
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+122245, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn4944(m, aD+74593, 563, aD+3579)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 74644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+122245, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[79])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[83])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G27
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn4931(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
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
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn5146(m, l3, I, b+56, b+72, l2, p, aL+74644)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn5146(m, l3, I, b+56, b+72, l2, p, aG+74644)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn4944(m, au+74593, 564, au+3579)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn4947(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn5242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 74459
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+122245, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn4944(m, aD+74408, 566, aD+3579)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 74459
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+122245, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[79])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[84])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G27
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn4931(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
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
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn5146(m, l3, I, b+56, b+72, l2, p, aL+74459)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn5146(m, l3, I, b+56, b+72, l2, p, aG+74459)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn4944(m, au+74408, 567, au+3579)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn4947(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn5261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 81088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+122245, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn4944(m, aD+81037, 729, aD+3579)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 81088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+122245, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[79])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[85])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G27
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn4931(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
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
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn5146(m, l3, I, b+56, b+72, l2, p, aL+81088)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn5146(m, l3, I, b+56, b+72, l2, p, aG+81088)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn4944(m, au+81037, 730, au+3579)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn4947(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn5269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, J, aN, p, K, x, L, y, N, aO, aP, z, O, A, P int32
	var q, aQ, aR, aS, aT, aU, Q, B, C, R, aV, S, T, D, f, g int32
	var aW, aX, aY, aZ, U, V, a0, a1, E, a2, j, W, X, a3, a4, a5 int32
	var Y, c, a6, F, r, a7, a8, a9, Z, e, aa, ba, bb, bc, ab, k int32
	var h, ac, ad, ae, af, ag, ah, ai, aj, bd, be, G, H, ak, al, am int32
	var an, l, i, ao, ap, n, aq, ar, as, at, au, av, aw, I, ax, ay int32
	var az, aA, aB, d, aC, s, aD, aE, t, aF, aG, o, u, bf, bg, bh int32
	var v, aH, aI, w, aJ, aK, aL int32
	var bi int64
	_, _ = aS, bh
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	J = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	bi = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 81835
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+122245, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aL = m.G1
	Fn4944(m, aL+81784, 790, aL+3579)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 81835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+122245, b+32)
	a = m.M
	goto c
y:
	o = f + 2
	goto b
z:
	o = f + 3
	goto b
f:
	V = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[79])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[88])))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a1, E, a2)
	a = m.M
	if j == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		c = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	c = j
l:
	a6 = m.G1
	F = 0
	r = m.Env.PyObject_Repr(m, a0)
	a = m.M
	if r == F {
		h = F
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[89])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a9 = m.G26
	if a8 == a9 {
		e = r
		goto B
	}
	Z = Fn5267(m, r, a7)
	a = m.M
	if Z == 0 {
		h = F
		goto m
	}
	e = Z
B:
	aa = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = Fn5155(m, b+80, 3, bc+468, ab<<25>>31+int32(uint32(ab)>>2)&7)
	a = m.M
	if k != 0 {
		goto C
	}
	h = e
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ae = 792
	if h == 0 {
		d = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		d = ae
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 792
	if ag == 0 {
		aA = ah
		aB = h
		goto o
	}
	d = ah
a:
	aC = m.G1
	Fn4944(m, aC+81784, d, aC+3579)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		D = l2
		goto D
	}
	B = l2
	C = b + 64 + l2<<2
	R = Q
E:
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if aV == 0 {
		o = B
		goto b
	}
	S = B + 1
	T = R + -1
	if T != 0 {
		B = S
		C = C + 4
		R = T
		goto E
	}
	D = S
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = D
	g = b + 64 + D<<2
F:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW == 0 {
		o = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aX != 0 {
		goto G
	}
	o = f + 1
	goto b
v:
	aT = m.G1
	aU = Fn5146(m, l3, K, b+80, b+64, l2, p, aT+81835)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aO = m.G1
	aP = Fn5146(m, l3, K, b+80, b+64, l2, p, aO+81835)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto k
G:
	aY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aZ == 0 {
		goto z
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto F
	}
	goto f
A:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, X, a4)
	a = m.M
	if a5 != 0 {
		goto L
	}
	d = 791
	goto a
q:
	Y = Fn4947(m, E)
	a = m.M
	if Y != 0 {
		c = Y
		goto l
	}
	d = 791
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
o:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aA
	goto a
C:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G27
	if bd == be {
		goto M
	}
	l = c
	i = 0
	ao = b + 76
	ap = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	n = Fn4931(m, l, ao, ap)
	a = m.M
	if i == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	aw = 791
	if n == 0 {
		d = aw
		goto a
	}
	I = 0
	Fn4979(m, n, I, I, I)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		d = aw
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	az = 791
	if ay != 0 {
		d = az
		goto a
	}
	aA = az
	aB = n
	goto o
M:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
O:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
P:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	l = G
	i = H
	ao = b + 72
	ap = 2
	goto N
}
func Fn5935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, aQ, A, B, O, C, aR, aS, j, u, aT, aU, aV, v int32
	var P, D, Q, aW, E, aX, p, R, w, aY, aZ, a0, S, T, U, a1 int32
	var a2, a3, V, W, g, a4, X, a5, Y, a6, a7, c, Z, aa, ab, a8 int32
	var F, a9, q, ac, ad, ba, bb, bc, ae, d, bd, be, G, H, af, ag int32
	var ah, ai, h, e, aj, ak, I, bf, bg, k, al, x, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, i, bh, bi, bj, J, ax, ay, K, az int32
	var y, L, aA, aB, aC, aD, aE, o, l, aF, aG, aH, r, s, aI, aJ int32
	var aK, aL, f, aM, n, z, aN, aO, t int32
	var bk int64
	_, _ = aV, a0
	N = 0
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aQ = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == N {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 95114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122704
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, w+122245, b)
	a = m.M
b:
	W = m.G1
	Fn5788(m, W+95060, 323, W+2753)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		t = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		t = n
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		t = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = n
	goto c
a:
	aM = m.G1
	Fn5788(m, aM+95060, f, aM+2753)
	a = m.M
	n = 0
	goto d
f:
	a4 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[95])))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Y == 0 {
		goto x
	}
	a6 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, g, X)
	a = m.M
	c = a6
y:
	if c != 0 {
		goto z
	}
	o = 0
	l = g
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aH = 328
	if o == 0 {
		f = aH
		goto a
	}
	r = o
	s = aH
l:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		f = s
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		f = s
		goto a
	}
	aK = r
	aL = s
A:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	f = aL
	goto a
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto m
	}
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, U, a2)
	a = m.M
	if a3 != 0 {
		goto C
	}
	f = 328
	goto a
D:
	if j == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	Q = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aW, E, aX)
	a = m.M
	if p == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		g = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	g = p
	goto f
i:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	D = v
	goto g
j:
	C = 0
	aR = m.G1
	aS = Fn5889(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, aR+95114, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < C {
		goto D
	}
	if l2 != 0 {
		D = j
		goto g
	}
	if j != 0 {
		D = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 95114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+122245, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto j
m:
	V = Fn5791(m, E)
	a = m.M
	if V != 0 {
		g = V
		goto f
	}
	f = 328
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
x:
	a7 = m.Env.PyObject_GetAttr(m, g, X)
	a = m.M
	c = a7
	goto y
z:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ab = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[93])))
	F = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[96])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a8, F, a9)
	a = m.M
	if q == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
	d = q
o:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G27
	if bd == be {
		goto H
	}
	h = c
	e = 0
	aj = b + 64 | 4
	ak = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	I = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	k = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	if k == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
K:
	x = m.Env.PyObject_Vectorcall(m, h, aj, ak, k)
	a = m.M
	if e == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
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
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if x != 0 {
		goto L
	}
	f = 328
	goto a
G:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto s
	}
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ad, bb)
	a = m.M
	if bc != 0 {
		goto M
	}
	r = c
	s = 330
	goto l
s:
	ae = Fn5791(m, F)
	a = m.M
	if ae != 0 {
		d = ae
		goto o
	}
	r = c
	s = 330
	goto l
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
H:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
N:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
O:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	h = G
	e = H
	aj = b + 64
	ak = 3
	goto I
J:
	if e == 0 {
		o = h
		l = d
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		o = h
		l = d
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		o = h
		l = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = h
	l = d
	goto e
L:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aw = 333
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		f = aw
		goto a
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[100])))
	bj = m.Env.PyObject_GetOptionalAttr(m, D, bi, b+64)
	a = m.M
	if bj != 0 {
		goto P
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		ay = J
		goto Q
	}
	ax = J + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = ax
Q:
	y = i
	L = ay
R:
	if 1073741823 < L {
		n = y
		goto d
	}
	aA = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		n = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = y
	goto d
S:
	if 1073741823 < K {
		f = aw
		goto a
	}
	aB = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	aC = 333
	if aB == 0 {
		aK = i
		aL = aC
		goto A
	}
	f = aC
	goto a
P:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az == 0 {
		goto S
	}
	y = az
	L = K
	goto R
}
func Fn6400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, c, J, aL, b, v, K, L, n, N, aM, w, aN, aO, d, O int32
	var P, aP, Q, aQ, R, aR, q, aS, aT, aU, S, aV, e, x, T, aW int32
	var o, aX, aY, y, aZ, a0, a1, a2, j, a3, a4, a5, a6, a7, z, U int32
	var V, p, W, X, Y, Z, a8, a9, k, aa, ab, ba, bb, ac, bc, ad int32
	var bd, be, g, A, bf, ae, bg, af, bh, bi, f, r, ag, ah, bj, bk int32
	var ai, aj, B, ak, al, am, an, bl, ao, bm, ap, bn, bo, C, aq, ar int32
	var as, at, au, D, av, aw, ax, ay, az, aA, h, i, aB, E, F, bp int32
	var G, H, I, aC, s, t, aD, aE, aF, l, aG, aH, aI, aJ, u int32
	_ = aU
	aK = m.G0
	c = aK - 32
	m.G0 = c
	if l3 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto g
	}
	aL = m.G1
	Fn6394(m, aL+102021, l3)
	a = m.M
h:
	S = m.G1
	Fn6343(m, S+100945, 83, S+3353)
	a = m.M
	u = 0
e:
	m.G0 = c + 32
	return u
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		u = l
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		u = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = l
	goto e
v:
	aF = m.G1
	Fn6343(m, aF+100945, 84, aF+3353)
	a = m.M
	l = 0
	goto b
j:
	x = 0
	T = 85
	if e == x {
		h = x
		i = T
		goto a
	}
	aW = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[103])))
	aX = m.G5
	if o != aX {
		goto w
	}
	aY = m.G5
	if e != aY {
		goto c
	}
	p = 1
d:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if p == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
y:
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	k = m.Env.PyObject_VectorcallMethod(m, a9, c+24, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k != 0 {
		goto z
	}
	h = 0
	i = 86
a:
	aB = m.G1
	Fn6343(m, aB+100945, i, aB+3353)
	a = m.M
	E = 0
	F = h
m:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	G = E
	H = F
	I = bp
A:
	if 1073741823 < I {
		goto n
	}
	aC = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if H == 0 {
		l = G
		goto b
	}
	s = G
	t = H
B:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		l = s
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		l = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = s
	goto b
C:
	aV = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	e = aV
	goto j
g:
	if l2 != 2 {
		goto D
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		L = v
		goto E
	}
	K = v + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = K
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		w = L
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	w = aM
F:
	if 1073741823 < w {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	d = m.Env.PyObject_VectorcallMethod(m, aO, c+24, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if d == 0 {
		goto v
	}
	aP = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[102])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if R == 0 {
		goto C
	}
	aR = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	e = aR
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 102021
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 27185
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+122245, c)
	a = m.M
	goto h
p:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = az
	i = aA
	goto a
H:
	if 1073741823 < r {
		h = k
		i = A
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	ax = 88
	if aw != 0 {
		h = k
		i = ax
		goto a
	}
	ay = g
	az = k
	aA = ax
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = x
		i = T
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	D = 0
	av = 85
	if au == D {
		ay = e
		az = D
		aA = av
		goto p
	}
	h = D
	i = av
	goto a
c:
	j = m.Env.PyObject_RichCompare(m, e, o, int32(2))
	a = m.M
	if j == 0 {
		goto q
	}
	a3 = m.G22
	if j == a3 {
		goto r
	}
	a4 = m.G21
	if j == a4 {
		goto r
	}
	a5 = m.G5
	if j != a5 {
		goto I
	}
r:
	a6 = m.G22
	z = base.B2i32(j == a6)
J:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if z < 0 {
		goto q
	}
	p = z
	goto d
w:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = m.G25
	if y == aZ {
		goto c
	}
	a0 = m.G24
	if y != a0 {
		goto K
	}
	if e != o {
		goto c
	}
	p = 1
	goto d
K:
	a1 = m.G26
	if y != a1 {
		goto c
	}
	if e == o {
		p = 1
		goto d
	}
	a2 = m.Env.PyUnicode_Equal(m, e, o)
	a = m.M
	p = base.B2i32(a2 != 0)
	goto d
I:
	a7 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	z = a7
	goto J
x:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	C = 0
	aq = m.Env.PyObject_VectorcallMethod(m, bo, c+24, int32(-2147483646), C)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	if aq != 0 {
		E = aq
		F = C
		goto m
	}
	h = C
	i = 91
	goto a
z:
	ba = m.G5
	if k == ba {
		goto M
	}
	bb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[107])))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ad == 0 {
		goto N
	}
	bd = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	g = bd
O:
	A = 88
	if g == 0 {
		h = k
		i = A
		goto a
	}
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[108])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto P
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	f = bh
Q:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto H
	}
	if 1073741823 < r {
		goto u
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ai = m.Env.PyObject_VectorcallMethod(m, bk, c+24, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto f
	}
	B = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		al = B
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto f
	}
	al = ak
S:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if ai == 0 {
		h = k
		i = A
		goto a
	}
	E = ai
	F = k
	goto m
M:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = m.G5
	if an <= 1073741823 {
		goto T
	}
	s = d
	t = bl
	goto B
N:
	be = m.Env.PyObject_GetAttr(m, b, ac)
	a = m.M
	g = be
	goto O
P:
	bi = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	f = bi
	goto Q
T:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	bm = m.G5
	G = d
	H = bm
	I = ao
	goto A
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aE, b, aF, y, z, I, A, aG, aH, g, t, aI, aJ, aK, u int32
	var J, v, K, aL, B, aM, n, L, w, aN, aO, aP, N, O, P, aQ int32
	var aR, aS, Q, d, aT, aU, C, D, R, S, T, U, V, j, o, W int32
	var X, k, Y, Z, aa, ab, ac, aV, E, aW, p, ad, ae, aX, aY, aZ int32
	var af, e, a0, a1, F, G, ag, ah, ai, aj, q, ak, l, al, c, am int32
	var an, ao, ap, a2, a3, a4, a5, aq, ar, h, as, a6, a7, r, at, au int32
	var av, aw, ax, ay, f, az, aA, i, x, aB, aC, aD, s int32
	var a8 int64
	_, _ = aK, aP
	H = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aF = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == H {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 16535
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122704
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, w+122245, b)
	a = m.M
b:
	aD = m.G1
	Fn6592(m, aD+16509, 111, aD+1845)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = i
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		s = i
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = i
	goto c
a:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		i = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = f
	goto d
m:
	f = 0
	goto a
e:
	ay = m.G1
	Fn6592(m, ay+16509, 117, ay+1845)
	a = m.M
	goto m
f:
	ax = m.G1
	Fn6592(m, ax+16509, 115, ax+1845)
	a = m.M
	i = 0
	goto d
g:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G27
	if aT == aU {
		goto x
	}
	V = b + 68
	j = 0
	o = d
	W = -2147483648
y:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	k = Fn6585(m, o, V, W)
	a = m.M
	if j == X {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if k == 0 {
		goto f
	}
	ac = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[111])))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[113])))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aV, E, aW)
	a = m.M
	if p == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		e = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	e = p
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = m.G27
	if a0 == a1 {
		goto A
	}
	q = e
	ak = b + 68
	l = 0
	al = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c = Fn6585(m, q, ak, al)
	a = m.M
	if l == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if c == 0 {
		goto e
	}
	a2 = m.G22
	if c == a2 {
		goto q
	}
	a3 = m.G21
	if c == a3 {
		goto q
	}
	a4 = m.G5
	if c != a4 {
		goto C
	}
q:
	a5 = m.G22
	ar = base.B2i32(c == a5)
D:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar == 0 {
		goto E
	}
	if 1073741823 < h {
		goto r
	}
	as = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a6 = m.G22
	a7 = m.G21
	if v == k {
		goto F
	}
	r = a6
G:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		f = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	f = r
	goto a
H:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto I
	}
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, P, aR)
	a = m.M
	if aS == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	Q = Fn6594(m, B)
	a = m.M
	if Q == 0 {
		goto f
	}
	d = Q
	goto g
J:
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	K = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	B = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aL, B, aM)
	a = m.M
	if n == 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		d = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	d = n
	goto g
k:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto j
l:
	A = 0
	aG = m.G1
	aH = Fn6643(m, l3, l1+l2<<2, b+64, A, b+60, l2, y, aG+16535, A)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < A {
		goto J
	}
	if l2 != 0 {
		v = g
		goto j
	}
	if g != 0 {
		v = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 16535
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122704
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+122245, b+32)
	a = m.M
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
x:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
N:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto s
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	V = b + 64
	j = D
	o = C
	W = 1
	goto y
z:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto O
	}
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, ae, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	af = Fn6594(m, E)
	a = m.M
	if af == 0 {
		goto e
	}
	e = af
	goto o
A:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
P:
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	q = F
	ak = b + 64
	l = G
	al = 3
	goto B
R:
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
	aw = m.G1
	Fn6592(m, aw+16509, 117, aw+1845)
	a = m.M
	goto m
C:
	aq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aq < 0 {
		goto R
	}
	ar = aq
	goto D
E:
	if 1073741823 < h {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
F:
	r = a7
	goto G
}
func Fn7762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, X, aU, t, Y, G, Z, H, aa, I, aV, aW, J, ab, K int32
	var ac, u, aX, aY, aZ, L, a0, a1, ad, N, O, ae, a2, af, ag, P int32
	var i, j, a3, a4, a5, a6, ah, a7, ai, f, c, a8, aj, a9, ba, g int32
	var v, Q, ak, al, am, an, ao, ap, bb, aq, bc, ar, bd, be, o, bf int32
	var as, bg, at, bh, bi, w, d, bj, au, bk, av, bl, bm, p, aw, bn int32
	var ax, bo, ay, bp, bq, x, e, az, aA, k, aB, aC, aD, aE, aF, q int32
	var aG, aH, R, y, z, A, B, S, T, U, V, W, aI, aJ, l, n int32
	var aK, aL, h, C, aM, aN, r, D, br, bs, bt, E, aO, aP, F, aQ int32
	var aR, aS, s int32
	var bu int64
	_, _ = aZ, bt
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+122245, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aS = m.G1
	Fn7562(m, aS+98671, 1655, aS+2283)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+122245, b+32)
	a = m.M
	goto b
w:
	r = i + 2
	goto a
x:
	r = i + 3
	goto a
e:
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[116])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto y
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	g = a9
z:
	v = 1656
	Q = 0
	if g == Q {
		goto n
	}
	ak = m.Env.PyObject_IsInstance(m, f, g)
	a = m.M
	if ak == -1 {
		aG = g
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ak != 0 {
		goto A
	}
	an = m.G21
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		l = c
		n = an
		goto h
	}
	ap = m.G21
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	l = c
	n = ap
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		h = n
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		h = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = h
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		s = h
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = h
	goto d
q:
	ad = (2 - l2) & 3
	if ad == 0 {
		P = l2
		goto B
	}
	N = l2
	O = b + 72 + l2<<2
	ae = ad
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a2 == 0 {
		r = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		N = af
		O = O + 4
		ae = ag
		goto C
	}
	P = af
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = P
	j = b + 72 + P<<2
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		r = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto E
	}
	r = i + 1
	goto a
t:
	L = 0
	a0 = m.G1
	a1 = Fn7687(m, l3, Y, b+56, L, b+72, l2, t, a0+99132, L)
	a = m.M
	if a1 < L {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	aV = m.G1
	aW = Fn7687(m, l3, Y, b+56, I, b+72, l2, t, aV+99132, I)
	a = m.M
	if aW < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto x
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto D
	}
	goto e
y:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	g = ba
	goto z
j:
	Fn7518(m, T)
	a = m.M
	Fn7518(m, S)
	a = m.M
	Fn7518(m, V)
	a = m.M
	Fn7518(m, U)
	a = m.M
	aI = m.G1
	Fn7562(m, aI+98671, W, aI+2283)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		h = Q
		goto i
	}
	l = aJ
	n = Q
	goto h
f:
	S = y
	T = z
	U = 0
	V = A
	W = B
	goto j
n:
	R = 0
	y = R
	z = R
	A = R
	B = v
	goto f
o:
	aH = 0
	y = aH
	z = aG
	A = aH
	B = v
	goto f
A:
	bb = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[117])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ar == 0 {
		goto J
	}
	bd = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bd
K:
	if o == 0 {
		goto n
	}
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto L
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	w = bh
M:
	if w == 0 {
		aG = o
		goto o
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto N
	}
	y = w
	z = o
	A = 0
	B = v
	goto f
J:
	be = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = be
	goto K
L:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	w = bi
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	bj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[117])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if av == 0 {
		goto O
	}
	bl = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	p = bl
P:
	if p != 0 {
		goto Q
	}
	aw = 0
	az = aw
	aA = aw
R:
	S = az
	T = aA
	U = 0
	V = d
	W = 1657
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	p = bm
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	k = m.Env.PyObject_RichCompare(m, d, e, int32(2))
	a = m.M
	if k != 0 {
		goto T
	}
	aB = 0
	S = aB
	T = aB
	U = e
	V = d
	W = v
	goto j
Q:
	bn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[118])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ay == 0 {
		goto U
	}
	bp = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	x = bp
V:
	if x != 0 {
		goto W
	}
	y = p
	z = 0
	A = d
	B = 1658
	goto f
U:
	bq = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	x = bq
	goto V
W:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto S
	}
	az = p
	aA = x
	goto R
T:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	if q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	if q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = c
	n = k
	goto h
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, F, aB, G, w, x, H, y, I, aC, aD, J, l, K, z int32
	var aE, n, aF, aG, aH, o, L, N, p, O, A, B, P, q, Q, e int32
	var aI, R, S, aJ, aK, g, aL, T, U, V, aM, aN, aO, r, W, X int32
	var Y, C, D, Z, aa, ab, ac, h, ad, i, ae, d, af, ag, ah, ai int32
	var aP, aQ, aR, aS, aT, aU, aV, s, aj, ak, al, aW, t, am, an, ao int32
	var c, E, ap, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, aq, ar, j, as, at, au, av, f, u, aw, ax int32
	var v, ay, az, k int32
	var bf int64
	_, _, _, _, _ = aH, aL, aO, aZ, be
	aA = m.G0
	b = aA - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	bf = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 71570
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	T = g + 6388
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto y
	}
	U = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto A
	}
	V = g + 27185
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+122245, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	Y = m.G1
	Fn8000(m, Y+71515, 534, Y+3548)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = Fn7993(m, i, ad, ae)
	a = m.M
	if h == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	aP = m.G5
	if d != aP {
		goto C
	}
	aQ = m.G1
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+61584)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	au = d
D:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a:
	av = m.G1
	Fn8000(m, av+71515, 538, av+3548)
	a = m.M
	f = 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		k = f
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		k = f
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = f
	goto d
E:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
F:
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
G:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	h = D
	ad = b + 88
	i = C
	ae = 2
	goto o
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = m.G27
	if aJ == aK {
		goto E
	}
	h = 0
	ad = b + 92
	i = e
	ae = -2147483647
	goto o
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto s
	case 1:
		goto I
	default:
		goto v
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
m:
	aC = m.G1
	aD = Fn8137(m, l3, l1+l2<<2, b+88, b+104, l2, w, aC+71570)
	a = m.M
	if aD < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		z = J
		goto J
	}
	l = *(*int32)(unsafe.Add(a, uint32(G)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	z = l
J:
	if l2 != 0 {
		e = z
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		e = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 71570
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 122704
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+122245, b+64)
	a = m.M
	goto g
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto m
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto n
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if A != 0 {
		e = A
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	e = q
	goto f
I:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	A = p
	goto s
w:
	T = g + 6849
	goto x
y:
	U = 1
	goto z
A:
	V = g + 122704
	goto B
C:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G9
	if aT != aU {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV != 1 {
		goto R
	}
	c = d
b:
	E = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if E != 0 {
		goto S
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 23686
	aX = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, ap+61685, b+32)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto a
	}
	au = c
	goto D
t:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = ao
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	aW = m.G9
	t = Fn7993(m, aW, b+92, -2147483647)
	a = m.M
	if t == al {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		c = t
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		c = t
		goto b
	}
	ao = t
	goto t
R:
	s = m.Env.PyDict_Copy(m, d)
	a = m.M
	if s == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		c = s
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak == 0 {
		ao = s
		goto t
	}
	c = s
	goto b
T:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= j {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto e
S:
	a0 = m.G5
	if E == a0 {
		a1 = m.G1
		a2 = m.G10
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
		m.Env.PyErr_SetString(m, a3, a1+61584)
		a = m.M
		goto k
	}
	a4 = m.Env.PyDict_Update(m, c, E)
	a = m.M
	if -1 < a4 {
		goto T
	}
	a5 = m.G4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_ExceptionMatches(m, a6)
	a = m.M
	if a7 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = m.G1
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, bb+54983, b+48)
	a = m.M
	goto k
}
func Fn8294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, D, aB, o, E, v, F, w, G, aC, aD, x, H, y, I int32
	var p, aE, aF, aG, aH, aI, J, z, A, K, aJ, L, N, B, h, i int32
	var aK, aL, aM, aN, O, k, c, d, P, aO, aP, aQ, Q, aR, aS, aT int32
	var R, aU, aV, aW, S, aX, T, aY, U, aZ, a0, e, a1, V, a2, W int32
	var a3, a4, j, X, Y, a5, a6, q, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, a7, r, C, aq, f, ar, as int32
	var g, at, au, l, s, a8, a9, ba, t, av, aw, u, ax, ay, az, n int32
	var bb int64
	_, _ = aG, ba
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bb = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	E = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 79380
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+122245, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	az = m.G1
	Fn8000(m, az+79340, 2255, az+3548)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 79380
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+122245, b+32)
	a = m.M
	goto c
y:
	l = h + 2
	goto a
z:
	l = h + 3
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto g
	}
	P = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[123])))
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[124])))
	aQ = m.Env.PyDict_SetItem(m, d, aO, aP)
	a = m.M
	if aQ < 0 {
		goto j
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[125])))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[126])))
	aT = m.Env.PyDict_SetItem(m, d, aR, aS)
	a = m.M
	if aT < 0 {
		goto j
	}
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[127])))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[128])))
	aW = m.Env.PyDict_SetItem(m, d, aU, aV)
	a = m.M
	if aW < 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
A:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[129])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if U == 0 {
		goto B
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aZ
C:
	if e == 0 {
		goto n
	}
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[124])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto D
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	j = a3
E:
	if j == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483644), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if q == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto F
	}
	f = d
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		g = f
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		g = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
k:
	if k == 0 {
		n = g
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		n = g
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto e
s:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto G
	}
	z = l2
	A = b + 56 + l2<<2
	K = J
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ == 0 {
		l = z
		goto a
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto H
	}
	B = L
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 56 + B<<2
I:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		l = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto J
	}
	l = h + 1
	goto a
v:
	aH = m.G1
	aI = Fn8137(m, l3, E, b+64, b+56, l2, o, aH+79380)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aC = m.G1
	aD = Fn8137(m, l3, E, b+64, b+56, l2, o, aC+79380)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto m
J:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto z
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto I
	}
	goto f
t:
	if 1073741823 < C {
		f = r
		goto h
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
	goto h
b:
	ap = m.G1
	Fn8000(m, ap+79340, 2265, ap+3548)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 0
	C = a7
	goto t
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if e == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	aj = m.G1
	Fn8000(m, aj+79340, 2264, aj+3548)
	a = m.M
	ak = 0
	if c != 0 {
		f = ak
		goto h
	}
	g = ak
	goto k
j:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
B:
	a0 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = a0
	goto C
D:
	a4 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	j = a4
	goto E
F:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	r = d
	C = ag
	goto t
}
func Fn8295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, D, aB, o, E, v, F, w, G, aC, aD, x, H, y, I int32
	var p, aE, aF, aG, aH, aI, J, z, A, K, aJ, L, N, B, h, i int32
	var aK, aL, aM, aN, O, k, c, d, P, aO, aP, aQ, Q, aR, aS, aT int32
	var R, aU, aV, aW, S, aX, T, aY, U, aZ, a0, e, a1, V, a2, W int32
	var a3, a4, j, X, Y, a5, a6, q, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, a7, r, C, aq, f, ar, as int32
	var g, at, au, l, s, a8, a9, ba, t, av, aw, u, ax, ay, az, n int32
	var bb int64
	_, _ = aG, ba
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bb = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	E = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 79318
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+122245, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	az = m.G1
	Fn8000(m, az+79278, 2268, az+3548)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 79318
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+122245, b+32)
	a = m.M
	goto c
y:
	l = h + 2
	goto a
z:
	l = h + 3
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto g
	}
	P = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[123])))
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[124])))
	aQ = m.Env.PyDict_SetItem(m, d, aO, aP)
	a = m.M
	if aQ < 0 {
		goto j
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[125])))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[131])))
	aT = m.Env.PyDict_SetItem(m, d, aR, aS)
	a = m.M
	if aT < 0 {
		goto j
	}
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[127])))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[128])))
	aW = m.Env.PyDict_SetItem(m, d, aU, aV)
	a = m.M
	if aW < 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
A:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[129])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if U == 0 {
		goto B
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aZ
C:
	if e == 0 {
		goto n
	}
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[124])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto D
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	j = a3
E:
	if j == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483644), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if q == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto F
	}
	f = d
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		g = f
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		g = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
k:
	if k == 0 {
		n = g
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		n = g
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto e
s:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto G
	}
	z = l2
	A = b + 56 + l2<<2
	K = J
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ == 0 {
		l = z
		goto a
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto H
	}
	B = L
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 56 + B<<2
I:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		l = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto J
	}
	l = h + 1
	goto a
v:
	aH = m.G1
	aI = Fn8137(m, l3, E, b+64, b+56, l2, o, aH+79318)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aC = m.G1
	aD = Fn8137(m, l3, E, b+64, b+56, l2, o, aC+79318)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto m
J:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto z
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto I
	}
	goto f
t:
	if 1073741823 < C {
		f = r
		goto h
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
	goto h
b:
	ap = m.G1
	Fn8000(m, ap+79278, 2279, ap+3548)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 0
	C = a7
	goto t
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if e == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	aj = m.G1
	Fn8000(m, aj+79278, 2278, aj+3548)
	a = m.M
	ak = 0
	if c != 0 {
		f = ak
		goto h
	}
	g = ak
	goto k
j:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
B:
	a0 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = a0
	goto C
D:
	a4 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	j = a4
	goto E
F:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	r = d
	C = ag
	goto t
}
func Fn8445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aZ, c, a0, H, I, Q, a1, a2, i, B, a3, a4, a5, C, R int32
	var b, a6, S, a7, T, a8, D, a9, ba, bb, U, V, bc, k, l, bd int32
	var W, be, X, bf, bg, n, Y, Z, bh, bi, aa, bj, ab, bk, bl, e int32
	var bm, bn, ac, ad, ae, bo, J, E, af, ag, ah, ai, f, bp, aj, bq int32
	var ak, br, bs, g, al, bt, am, bu, an, bv, bw, j, bx, ao, by, ap int32
	var bz, bA, o, K, L, N, bB, aq, bC, ar, bD, bE, q, bF, as, bG int32
	var at, bH, bI, F, d, au, av, r, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, p int32
	var s, t, u, v, w, x, y, z, A, aS, aT, aU, G, aV, aW, aX int32
	var aY, O int32
	var bJ int64
	_, _ = a5, bb
	P = 0
	aZ = m.G0
	c = aZ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = P
	a0 = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bJ
	if l3 == P {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 102913
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 122704
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, D+122245, c)
	a = m.M
a:
	aY = m.G1
	Fn8389(m, aY+102269, 124, aY+1881)
	a = m.M
	O = 0
g:
	m.G0 = c + 80
	return O
h:
	if k != 0 {
		goto t
	}
	l = 0
	aw = l
	ax = l
	ay = l
	az = l
	aA = 127
	aB = l
	aC = l
u:
	aD = 0
	s = aw
	t = ax
	u = aD
	v = ay
	w = az
	x = aA
	y = aB
	z = aC
	A = aD
c:
	Fn8367(m, u)
	a = m.M
	Fn8367(m, A)
	a = m.M
	Fn8367(m, s)
	a = m.M
	Fn8367(m, v)
	a = m.M
	Fn8367(m, w)
	a = m.M
	Fn8367(m, y)
	a = m.M
	Fn8367(m, z)
	a = m.M
	Fn8367(m, t)
	a = m.M
	aS = m.G1
	Fn8389(m, aS+102269, x, aS+1881)
	a = m.M
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aU == aT {
		O = 0
		goto g
	}
	G = aU
	aV = aT
v:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	O = aV
	goto g
w:
	bc = m.Env.PyObject_GetAttr(m, b, S)
	a = m.M
	k = bc
	goto h
x:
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
	goto a
d:
	a6 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[133])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if T == 0 {
		goto w
	}
	a8 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, b, S)
	a = m.M
	k = a8
	goto h
e:
	if l2 != 1 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	b = C
	goto d
f:
	a1 = m.G1
	a2 = Fn8446(m, l3, l1+l2<<2, c+64, c+76, l2, H, a1+102913)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a2 < 0 {
		goto x
	}
	if l2 != 0 {
		b = i
		goto d
	}
	if i != 0 {
		b = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 102913
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 122704
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, B+122245, c+32)
	a = m.M
	goto a
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Q + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	goto f
j:
	p = 0
	s = aR
	t = p
	u = k
	v = p
	w = p
	x = 128
	y = p
	z = p
	A = p
	goto c
k:
	aR = 0
	goto j
l:
	aQ = 0
	s = aL
	t = aQ
	u = k
	v = aM
	w = aN
	x = aO
	y = aP
	z = aQ
	A = f
	goto c
m:
	aL = aH
	aM = aI
	aN = aJ
	aO = aK
	aP = 0
	goto l
A:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	h = 0
	aG = m.Env.PyLong_FromSsize_t(m, av)
	a = m.M
	if aG != 0 {
		G = b
		aV = aG
		goto v
	}
	s = h
	t = h
	u = h
	v = h
	w = h
	x = au
	y = h
	z = h
	A = h
	goto c
t:
	bd = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[134])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if X == 0 {
		goto B
	}
	bf = m.T0[X].(func(*base.Module, int32, int32) int32)(m, b, W)
	a = m.M
	n = bf
C:
	if n == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bh = m.G5
	if n == bh {
		goto D
	}
	bi = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[134])))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ab == 0 {
		goto E
	}
	bk = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, b, aa)
	a = m.M
	e = bk
F:
	if e == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G29
	if bm != bn {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac <= 1073741823 {
		goto H
	}
	f = e
b:
	bp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[135])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ak == 0 {
		goto I
	}
	br = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, b, aj)
	a = m.M
	g = br
J:
	if g != 0 {
		goto K
	}
	al = 0
	K = al
	L = al
	N = 129
p:
	aH = K
	aI = L
	aJ = 0
	aK = N
	goto m
B:
	bg = m.Env.PyObject_GetAttr(m, b, W)
	a = m.M
	n = bg
	goto C
D:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		f = ag
		goto b
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	f = ai
	goto b
E:
	bl = m.Env.PyObject_GetAttr(m, b, aa)
	a = m.M
	e = bl
	goto F
q:
	if 1073741823 < J {
		f = E
		goto b
	}
	af = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		f = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = E
	goto b
G:
	ae = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if ae == 0 {
		aR = e
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	J = bo
	E = ae
	goto q
H:
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	J = ad
	E = e
	goto q
I:
	bs = m.Env.PyObject_GetAttr(m, b, aj)
	a = m.M
	g = bs
	goto J
L:
	bB = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[138])))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ar == 0 {
		goto M
	}
	bD = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, aq)
	a = m.M
	q = bD
N:
	if q != 0 {
		goto O
	}
	aH = j
	aI = g
	aJ = o
	aK = 132
	goto m
K:
	bt = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[136])))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if an == 0 {
		goto P
	}
	bv = m.T0[an].(func(*base.Module, int32, int32) int32)(m, b, am)
	a = m.M
	j = bv
Q:
	if j != 0 {
		goto R
	}
	K = 0
	L = g
	N = 130
	goto p
P:
	bw = m.Env.PyObject_GetAttr(m, b, am)
	a = m.M
	j = bw
	goto Q
R:
	bx = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[137])))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ap == 0 {
		goto S
	}
	bz = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, b, ao)
	a = m.M
	o = bz
T:
	if o != 0 {
		goto L
	}
	K = j
	L = g
	N = 131
	goto p
S:
	bA = m.Env.PyObject_GetAttr(m, b, ao)
	a = m.M
	o = bA
	goto T
M:
	bE = m.Env.PyObject_GetAttr(m, b, aq)
	a = m.M
	q = bE
	goto N
O:
	bF = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[139])))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if at == 0 {
		goto U
	}
	bH = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	F = bH
V:
	if F != 0 {
		goto W
	}
	aL = j
	aM = g
	aN = o
	aO = 133
	aP = q
	goto l
U:
	bI = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	F = bI
	goto V
W:
	d = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if d == 0 {
		s = j
		t = 0
		u = k
		v = g
		w = o
		x = 127
		y = q
		z = F
		A = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	au = 125
	av = m.Env.PyObject_Hash(m, d)
	a = m.M
	if av != -1 {
		goto A
	}
	r = 0
	aw = r
	ax = d
	ay = r
	az = r
	aA = au
	aB = r
	aC = r
	goto u
}
func Fn9955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, W, b, c, l, n, t, o, X, Y, Z, aa, u, ab, ac, ad int32
	var ae, v, af, ag, ah, ai, w, aj, ak, al, am, x, an, ao, ap, aq int32
	var y, ar, as, at, au, z, av, aw, ax, ay, A, az, aA, aB, aC, B int32
	var aD, aE, aF, aG, C, aH, aI, aJ, aK, D, aL, aM, aN, h, aO, aP int32
	var aQ, p, E, aR, d, aS, F, aT, G, aU, aV, aW, e, aX, H, aY int32
	var I, aZ, a0, a1, f, a2, J, a3, K, a4, a5, a6, L, a7, a8, a9 int32
	var N, ba, q, i, O, P, bb, Q, j, bc, bd, be, r, k, R, S int32
	var T, U, V int32
	var g, bf, bg, bh, bi, bj, bk int64
	_, _ = aQ, be
	s = 0
	W = m.G0
	b = W - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == s {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 16441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 122704
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, j+122245, b)
	a = m.M
a:
	r = 0
m:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+r)))
	if k == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	T = r + 4
	if T != 44 {
		r = T
		goto m
	}
	U = m.G1
	Fn9830(m, U+16417, 121, U+2063)
	a = m.M
	V = 0
n:
	m.G0 = b + 160
	return V
c:
	a9 = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < N {
		goto o
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = N + 1
o:
	q = 0
p:
	i = *(*int32)(unsafe.Add(a, uint32(b+112+q)))
	if i == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	bb = m.G5
	Q = q + 4
	if Q != 44 {
		q = Q
		goto p
	}
	V = bb
	goto n
e:
	if l2 != 1 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	aR = m.G22
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d < 1073741824 {
		goto r
	}
	aS = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
s:
	aT = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
g:
	aV = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	aW = m.G21
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	if e < 1073741824 {
		goto t
	}
	aX = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
u:
	aY = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
h:
	a0 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	if f < 1073741824 {
		goto v
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
i:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
j:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = m.G47
	L = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < L {
		goto w
	}
	a7 = m.G47
	*(*int32)(unsafe.Add(a, uint32(a7))) = L + 1
w:
	a8 = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	goto c
f:
	o = 0
	X = m.G1
	Y = Fn9948(m, l3, l1+l2<<2, b+64, o, b+112, l2, l, X+16441, o)
	a = m.M
	if Y < o {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z != 0 {
		goto x
	}
	aa = m.G22
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < u {
		goto y
	}
	ab = m.G22
	*(*int32)(unsafe.Add(a, uint32(ab))) = u + 1
y:
	ac = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad != 0 {
		goto z
	}
	ae = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v {
		goto A
	}
	af = m.G22
	*(*int32)(unsafe.Add(a, uint32(af))) = v + 1
A:
	ag = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		goto B
	}
	ai = m.G22
	w = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < w {
		goto C
	}
	aj = m.G22
	*(*int32)(unsafe.Add(a, uint32(aj))) = w + 1
C:
	ak = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto D
	}
	am = m.G21
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < x {
		goto E
	}
	an = m.G21
	*(*int32)(unsafe.Add(a, uint32(an))) = x + 1
E:
	ao = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
D:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		goto F
	}
	aq = m.G21
	y = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < y {
		goto G
	}
	ar = m.G21
	*(*int32)(unsafe.Add(a, uint32(ar))) = y + 1
G:
	as = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
F:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at != 0 {
		goto H
	}
	au = m.G21
	z = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < z {
		goto I
	}
	av = m.G21
	*(*int32)(unsafe.Add(a, uint32(av))) = z + 1
I:
	aw = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax != 0 {
		goto J
	}
	ay = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < A {
		goto K
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = A + 1
K:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
J:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aB != 0 {
		goto L
	}
	aC = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < B {
		goto M
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = B + 1
M:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
L:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF != 0 {
		goto N
	}
	aG = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < C {
		goto O
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = C + 1
O:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ != 0 {
		goto P
	}
	aK = m.G47
	D = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < D {
		goto Q
	}
	aL = m.G47
	*(*int32)(unsafe.Add(a, uint32(aL))) = D + 1
Q:
	aM = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
P:
	if l2 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 16441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 122704
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, h+122245, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	goto f
S:
	G = m.G22
	*(*int32)(unsafe.Add(a, uint32(G))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if 1073741821 < d {
		goto g
	}
	aU = m.G22
	*(*int32)(unsafe.Add(a, uint32(aU))) = d + 3
	goto g
r:
	F = m.G22
	*(*int32)(unsafe.Add(a, uint32(F))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if d != 1073741823 {
		goto S
	}
	goto s
T:
	I = m.G21
	*(*int32)(unsafe.Add(a, uint32(I))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	if 1073741821 < e {
		goto h
	}
	aZ = m.G21
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e + 3
	goto h
t:
	H = m.G21
	*(*int32)(unsafe.Add(a, uint32(H))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	if e != 1073741823 {
		goto T
	}
	goto u
U:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	if 1073741821 < f {
		goto j
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = f + 3
	goto j
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	if f != 1073741823 {
		goto U
	}
	goto i
	goto i
}
func Fn9971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aO, b, aP, y, z, I, A, aQ, aR, f, u, aS, aT, aU, v int32
	var J, l, K, aV, B, aW, n, L, w, aX, aY, aZ, N, O, P, a0 int32
	var a1, a2, Q, c, R, a3, C, a4, o, S, T, a5, a6, a7, U, e int32
	var a8, V, a9, W, ba, bb, d, X, Y, bc, Z, bd, aa, be, bf, g int32
	var bg, bh, D, E, ab, ac, ad, ae, p, h, af, ag, ah, q, ai, aj int32
	var ak, al, am, an, ao, bi, bj, F, G, ap, aq, ar, as, r, i, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, j, k, aE, aF, aG, aH int32
	var aI, aJ, aK, s, x, aL, aM, aN, t int32
	var bk int64
	_, _ = aU, aZ
	H = 0
	aO = m.G0
	b = aO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aP = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	if l3 == H {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 85191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122704
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+122245, b)
	a = m.M
b:
	aN = m.G1
	Fn9830(m, aN+85067, 271, aN+2063)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		t = s
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		t = s
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = s
	goto c
a:
	aK = m.G1
	Fn9830(m, aK+85067, 272, aK+2063)
	a = m.M
	s = 0
	goto k
d:
	R = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[147])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a3, C, a4)
	a = m.M
	if o == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		e = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	e = o
l:
	a8 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[149])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if W == 0 {
		goto A
	}
	ba = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	d = ba
B:
	if d == 0 {
		aD = e
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[150])))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aa == 0 {
		goto C
	}
	be = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	g = be
D:
	if g != 0 {
		goto E
	}
	j = d
	k = 0
o:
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
	if k == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	if j == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
F:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto G
	}
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, P, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Q = Fn9836(m, B)
	a = m.M
	if Q == 0 {
		goto a
	}
	c = Q
	goto d
H:
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	K = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[147])))
	B = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[148])))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aV, B, aW)
	a = m.M
	if n == 0 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	c = n
	goto d
i:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	l = v
	goto f
j:
	A = 0
	aQ = m.G1
	aR = Fn9948(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aQ+85191, A)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR < A {
		goto H
	}
	if l2 != 0 {
		l = f
		goto f
	}
	if f != 0 {
		l = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 85191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+122245, b+32)
	a = m.M
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
m:
	j = 0
	k = aD
	goto o
q:
	aD = 0
	goto m
z:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, T, a6)
	a = m.M
	if a7 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn9836(m, C)
	a = m.M
	if U == 0 {
		goto q
	}
	e = U
	goto l
A:
	bb = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	d = bb
	goto B
C:
	bf = m.Env.PyObject_GetAttr(m, l, Z)
	a = m.M
	g = bf
	goto D
E:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G27
	if bg == bh {
		goto L
	}
	p = d
	h = 0
	af = b + 60
	ag = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ah = 0
	q = Fn9827(m, p, af, ag, ah)
	a = m.M
	if h == ah {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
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
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if q != 0 {
		goto N
	}
	ao = 0
	j = ao
	k = ao
	goto o
L:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
P:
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
	p = D
	h = E
	af = b + 56
	ag = 2
	goto M
N:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G27
	if bi == bj {
		goto Q
	}
	r = c
	i = 0
	at = b + 60
	au = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	av = 0
	aw = Fn9827(m, r, at, au, av)
	a = m.M
	if i == av {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if aw != 0 {
		s = aw
		goto k
	}
	goto a
Q:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
T:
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
	r = F
	i = G
	at = b + 56
	au = 2
	goto R
}
func Fn10993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, X, aU, t, Y, G, Z, H, aa, I, aV, aW, J, ab, K int32
	var ac, u, aX, aY, aZ, L, a0, a1, ad, N, O, ae, a2, af, ag, P int32
	var i, j, a3, a4, a5, a6, ah, a7, ai, f, c, a8, aj, a9, ba, g int32
	var v, Q, ak, al, am, an, ao, ap, bb, aq, bc, ar, bd, be, o, bf int32
	var as, bg, at, bh, bi, w, d, bj, au, bk, av, bl, bm, p, aw, bn int32
	var ax, bo, ay, bp, bq, x, e, az, aA, k, aB, aC, aD, aE, aF, q int32
	var aG, aH, R, y, z, A, B, S, T, U, V, W, aI, aJ, l, n int32
	var aK, aL, h, C, aM, aN, r, D, br, bs, bt, E, aO, aP, F, aQ int32
	var aR, aS, s int32
	var bu int64
	_, _ = aZ, bt
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto l
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+122245, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aS = m.G1
	Fn10771(m, aS+98711, 1214, aS+2309)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+122245, b+32)
	a = m.M
	goto b
w:
	r = i + 2
	goto a
x:
	r = i + 3
	goto a
e:
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[153])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto y
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	g = a9
z:
	v = 1215
	Q = 0
	if g == Q {
		goto n
	}
	ak = m.Env.PyObject_IsInstance(m, f, g)
	a = m.M
	if ak == -1 {
		aG = g
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ak != 0 {
		goto A
	}
	an = m.G21
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		l = c
		n = an
		goto h
	}
	ap = m.G21
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	l = c
	n = ap
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		h = n
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		h = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = h
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		s = h
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = h
	goto d
q:
	ad = (2 - l2) & 3
	if ad == 0 {
		P = l2
		goto B
	}
	N = l2
	O = b + 72 + l2<<2
	ae = ad
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a2 == 0 {
		r = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		N = af
		O = O + 4
		ae = ag
		goto C
	}
	P = af
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = P
	j = b + 72 + P<<2
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		r = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto E
	}
	r = i + 1
	goto a
t:
	L = 0
	a0 = m.G1
	a1 = Fn10889(m, l3, Y, b+56, L, b+72, l2, t, a0+99132, L)
	a = m.M
	if a1 < L {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	aV = m.G1
	aW = Fn10889(m, l3, Y, b+56, I, b+72, l2, t, aV+99132, I)
	a = m.M
	if aW < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto x
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto D
	}
	goto e
y:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	g = ba
	goto z
j:
	Fn10740(m, T)
	a = m.M
	Fn10740(m, S)
	a = m.M
	Fn10740(m, V)
	a = m.M
	Fn10740(m, U)
	a = m.M
	aI = m.G1
	Fn10771(m, aI+98711, W, aI+2309)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		h = Q
		goto i
	}
	l = aJ
	n = Q
	goto h
f:
	S = y
	T = z
	U = 0
	V = A
	W = B
	goto j
n:
	R = 0
	y = R
	z = R
	A = R
	B = v
	goto f
o:
	aH = 0
	y = aH
	z = aG
	A = aH
	B = v
	goto f
A:
	bb = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[154])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ar == 0 {
		goto J
	}
	bd = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bd
K:
	if o == 0 {
		goto n
	}
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[155])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto L
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	w = bh
M:
	if w == 0 {
		aG = o
		goto o
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto N
	}
	y = w
	z = o
	A = 0
	B = v
	goto f
J:
	be = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = be
	goto K
L:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	w = bi
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	bj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[154])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if av == 0 {
		goto O
	}
	bl = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	p = bl
P:
	if p != 0 {
		goto Q
	}
	aw = 0
	az = aw
	aA = aw
R:
	S = az
	T = aA
	U = 0
	V = d
	W = 1216
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	p = bm
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	k = m.Env.PyObject_RichCompare(m, d, e, int32(2))
	a = m.M
	if k != 0 {
		goto T
	}
	aB = 0
	S = aB
	T = aB
	U = e
	V = d
	W = v
	goto j
Q:
	bn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[155])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ay == 0 {
		goto U
	}
	bp = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	x = bp
V:
	if x != 0 {
		goto W
	}
	y = p
	z = 0
	A = d
	B = 1217
	goto f
U:
	bq = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	x = bq
	goto V
W:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto S
	}
	az = p
	aA = x
	goto R
T:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	if q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	if q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = c
	n = k
	goto h
}
func Fn10994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, R, aZ, S, D, E, T, F, a0, a1, g, s, U, t, V int32
	var a2, W, a3, G, X, H, Y, I, Z, j, a4, aa, a5, h, a6, ab int32
	var ac, a7, a8, a9, ad, ae, u, af, ag, ah, v, ai, w, x, aj, ba int32
	var J, bb, k, ak, al, am, bc, bd, be, K, bf, L, i, an, y, bg int32
	var N, bh, bi, ao, bj, bk, l, O, ap, aq, ar, as, bl, P, bm, n int32
	var at, au, bn, bo, bp, av, d, bq, br, z, e, aw, ax, ay, az, bs int32
	var aA, Q, bt, aB, o, p, f, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, A, aO, aP, aQ, aR, aS, c, aT, q, B, aU, aV, C int32
	var aW, aX, r int32
	var bu int64
	_ = a9
	aY = m.G0
	b = aY - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	R = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D <= -1 {
		goto b
	}
	if D == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 27388
	a6 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	if -1 < l2 {
		goto z
	}
	ab = h + 6849
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if -1 < l2 {
		goto B
	}
	ac = h + 27185
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, h+122245, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	ah = m.G1
	Fn10771(m, ah+27369, 1221, ah+2309)
	a = m.M
	r = 0
c:
	m.G0 = b + 48
	return r
l:
	aj = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[158])))
	J = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[159])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if k == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		y = k
		goto f
	}
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	L = al
	i = k
E:
	if 1073741823 < L {
		y = i
		goto f
	}
	an = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = i
f:
	bg = m.G5
	if x == bg {
		goto m
	}
	if w == y {
		goto m
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	ao = 1238
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	l = Fn10758(m, bk, b+36, -2147483647, N)
	a = m.M
	if l == N {
		c = ao
		goto a
	}
	O = 0
	Fn10806(m, l, O, O, O)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		c = ao
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	ar = 1238
	if aq == 0 {
		aR = ar
		aS = l
		goto n
	}
	c = ar
a:
	aT = m.G1
	Fn10771(m, aT+27369, c, aT+2309)
	a = m.M
	q = 0
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		r = q
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		r = q
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = q
	goto c
d:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	w = v
	x = ai
	goto l
G:
	if g == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		goto y
	}
k:
	F = 0
	a0 = m.G1
	a1 = Fn10889(m, l3, l1+l2<<2, b+32, F, b+24, l2, D, a0+27388, F)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 < F {
		goto G
	}
	if g != 0 {
		t = g
		goto J
	}
	s = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	t = s
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if V != 0 {
		w = t
		x = V
		goto l
	}
	a2 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < W {
		v = t
		goto d
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = W + 1
	v = t
	goto d
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		v = j
		goto d
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
	v = j
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
	j = I
	goto h
H:
	H = *(*int32)(unsafe.Add(a, uint32(S)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		j = H
		goto h
	}
	I = H
	Z = Y
	goto o
I:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if X < 1073741824 {
		I = G
		Z = X
		goto o
	}
	j = G
	goto h
z:
	ab = h + 6388
	goto A
B:
	ac = h + 122704
	goto C
D:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto p
	}
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, am, bd)
	a = m.M
	if be != 0 {
		goto M
	}
	c = 1237
	goto a
p:
	K = Fn10774(m, J)
	a = m.M
	if K != 0 {
		goto N
	}
	c = 1237
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
N:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bf
	i = K
	goto E
n:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = aR
	goto a
m:
	as = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[158])))
	P = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[160])))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bl, P, bm)
	a = m.M
	if n == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		d = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	d = n
q:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G27
	if bq != br {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
R:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	bs = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[161])))
	if aA == 0 {
		goto S
	}
	o = z
	p = e
	f = aA
	aC = b + 32
	aD = 2
T:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
U:
	aF = m.Env.PyObject_Vectorcall(m, o, aC, aD, f)
	a = m.M
	if p == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if aF != 0 {
		q = aF
		goto F
	}
	c = 1240
	goto a
O:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, au, bo)
	a = m.M
	if bp != 0 {
		goto V
	}
	c = 1240
	goto a
u:
	av = Fn10774(m, P)
	a = m.M
	if av != 0 {
		d = av
		goto q
	}
	c = 1240
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if aO <= 1073741823 {
		goto W
	}
	c = 1240
	goto a
S:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	A = z
	goto v
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	bt = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[161])))
	if aB == Q {
		A = d
		goto v
	}
	o = d
	p = Q
	f = aB
	aC = b + 36
	aD = -2147483647
	goto T
W:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	aQ = 1240
	if aP != 0 {
		c = aQ
		goto a
	}
	aR = aQ
	aS = A
	goto n
}
func Fn11117(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, c, r, d, s, t, e int32
	var f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	j = m.G22
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = m.Env.PyDict_SetItem(m, b, n, p)
	a = m.M
	if q < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	r = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d {
		goto c
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	return c
a:
	g = m.G1
	Fn11121(m, g+93320, 691, g+2982)
	a = m.M
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
