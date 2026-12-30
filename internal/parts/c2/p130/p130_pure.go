//go:build !arm64 && !amd64

package p130

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p129"
	"unsafe"
)

func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G9
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+54900)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G28
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn482(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn459(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G29
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+63015)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[0])))
	if a2 != a3 {
		goto E
	}
	ag = Fn479(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G24
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G24
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn472(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[1])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn445(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn467(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn468(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+59423)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+47778)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+109930, b)
	a = m.M
	v = l
	goto ab
D:
	Fn468(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ak, b, al, u, v, D, am, an, i, p, ao, ap, aq, q, E int32
	var g, ar, as, at, au, r, av, aw, ax, F, G, H, w, ay, az, x int32
	var y, I, h, aA, J, aB, K, aC, z, aD, k, L, N, aE, aF, aG int32
	var O, aH, P, Q, R, d, aI, S, aJ, T, aK, aL, e, s, U, aM int32
	var aN, A, B, V, W, X, Y, l, j, Z, aa, f, ab, ac, ad, ae int32
	var n, af, ag, c, t, ah, ai, aj, o int32
	var aO int64
	_, _ = aq, ax
	C = 0
	ak = m.G0
	b = ak - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	al = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == C {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 4920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, r+124861, b)
	a = m.M
c:
	aj = m.G1
	Fn911(m, aj+4898, 101, aj+4364)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = c
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		o = c
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		o = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = c
	goto d
b:
	ag = m.G1
	Fn911(m, ag+4898, 102, ag+4364)
	a = m.M
	c = 0
	goto a
i:
	ay = m.G17
	az = m.G18
	if w != 0 {
		goto r
	}
	x = ay
s:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		h = y
		goto t
	}
	I = y + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	h = I
t:
	if w == 0 {
		goto u
	}
	if 1073741823 < h {
		goto j
	}
	aA = m.G18
	J = h + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = J
	if J != 0 {
		goto j
	}
	aB = m.G18
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
j:
	K = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3])))
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aC, z, aD)
	a = m.M
	if k == 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		d = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	d = k
k:
	aI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[5])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if T == 0 {
		goto w
	}
	aK = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	e = aK
x:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto y
	}
	if 1073741823 < s {
		goto l
	}
	U = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = m.G12
	if aM == aN {
		goto z
	}
	l = e
	j = 0
	Z = b + 60
	aa = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	f = Fn906(m, l, Z, aa)
	a = m.M
	if j == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	if n == 1073741823 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = f
	goto a
B:
	H = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if H < 0 {
		goto b
	}
	w = H
	goto i
C:
	if i == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
f:
	ar = m.G18
	if g == ar {
		goto n
	}
	as = m.G17
	if g == as {
		goto n
	}
	at = m.G5
	if g != at {
		goto B
	}
n:
	au = m.G18
	w = base.B2i32(g == au)
	goto i
g:
	if l2 != 1 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	g = q
	goto f
h:
	am = m.G1
	an = Fn950(m, l3, l1+l2<<2, b+56, b+52, l2, u, am+4920)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an < 0 {
		goto C
	}
	if l2 != 0 {
		g = i
		goto f
	}
	if i != 0 {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 4920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+124861, b+32)
	a = m.M
	goto c
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto h
r:
	x = az
	goto s
u:
	aH = m.G17
	if 1073741823 < h {
		c = aH
		goto a
	}
	P = m.G17
	*(*int32)(unsafe.Add(a, uint32(P))) = h + 1
	if h == 1073741823 {
		c = P
		goto a
	}
	Q = m.G17
	*(*int32)(unsafe.Add(a, uint32(Q))) = h
	if h != 0 {
		c = Q
		goto a
	}
	R = m.G17
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = R
	goto a
v:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto F
	}
	aE = m.G22
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, N, aF)
	a = m.M
	if aG == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	O = Fn908(m, z)
	a = m.M
	if O != 0 {
		d = O
		goto k
	}
	goto b
w:
	aL = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	e = aL
	goto x
y:
	if 1073741823 < s {
		goto b
	}
	af = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
z:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
G:
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
H:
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
	l = A
	j = B
	Z = b + 56
	aa = 2
	goto A
}
func Fn1025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G9
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+54900)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G28
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn1028(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn1012(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G29
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+63015)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[6])))
	if a2 != a3 {
		goto E
	}
	ag = Fn1025(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G24
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G24
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn1017(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn986(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn1011(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn1013(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+59423)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+47778)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+109930, b)
	a = m.M
	v = l
	goto ab
D:
	Fn1013(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, x, az, K, y, z, L, A, N, B, O, C, P, aA, aB int32
	var Q, aC, R, aD, S, g, T, h, U, i, aE, D, aF, E, j, V int32
	var W, k, X, F, G, H, Y, I, Z, aG, aa, aH, ab, J, l, ac int32
	var c, aI, ad, ae, aJ, aK, aL, d, e, aM, aN, n, o, af, ag, p int32
	var ah, ai, q, aj, ak, r, al, am, an, s, aO, aP, aQ, t, ao, ap int32
	var u, aq, ar, v, as, at, w, au, av, aw, f int32
	var ax, aR, aS int64
	_, _, _ = aI, aL, aQ
	ay = m.G0
	b = ay - 112
	m.G0 = b
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	x = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aR = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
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
		goto o
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 13311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 27635
	aI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	ad = c + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 2 {
		goto w
	}
	ae = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, c+124861, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aw = m.G1
	Fn996(m, aw+13224, 116, aw+4083)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 13311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+124861, b+32)
	a = m.M
	goto d
a:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = Fn1120(m, aM, aN, e, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		f = n
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		f = n
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = n
	goto c
k:
	E = 0
	switch l2 + -2 {
	case 0:
		F = E
		G = E
		goto q
	case 1:
		W = E
		goto r
	case 2:
		goto y
	default:
		goto t
	}
l:
	aA = m.G1
	aB = Fn1095(m, l3, l1+l2<<2, b+64, b+96, l2, y, aA+13311)
	a = m.M
	if aB < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q != 0 {
		g = Q
		goto z
	}
	aC = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < R {
		goto A
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = R + 1
A:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	g = S
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T != 0 {
		i = T
		goto B
	}
	h = *(*int32)(unsafe.Add(a, uint32(K)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	i = h
B:
	if 1 < uint32(l2) {
		d = i
		e = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aE == 0 {
		an = l2
		goto p
	}
	D = l2 + 1
	if D == 2 {
		d = i
		e = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aF == 0 {
		an = D
		goto p
	}
	d = i
	e = g
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto m
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto n
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if G != 0 {
		J = G
		goto J
	}
	aG = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aa {
		goto K
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aa + 1
K:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	J = ab
J:
	if F != 0 {
		d = F
		e = J
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	d = l
	e = J
	goto a
r:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	F = W
	G = k
	goto q
y:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	W = j
	goto r
u:
	ad = c + 7219
	goto v
w:
	ae = 2
	goto x
}
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ar, b, as, u, v, B, at, C, au, f, o, av, aw, ax, p int32
	var D, c, E, ay, w, az, k, F, q, aA, aB, aC, G, H, I, aD int32
	var aE, aF, J, K, d, aG, aH, x, y, L, N, O, P, Q, l, i int32
	var R, z, g, S, T, U, V, aI, W, aJ, X, aK, aL, Y, Z, aa int32
	var h, aM, ab, aN, ac, aO, aP, ad, ae, af, aQ, ag, aR, ah, aS, aT int32
	var aU, aV, ai, aj, ak, al, r, s, am, an, e, ao, j, t, ap, aq int32
	var n int32
	var aW int64
	_, _ = ax, aC
	A = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	as = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == A {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125320
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+124861, b)
	a = m.M
b:
	K = m.G1
	Fn1491(m, K+91624, 155, K+4270)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		n = j
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		n = j
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		n = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = j
	goto c
a:
	ao = m.G1
	Fn1491(m, ao+91624, e, ao+4270)
	a = m.M
	j = 0
	goto d
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = m.G12
	if aG == aH {
		goto q
	}
	Q = b + 60
	l = d
	i = 0
	R = -2147483648
r:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	g = Fn1483(m, l, Q, R, z)
	a = m.M
	if i == z {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if g != 0 {
		goto s
	}
	e = 156
	goto a
t:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto k
	}
	aD = m.G22
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, I, aE)
	a = m.M
	if aF != 0 {
		goto u
	}
	e = 156
	goto a
v:
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	E = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ay, w, az)
	a = m.M
	if k == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	d = k
	goto e
h:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto g
i:
	at = m.G1
	C = 0
	au = Fn1540(m, l3, l1+l2<<2, b+56, b+52, l2, u, at+94045, C)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < C {
		goto v
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
k:
	J = Fn1493(m, w)
	a = m.M
	if J != 0 {
		d = J
		goto e
	}
	e = 156
	goto a
u:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
y:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
z:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	Q = b + 56
	l = x
	i = y
	R = 1
	goto r
s:
	aI = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[14])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	if X == 0 {
		goto A
	}
	aK = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, g)
	a = m.M
	Y = aK
B:
	if 0 <= Y {
		goto C
	}
	r = g
	s = 156
D:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		e = s
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = s
	goto a
A:
	aL = m.Env.PyObject_SetAttr(m, c, W, g)
	a = m.M
	Y = aL
	goto B
C:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h == 0 {
		e = 157
		goto a
	}
	aM = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[15])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+76))
	if ac == 0 {
		goto E
	}
	aO = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, h)
	a = m.M
	ad = aO
F:
	if 0 <= ad {
		goto G
	}
	r = h
	s = 157
	goto D
E:
	aP = m.Env.PyObject_SetAttr(m, c, ab, h)
	a = m.M
	ad = aP
	goto F
G:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aQ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[16])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if ah == 0 {
		goto H
	}
	aS = m.G5
	aT = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, aS)
	a = m.M
	ai = aT
I:
	if 0 <= ai {
		goto J
	}
	e = 158
	goto a
H:
	aU = m.G5
	aV = m.Env.PyObject_SetAttr(m, c, ag, aU)
	a = m.M
	ai = aV
	goto I
J:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		j = aj
		goto d
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	j = al
	goto d
}
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, aI, aJ, aK, aL, aM, c, L, aN, d, aO, aP, aQ, aR, N int32
	var aS, O, x, P, y, z, Q, R, A, S, aT, h, T, B, C, U int32
	var aU, V, D, f, aV, aW, aX, p, E, W, F, X, aY, Y, G, Z int32
	var aZ, aa, i, H, a0, I, a1, ab, ac, ad, q, ae, af, a2, a3, a4 int32
	var ag, a5, a6, a7, j, ah, ai, a8, aj, ak, al, r, am, an, k, ao int32
	var ap, a9, aq, ar, as, ba, at, bb, bc, bd, be, bf, s, bg, J, au int32
	var av, bh, bi, bj, bk, t, aw, ax, bl, bm, bn, bo, ay, az, bp, K int32
	var g, l, aA, aB, aC, bq, br, bs, bt, bu, bv, bw, bx, n, o, u int32
	var by, v, aD, aE, w, aF, aG, e int32
	_, _, _ = a7, bu, by
	aH = m.G0
	b = aH - 64
	m.G0 = b
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aJ)
	if aI == 0 {
		goto w
	}
	aK = m.G1
	aL = m.G9
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+54900)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aN = m.G28
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	if l1 == d {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if -1 < aP {
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aQ&64 == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	if -1 < N {
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aS&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a1 = Fn1649(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a1 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aF = Fn1633(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF != 1 {
		goto D
	}
	e = aG
	goto b
f:
	ba = m.G5
	if l3 == ba {
		s = 0
		goto i
	}
	at = 0
	if l3 == at {
		s = at
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = m.G29
	if bb == bc {
		s = l3
		goto i
	}
	bd = m.G1
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+63015)
	a = m.M
	goto a
C:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[17])))
	if a3 != a4 {
		goto E
	}
	ag = Fn1646(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a9)
	e = k
	goto b
g:
	a0 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = a0
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aT = m.G24
	h = base.B2i32(d == aT)
	goto c
G:
	C = d + 16
	U = B
K:
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aU {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if -1 < aW {
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aX&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aZ = m.G24
	if f == aZ {
		i = p
		goto e
	}
	goto d
S:
	Fn1638(m, l0)
	a = m.M
	goto f
E:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[18])))
	a7 = m.Env.PyObject_GetOptionalAttr(m, c, a6, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	al = 0
	r = Fn1605(m, j, b+32|4, ak+base.B2i32(l3 != al)|-2147483648, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		k = r
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	aq = 0
	ar = Fn1632(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 1 {
		e = as
		goto b
	}
	Fn1634(m, ar, as, 0)
	a = m.M
	e = aq
	goto b
i:
	bg = m.G5
	if l2 == bg {
		goto W
	}
	J = l2
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if av&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = au
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	by = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < av {
		goto s
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bk&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if aw&1073741824 == 0 {
		ay = aw
		goto t
	}
	ax = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = ax
	u = l1
	goto k
Z:
	bh = m.G1
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+59423)
	a = m.M
	goto a
s:
	bv = m.G1
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.Env.PyErr_SetString(m, bx, bv+47778)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if bq&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ay&67108864 == 0 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < az {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = az + 1
	g = l2
	goto l
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	ay = bo
	goto t
ac:
	bm = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bm
	goto v
ad:
	bl = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bl + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = ax
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bp = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bp
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	br = m.G1
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+109930, b)
	a = m.M
	v = l
	goto ab
D:
	Fn1634(m, aF, aG, 0)
	a = m.M
	e = w
	goto b
}
func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, s, ap, g, E, t, F, u, G, v, H, w, I, aq, ar int32
	var x, J, y, K, z, L, A, N, h, as, at, au, av, aw, O, P int32
	var B, Q, C, ax, R, S, D, c, d, ay, az, aA, aB, T, U, aC int32
	var V, aD, i, W, X, j, Y, Z, k, aa, ab, aE, l, ac, aF, ad int32
	var aG, aH, e, n, aI, aJ, aK, o, ae, af, p, ag, ah, q, ai, aj int32
	var r, ak, al, am, f int32
	var an, aL, aM int64
	_, _ = au, aK
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	s = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aL = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto l
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, h+124861, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	am = m.G1
	Fn1998(m, am+11246, 51, am+2914)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+124861, b+32)
	a = m.M
	goto c
t:
	e = d + 2
	goto a
u:
	e = d + 3
	goto a
b:
	aC = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < V {
		goto v
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = V + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aE = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		f = aE
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = m.G5
	if 1073741823 < ac {
		f = aF
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	aG = m.G5
	if ad != 0 {
		f = aG
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aH = m.G5
	f = aH
	goto e
p:
	O = 0
	P = (O - l2) & 3
	if P == O {
		D = l2
		goto w
	}
	B = b + 96 + l2<<2
	Q = P
	C = l2
x:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if ax == 0 {
		e = C
		goto a
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		B = B + 4
		Q = S
		C = R
		goto x
	}
	D = R
w:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + D<<2
	d = D
y:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		e = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto z
	}
	e = d + 1
	goto a
q:
	av = m.G1
	aw = Fn2049(m, l3, E, b+64, b+96, l2, g, av+11456)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	aq = m.G1
	ar = Fn2049(m, l3, E, b+64, b+96, l2, g, aq+11456)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
z:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	T = 4
	U = d + T
	if U != T {
		c = c + 16
		d = U
		goto y
	}
	goto b
	goto b
}
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, t, at, k, F, u, G, v, H, w, I, x, J, au, av int32
	var y, K, z, L, A, N, B, O, l, aw, ax, ay, az, aA, P, Q int32
	var C, R, D, aB, S, T, E, c, d, aC, aD, aE, aF, U, V, f int32
	var g, h, aG, W, X, Y, Z, e, n, aa, ab, ac, ad, ae, af, ag int32
	var ah, i, o, aH, aI, aJ, p, ai, aj, q, ak, al, r, am, an, s int32
	var ao, ap, aq, j int32
	var ar, aK, aL int64
	_, _ = ay, aJ
	as = m.G0
	b = as - 112
	m.G0 = b
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	t = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	aK = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aq = m.G1
	Fn1998(m, aq+11194, 89, aq+2914)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+124861, b+32)
	a = m.M
	goto b
u:
	i = d + 2
	goto a
v:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aG = m.Env.PyObject_SetItem(m, f, g, h)
	a = m.M
	if -1 < aG {
		goto w
	}
	W = m.G1
	Fn1998(m, W+11194, 102, W+2914)
	a = m.M
	e = 0
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = e
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		j = e
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
q:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto x
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
y:
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if aB == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto y
	}
	E = S
x:
	if uint32(l2+-1) < 3 {
		goto e
	}
	c = b + 96 + E<<2
	d = E
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC == 0 {
		i = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aD != 0 {
		goto A
	}
	i = d + 1
	goto a
r:
	az = m.G1
	aA = Fn2049(m, l3, F, b+64, b+96, l2, k, az+11456)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto q
l:
	if l2 != 4 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	au = m.G1
	av = Fn2049(m, l3, F, b+64, b+96, l2, k, au+11456)
	a = m.M
	if av < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto q
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aE == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aF == 0 {
		goto v
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto z
	}
	goto e
w:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		e = X
		goto p
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	e = Z
	goto p
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G9
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+54900)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G28
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn2127(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn2111(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G29
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+63015)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[22])))
	if a2 != a3 {
		goto E
	}
	ag = Fn2124(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G24
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G24
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn2116(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[23])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn2079(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn2110(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn2112(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+59423)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+47778)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+109930, b)
	a = m.M
	v = l
	goto ab
D:
	Fn2112(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn3414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, av, b, d, x, y, e, z, A, B, t, u, C, v, D, E int32
	var aw, ax, ay, az, n, F, o, G, f, c, aA, H, aB, I, aC, p int32
	var aD, aE, aF, q, J, K, r, L, N, O, aG, P, Q, aH, R, aI int32
	var S, aJ, aK, i, aL, aM, T, U, w, aN, aO, s, aP, aQ, k, V int32
	var W, X, aR, Y, aS, Z, aT, aU, aa, aV, ab, aW, ac, aX, aY, ad int32
	var ae, af, ag, g, ah, l, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, h int32
	_ = aF
	j = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == j {
		h = j
		goto b
	}
	x = 2
	if x < l2 {
		goto p
	}
	y = x
q:
	e = m.Env.PyTuple_FromArray(m, l1+8, y+-2)
	a = m.M
	if e != 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		h = j
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		aq = j
		goto g
	}
	h = j
b:
	m.G0 = b + 48
	return h
d:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	au = m.G1
	Fn3199(m, au+91166, 319, au+2677)
	a = m.M
	h = 0
	goto b
s:
	ar = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = aq
	goto b
r:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	if l3 == B {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t <= -1 {
		goto c
	}
	if t == 0 {
		goto i
	}
	if uint32(l2) < 2 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	E = 0
	aw = m.G1
	ax = Fn3314(m, l3, l1+l2<<2, b+40, d, b+32, E, t, aw+94045, 1)
	a = m.M
	if ax < E {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = ay
	c = az
k:
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[24])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if I == 0 {
		goto w
	}
	aC = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, f)
	a = m.M
	P = aC
x:
	Q = 0
	if Q <= P {
		goto y
	}
	g = 320
a:
	ah = m.G1
	Fn3199(m, ah+91166, g, ah+2677)
	a = m.M
	l = Q
l:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		h = l
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		h = l
		goto b
	}
	aq = l
	goto g
p:
	y = l2
	goto q
w:
	aG = m.Env.PyObject_SetAttr(m, c, H, f)
	a = m.M
	P = aG
	goto x
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O < 1073741824 {
		goto s
	}
	goto d
v:
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if q == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, p+124861, b)
	a = m.M
	goto c
i:
	if l2 < 2 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		f = o
		c = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
	f = o
	c = n
	goto k
y:
	aH = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[24])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if S == 0 {
		goto A
	}
	aJ = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	i = aJ
B:
	if i != 0 {
		goto C
	}
	g = 321
	goto a
A:
	aK = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	i = aK
	goto B
C:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if aM&268435456 != 0 {
		goto D
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	s = 322
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	k = Fn3226(m, aQ, b+44, -2147483647, w)
	a = m.M
	if k == w {
		g = s
		goto a
	}
	V = 0
	Fn3234(m, k, V, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		g = s
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		g = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = s
	goto a
D:
	aR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[25])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if Z == 0 {
		goto E
	}
	aT = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y, e)
	a = m.M
	aa = aT
F:
	if 0 <= aa {
		goto G
	}
	g = 323
	goto a
E:
	aU = m.Env.PyObject_SetAttr(m, c, Y, e)
	a = m.M
	aa = aU
	goto F
G:
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[26])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ac == 0 {
		goto H
	}
	aX = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, d)
	a = m.M
	ad = aX
I:
	if 0 <= ad {
		goto J
	}
	g = 324
	goto a
H:
	aY = m.Env.PyObject_SetAttr(m, c, ab, d)
	a = m.M
	ad = aY
	goto I
J:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		l = ae
		goto l
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	l = ag
	goto l
}
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, S, b, p, q, c, T, l, n, r, s, t, U, u, V, d int32
	var v, w, x, y, z, A, B, C, D, E, h, F, i, W, X, Y int32
	var e, o, Z, G, aa, ab, H, ac, ad, ae, af, I, J, f, K, L int32
	var N, O, j, ag, ah, ai, P, Q, R, g int32
	var aj int64
	_, _ = Y, ai
	k = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	p = 1
	if p < l2 {
		goto j
	}
	q = p
k:
	c = m.Env.PyTuple_FromArray(m, l1+4, q+-1)
	a = m.M
	if c == 0 {
		g = k
		goto b
	}
	T = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	if l2 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
l:
	s = 1
	if l2 < s {
		goto n
	}
	t = s
o:
	U = m.G1
	u = 0
	V = Fn3584(m, l3, l1+l2<<2, b+64, 0, b+76, t, l, U+15020, u)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < u {
		goto p
	}
	if 0 < l2 {
		e = d
		goto c
	}
	v = (1 - l2) & 7
	if v == 0 {
		A = l2
		goto q
	}
	w = l2
	x = v
r:
	if d == 0 {
		goto f
	}
	y = w + 1
	z = x + -1
	if z != 0 {
		w = y
		x = z
		goto r
	}
	A = y
q:
	if uint32(l2+6) < 7 {
		e = d
		goto c
	}
	B = A + -1
s:
	if d == 0 {
		goto f
	}
	C = B + 8
	if C != 0 {
		B = C
		goto s
	}
	e = d
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	if G == 0 {
		goto t
	}
	aa = m.G1
	ab = m.Env.Py_EnterRecursiveCall(m, aa+12782)
	a = m.M
	if ab != 0 {
		goto d
	}
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, o, c, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if H != 0 {
		f = H
		goto g
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto d
	}
	ad = m.G1
	ae = m.G20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.Env.PyErr_SetString(m, af, ad+51519)
	a = m.M
d:
	J = m.G1
	Fn3457(m, J+14961, 165, J+4472)
	a = m.M
	f = 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		g = f
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
b:
	m.G0 = b + 80
	return g
j:
	q = l2
	goto k
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	R = m.G1
	Fn3457(m, R+14961, 160, R+4472)
	a = m.M
	g = k
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 15020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125320
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+124861, b+32)
	a = m.M
	goto a
e:
	if l2 < 1 {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	e = h
	goto c
n:
	t = l2
	goto o
p:
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 15020
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+124861, b)
	a = m.M
	goto a
t:
	I = m.Env.PyObject_Call(m, o, c, int32(0))
	a = m.M
	if I != 0 {
		f = I
		goto g
	}
	goto d
	goto d
}
func Fn3615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, al, b, am, s, t, y, u, an, ao, f, p, ap, aq, ar, q int32
	var z, c, as, d, A, at, B, au, C, av, r, aw, ax, ay, D, E int32
	var az, e, F, aA, G, aB, H, aC, aD, g, I, J, K, v, aE, aF int32
	var k, L, N, aG, aH, h, O, P, Q, R, S, T, U, aI, V, W int32
	var aJ, aK, aL, aM, X, Y, i, j, Z, aa, ab, ac, ad, ae, af, ag int32
	var w, ah, l, n, ai, aj, ak, o int32
	var aN int64
	_, _, _ = ar, ay, aM
	x = 0
	al = m.G0
	b = al - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	am = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	if l3 == x {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 125320
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, r+124861, b+16)
	a = m.M
a:
	ak = m.G1
	Fn3457(m, ak+98821, 190, ak+4472)
	a = m.M
	o = 0
c:
	m.G0 = b + 96
	return o
h:
	F = 0
	if e != 0 {
		goto s
	}
	i = F
	j = 0
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if j == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if i == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto b
	}
	af = i
t:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b:
	ag = m.G1
	Fn3457(m, ag+98821, 191, ag+4472)
	a = m.M
	w = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == w {
		o = w
		goto c
	}
	l = w
	n = ah
k:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		o = l
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		o = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto c
u:
	az = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	e = az
	goto h
v:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	as = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[29])))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
w:
	at = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[30])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if C == 0 {
		goto u
	}
	av = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	e = av
	goto h
f:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto e
g:
	u = 0
	an = m.G1
	ao = Fn3584(m, l3, l1+l2<<2, b+80, u, b+76, l2, s, an+99445, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao < u {
		goto v
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 125320
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+124861, b+48)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
s:
	aA = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[31])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if H == 0 {
		goto z
	}
	aC = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	g = aC
A:
	if g == 0 {
		i = F
		j = e
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
B:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aF, b+80, int32(-2147483647), v)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k != 0 {
		goto C
	}
	i = g
	j = v
	goto i
z:
	aD = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	g = aD
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aH, b+80, int32(-2147483645), int32(0))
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
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto o
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = m.G27
	if U == aI {
		l = h
		n = c
		goto k
	}
	V = m.G5
	if h == V {
		l = V
		n = c
		goto k
	}
	W = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 28075
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, W+27530, b)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto b
	}
	af = h
	goto t
}
func Fn3657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, an, b, ao, w, x, C, y, ap, aq, i, p, ar, as, at, q int32
	var D, g, au, E, av, F, aw, r, ax, ay, az, G, H, aA, c, s int32
	var aB, z, I, aC, aD, aE, aF, J, K, L, N, aG, O, aH, P, aI int32
	var aJ, e, t, aK, Q, aL, R, aM, aN, d, S, T, aO, aP, U, V int32
	var h, aQ, W, aR, aS, X, aT, aU, aV, aW, Y, Z, u, aa, ab, ac int32
	var ad, aX, A, ae, aY, aZ, af, ag, k, l, n, ah, f, ai, aj, j int32
	var v, ak, al, am, o int32
	var a0 int64
	_, _ = at, az
	B = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ao = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == B {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 53369
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, r+124861, b)
	a = m.M
a:
	am = m.G1
	Fn3457(m, am+53352, 333, am+4472)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
j:
	if c == 0 {
		goto s
	}
	s = 0
	aB = m.Env.PyObject_Size(m, c)
	a = m.M
	switch aB + 1 {
	case 0:
		k = s
		l = 336
		n = s
		goto c
	default:
	case 2:
		goto t
	}
	aC = m.G18
	if c == aC {
		goto k
	}
	aD = m.G17
	if c == aD {
		goto k
	}
	aE = m.G5
	if c != aE {
		goto u
	}
k:
	aF = m.G18
	N = base.B2i32(c == aF)
v:
	if N == 0 {
		goto w
	}
	aG = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[36])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if P == 0 {
		goto x
	}
	aI = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	e = aI
y:
	t = 340
	if e != 0 {
		goto z
	}
	k = 0
	l = t
	n = s
c:
	Fn3438(m, n)
	a = m.M
	Fn3438(m, k)
	a = m.M
	ah = m.G1
	Fn3457(m, ah+53352, l, ah+4472)
	a = m.M
	f = 0
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		j = f
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		j = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		o = j
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		o = j
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		o = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = j
	goto d
A:
	aA = m.Env.PyObject_GetAttr(m, g, E)
	a = m.M
	c = aA
	goto j
B:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	au = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[34])))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if F == 0 {
		goto A
	}
	aw = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, E)
	a = m.M
	c = aw
	goto j
h:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	g = q
	goto g
i:
	y = 0
	ap = m.G1
	aq = Fn3584(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ap+53369, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq < y {
		goto B
	}
	if l2 != 0 {
		g = i
		goto g
	}
	if i != 0 {
		g = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 53369
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+124861, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
l:
	k = af
	l = ag
	n = 0
	goto c
s:
	L = m.G1
	Fn3457(m, L+53352, 335, L+4472)
	a = m.M
	j = 0
	goto f
t:
	z = 0
	I = Fn3601(m, c, z, z)
	a = m.M
	if I != 0 {
		f = I
		goto b
	}
	af = z
	ag = 337
	goto l
u:
	J = 0
	K = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if J <= K {
		N = K
		goto v
	}
	af = J
	ag = 338
	goto l
e:
	k = d
	l = t
	n = h
	goto c
w:
	aX = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		f = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[35])))
	f = aZ
	goto b
x:
	aJ = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	e = aJ
	goto y
z:
	aK = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[37])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if R == 0 {
		goto E
	}
	aM = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	d = aM
F:
	if d != 0 {
		goto G
	}
	k = 0
	l = t
	n = e
	goto c
E:
	aN = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	d = aN
	goto F
G:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G13
	if aO != aP {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		h = c
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	h = c
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+64))
	if W == 0 {
		goto I
	}
	aR = m.G1
	aS = m.Env.Py_EnterRecursiveCall(m, aR+12782)
	a = m.M
	if aS != 0 {
		goto e
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, d, h, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		u = X
		goto o
	}
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT != 0 {
		goto e
	}
	aU = m.G1
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+51519)
	a = m.M
	goto e
H:
	V = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if V == 0 {
		k = d
		l = t
		n = s
		goto c
	}
	h = V
	goto n
o:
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
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		f = u
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		f = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = u
	goto b
I:
	Y = 0
	Z = m.Env.PyObject_Call(m, d, h, Y)
	a = m.M
	if Z == Y {
		goto e
	}
	u = Z
	goto o
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ai, b, aj, q, r, y, s, ak, al, g, l, am, an, ao, n int32
	var z, f, ap, A, aq, B, ar, o, as, at, au, C, D, av, e, E int32
	var F, aw, ax, c, G, t, H, I, J, K, L, ay, az, d, N, O int32
	var aA, P, Q, aB, aC, aD, aE, aF, R, S, u, T, v, aG, U, V int32
	var j, aH, W, X, Y, aI, w, Z, aJ, aK, aL, aM, aN, aO, aP, k int32
	var aa, h, ab, ac, ad, ae, i, af, ag, ah, p int32
	var aQ int64
	var aR float64
	_, _, _ = ao, au, aP
	x = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	aj = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	if l3 == x {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 5487
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 125320
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+124861, b+16)
	a = m.M
a:
	ah = m.G1
	Fn3457(m, ah+5435, 457, ah+4472)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
k:
	if e == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
u:
	F = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ax, b+72, int32(-2147483646), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto f
	}
	t = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		I = t
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto f
	}
	I = H
v:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if c == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
w:
	L = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, az, b+72, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d != 0 {
		goto x
	}
	k = 465
b:
	aa = m.G1
	Fn3457(m, aa+5435, k, aa+4472)
	a = m.M
	h = 0
g:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		i = h
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		i = h
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = h
c:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		p = i
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = i
	goto e
y:
	av = m.Env.PyObject_GetAttr(m, f, A)
	a = m.M
	e = av
	goto k
z:
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	ap = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[38])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if B == 0 {
		goto y
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, f, A)
	a = m.M
	e = ar
	goto k
i:
	if l2 != 1 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		f = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
	f = n
	goto d
j:
	s = 0
	ak = m.G1
	al = Fn3584(m, l3, l1+l2<<2, b+72, s, b+68, l2, q, ak+5487, s)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al < s {
		goto z
	}
	if l2 != 0 {
		f = g
		goto d
	}
	if g != 0 {
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 5487
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 125320
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+124861, b+48)
	a = m.M
	goto a
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	goto j
o:
	aL = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = m.G1
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, aM+65850, b)
	a = m.M
	k = 467
	goto b
p:
	aI = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[35])))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		h = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35])))
	h = aK
	goto g
q:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if v == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aG == 0 {
		goto o
	}
	U = 467
	V = m.G5
	j = m.Env.PySlice_New(m, d, V, V)
	a = m.M
	if j == 0 {
		k = U
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	W = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto r
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if W == 0 {
		k = U
		goto b
	}
	h = W
	goto g
h:
	if u == 0 {
		goto p
	}
	goto q
l:
	S = m.G1
	Fn3457(m, S+5435, 464, S+4472)
	a = m.M
	i = 0
	goto c
x:
	aA = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[42])))
	if d == P {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = m.G26
	if Q != aB {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC&-6 != 10 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = base.B2i32(aD != 1)
	goto h
B:
	aE = m.G10
	if Q == aE {
		aR = *(*float64)(unsafe.Add(a, uint32(d)+8))
		u = base.F64_ne(aR, float64(-1))
		goto h
	}
	aF = m.Env.PyObject_RichCompare(m, d, P, int32(3))
	a = m.M
	R = Fn3592(m, aF)
	a = m.M
	if 0 <= R {
		u = R
		goto h
	}
	k = 466
	goto b
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, y, al, r, s, z, t, am, an, A, ao, B, ap, C, u int32
	var aq, j, ar, as, at, k, D, E, v, F, au, G, av, H, g, c int32
	var w, I, x, aw, e, J, ax, ay, d, K, L, N, O, az, P, aA int32
	var Q, aB, l, aC, aD, aE, n, R, S, T, aF, h, aG, U, aH, V int32
	var aI, aJ, f, o, W, X, Y, Z, aa, ab, ac, ad, p, ae, af, i int32
	var ag, ah, ai, aj, q int32
	var aK int64
	_, _ = at, aE
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aK = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70878
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125320
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, l+124861, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	T = m.G1
	Fn3457(m, T+70864, 729, T+4472)
	a = m.M
	q = 0
f:
	m.G0 = b + 80
	return q
b:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		q = i
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		q = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = i
	goto f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		i = p
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = p
	goto b
m:
	p = 0
	goto l
u:
	ad = m.G1
	Fn3457(m, ad+70864, 732, ad+4472)
	a = m.M
	goto m
c:
	ac = m.G1
	Fn3457(m, ac+70864, 731, ac+4472)
	a = m.M
	i = 0
	goto b
v:
	if 1073741823 < x {
		goto c
	}
	ab = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
n:
	if h == 0 {
		goto u
	}
	aG = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[47])))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if V == 0 {
		goto w
	}
	aI = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	f = aI
x:
	if f == 0 {
		goto o
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h
	p = o
	goto l
y:
	aF = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	h = aF
	goto n
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	I = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	x = I
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aw = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[45])))
	if e == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
A:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
	d = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483647), e)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto p
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto q
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if d == 0 {
		goto c
	}
	az = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[48])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if Q == 0 {
		goto y
	}
	aB = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	h = aB
	goto n
i:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	au = m.G18
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < G {
		goto C
	}
	av = m.G18
	*(*int32)(unsafe.Add(a, uint32(av))) = G + 1
C:
	H = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	g = H
	goto g
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	t = 0
	am = m.G1
	an = Fn3584(m, l3, l1+l2<<2, b+56, t, b+72, l2, r, am+70878, t)
	a = m.M
	if an < t {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A != 0 {
		u = A
		goto D
	}
	ao = m.G18
	B = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < B {
		goto E
	}
	ap = m.G18
	*(*int32)(unsafe.Add(a, uint32(ap))) = B + 1
E:
	C = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	u = C
D:
	if l2 != 0 {
		g = u
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		g = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 70878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125320
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, j+124861, b+32)
	a = m.M
	goto d
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto j
w:
	aJ = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	f = aJ
	goto x
o:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if f == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	aa = m.G1
	Fn3457(m, aa+70864, 732, aa+4472)
	a = m.M
	goto m
}
func Fn3727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, n, I, w, J, x, K, y, aw, ax, z, L, A int32
	var N, o, ay, az, aA, B, aB, aC, O, C, D, P, aD, Q, R, E int32
	var f, g, aE, aF, aG, aH, S, T, p, F, G, U, aI, V, W, c int32
	var aJ, aK, X, Y, Z, aa, d, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var q, ad, ae, i, af, ag, ah, ai, aj, ak, e, r, al, am, s, an int32
	var ao, j, t, aR, aS, aT, u, ap, aq, v, ar, as, at, k int32
	var aU, l int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54231
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124861, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	at = m.G1
	Fn3457(m, at+54218, 1014, at+4472)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 54231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+124861, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[51])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aI != 40 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[52]))) = W
	c = *(*int32)(unsafe.Add(a, uint32(V+977316+W<<2)+3644))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aJ = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	q = Fn3596(m, aM, aL+1816, aN, d, aO, aP, aQ)
	a = m.M
	if q == 0 {
		i = d
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		e = q
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae == 0 {
		aj = q
		ak = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		k = e
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		k = e
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	B = 0
	aB = m.G1
	aC = Fn3584(m, l3, I, b+56, B, b+72, l2, n, aB+54231, B)
	a = m.M
	if aC < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aw = m.G1
	ax = Fn3584(m, l3, I, b+56, y, b+72, l2, n, aw+54231, y)
	a = m.M
	if ax < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	e = aj
	goto f
h:
	af = m.G1
	Fn3457(m, af+54218, 1014, af+4472)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		e = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		e = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if X != 0 {
		d = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn4056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ar, b, as, u, v, C, w, at, au, e, o, av, aw, ax, p int32
	var D, h, ay, E, az, F, aA, q, aB, aC, aD, G, H, aE, c, I int32
	var J, aF, x, aG, j, K, L, aH, aI, aJ, N, d, aK, aL, y, z int32
	var O, P, Q, R, k, i, S, T, U, l, V, W, X, Y, aM, aN int32
	var f, Z, aa, ab, ac, ad, ae, af, r, s, ag, ah, ai, A, aj, ak int32
	var al, am, an, g, t, ao, ap, aq, n int32
	var aO int64
	_, _ = ax, aD
	B = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	as = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == B {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 64819
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125320
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+124861, b)
	a = m.M
b:
	aq = m.G1
	Fn3936(m, aq+64791, 118, aq+2454)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
j:
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
t:
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[60])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[61])))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aF, x, aG)
	a = m.M
	if j == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		d = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	d = j
k:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = m.G12
	if aK == aL {
		goto v
	}
	k = d
	i = 0
	S = b + 60
	T = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	U = 0
	l = Fn3935(m, k, S, T, U)
	a = m.M
	if i == U {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f == 0 {
		goto a
	}
	af = 0
	r = Fn4052(m, f, 1, af)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == af {
		goto x
	}
	if 1073741823 < s {
		g = r
		goto f
	}
	ag = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		g = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = r
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		n = g
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		n = g
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		n = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = g
	goto c
y:
	aE = m.Env.PyObject_GetAttr(m, h, E)
	a = m.M
	c = aE
	goto j
z:
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	ay = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[59])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if F == 0 {
		goto y
	}
	aA = m.T0[F].(func(*base.Module, int32, int32) int32)(m, h, E)
	a = m.M
	c = aA
	goto j
h:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	h = p
	goto g
i:
	w = 0
	at = m.G1
	au = Fn4020(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, at+64819, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < w {
		goto z
	}
	if l2 != 0 {
		h = e
		goto g
	}
	if e != 0 {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 64819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
a:
	an = m.G1
	Fn3936(m, an+64791, 121, an+2454)
	a = m.M
	g = 0
	goto f
p:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto a
e:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto a
	}
	A = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		ak = A
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj
C:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	am = c
	goto p
u:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto D
	}
	aH = m.G22
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, L, aI)
	a = m.M
	if aJ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	N = Fn3943(m, x)
	a = m.M
	if N == 0 {
		goto e
	}
	d = N
	goto k
v:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
F:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto q
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	k = y
	i = z
	S = b + 56
	T = 2
	goto w
x:
	if 1073741823 < s {
		goto a
	}
	ah = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah == 0 {
		am = f
		goto p
	}
	goto a
	goto a
}
func Fn4339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, D, aq, k, E, s, F, t, G, ar, as, u, H, v, I int32
	var l, at, au, av, aw, ax, J, w, x, K, ay, L, N, y, d, e int32
	var az, aA, aB, aC, O, P, aD, z, aE, g, Q, R, aF, aG, aH, S int32
	var c, aI, aJ, A, B, T, U, V, W, f, X, h, Y, aK, aL, i int32
	var Z, aa, ab, ac, C, ad, ae, af, n, ag, ah, o, ai, aj, j, p int32
	var aM, aN, aO, q, ak, al, r, am, an, ao int32
	var aP int64
	_, _ = av, aO
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 72465
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+124861, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ao = m.G1
	Fn4121(m, ao+72447, 1357, ao+3506)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 72465
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27635
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+124861, b+32)
	a = m.M
	goto c
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
f:
	P = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[65])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[66])))
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aD, z, aE)
	a = m.M
	if g == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		c = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	c = g
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G12
	if aI == aJ {
		goto v
	}
	f = 0
	X = -2147483647
	h = c
	Y = b + 60
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	i = Fn4130(m, h, Y, X)
	a = m.M
	if f == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto b
	}
	C = 0
	Fn4169(m, i, C, C, C)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
	af = m.G1
	Fn4121(m, af+72447, 1358, af+3506)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto e
n:
	J = (2 - l2) & 3
	if J == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 72 + l2<<2
	K = J
y:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay == 0 {
		j = w
		goto a
	}
	L = w + 1
	N = K + -1
	if N != 0 {
		w = L
		x = x + 4
		K = N
		goto y
	}
	y = L
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = y
	e = b + 72 + y<<2
z:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if az == 0 {
		j = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aA != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	aw = m.G1
	ax = Fn4214(m, l3, E, b+56, b+72, l2, k, aw+72465)
	a = m.M
	if ax < 0 {
		goto c
	}
	goto n
j:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto f
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ar = m.G1
	as = Fn4214(m, l3, E, b+56, b+72, l2, k, ar+72465)
	a = m.M
	if as < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto k
A:
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aB == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aC == 0 {
		goto t
	}
	O = d + 4
	if O != 2 {
		d = O
		e = e + 16
		goto z
	}
	goto f
u:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto F
	}
	aF = m.G22
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, R, aG)
	a = m.M
	if aH == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	S = Fn4134(m, z)
	a = m.M
	if S == 0 {
		goto b
	}
	c = S
	goto l
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
G:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
H:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	f = B
	X = 2
	h = A
	Y = b + 56
	goto w
}
func Fn4348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ad, b, ae, r, s, u, af, ag, f, j, ah, ai, aj, k, v int32
	var c, ak, w, al, x, am, l, an, ao, ap, y, z, aq, d, A, ar int32
	var as, B, at, C, au, av, aw, ax, g, n, D, E, ay, az, e, F int32
	var G, aA, aB, H, o, I, aC, aD, aE, J, p, K, L, N, O, aF int32
	var P, Q, R, S, T, U, V, W, X, i, Y, Z, h, aa, ab, ac int32
	var q int32
	var aG int64
	_, _ = aj, ap
	t = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	ae = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == t {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70658
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125320
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+124861, b)
	a = m.M
a:
	ac = m.G1
	Fn4121(m, ac+70640, 1385, ac+3506)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
h:
	if d != 0 {
		goto u
	}
	A = m.G1
	Fn4121(m, A+70640, 1386, A+3506)
	a = m.M
	h = 0
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		q = h
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = h
	goto e
v:
	aq = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = aq
	goto h
w:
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
	ak = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[69])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if x == 0 {
		goto v
	}
	am = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = am
	goto h
f:
	if l2 != 1 {
		goto t
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		c = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	c = k
	goto c
g:
	af = m.G1
	ag = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, r, af+70658)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < 0 {
		goto w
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 70658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125320
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+124861, b+32)
	a = m.M
	goto a
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < u {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
u:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = m.G14
	if ar != as {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B <= at>>1 {
		goto z
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au+C<<2)))
	g = av
i:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto A
	}
	if 1073741823 < n {
		goto j
	}
	D = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if e == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G14
	if aA != aB {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H <= o {
		goto l
	}
	if o <= H>>1 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aC+o<<2))) = e
d:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
n:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		h = i
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		h = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = i
	goto b
y:
	ax = Fn4335(m, d)
	a = m.M
	g = ax
	goto i
z:
	aw = Fn4334(m, d)
	a = m.M
	g = aw
	goto i
o:
	i = 0
	goto n
C:
	S = m.G1
	Fn4121(m, S+70640, 1387, S+3506)
	a = m.M
	goto o
p:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto q
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	R = m.G1
	Fn4121(m, R+70640, 1387, R+3506)
	a = m.M
	goto o
l:
	aF = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= aF {
		goto d
	}
	goto p
A:
	if 1073741823 < n {
		goto r
	}
	N = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	O = m.G1
	Fn4121(m, O+70640, 1386, O+3506)
	a = m.M
	h = 0
	goto b
D:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	J = 0
	p = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483646), J)
	a = m.M
	if p == J {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
}
func Fn4393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, at, b, au, A, B, G, av, aw, f, s, ax, ay, az, t, H int32
	var c, I, u, aA, aB, e, J, K, v, aC, aD, aE, L, N, d, C int32
	var D, w, E, g, O, j, aF, P, Q, R, S, T, aG, aH, U, x int32
	var V, aI, aJ, aK, aL, W, y, X, Y, Z, aa, ab, ac, ad, ae, k int32
	var l, n, af, ag, ah, ai, o, aj, ak, h, i, al, p, q, am, an int32
	var ao, ap, z, aq, ar, as, r int32
	var aM int64
	_, _ = az, aE
	F = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	au = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == F {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 12344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 125320
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, v+124861, b)
	a = m.M
b:
	as = m.G1
	Fn4121(m, as+12326, 1611, as+3506)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
l:
	if e == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = p
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aq {
		r = p
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	if ar != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = p
	goto c
a:
	al = m.G1
	Fn4121(m, al+12326, i, al+3506)
	a = m.M
	p = 0
	q = h
	goto l
v:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto w
	}
	h = u
	i = 1613
	goto a
x:
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
y:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), u)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if e != 0 {
		goto v
	}
	h = u
	i = 1612
	goto a
j:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	c = t
	goto g
k:
	av = m.G1
	aw = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, A, av+12344)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto x
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 12344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125320
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, s+124861, b+32)
	a = m.M
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto k
w:
	C = m.Env.PyObject_Size(m, e)
	a = m.M
	if C != -1 {
		goto B
	}
	ad = 1614
	ae = 0
C:
	k = 0
	l = ad
	n = ae
n:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if k == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	o = 0
	if n == o {
		h = o
		i = l
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		h = o
		i = l
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		h = o
		i = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = o
	i = l
	goto a
B:
	if C < 1 {
		goto p
	}
	D = 0
	w = D
D:
	E = 1613
	g = Fn4131(m, e, w, 1)
	a = m.M
	if g == 0 {
		ad = E
		ae = D
		goto C
	}
	O = 1
	j = Fn4131(m, e, w+O, O)
	a = m.M
	if j == 0 {
		k = g
		l = E
		n = D
		goto n
	}
	aF = m.Env.PyDict_SetItem(m, d, g, j)
	a = m.M
	if aF == 0 {
		goto E
	}
	k = g
	l = E
	n = j
	goto n
p:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G14
	if aG != aH {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U <= x {
		goto q
	}
	if x <= U>>1 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x + 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aI+x<<2))) = d
d:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		ac = Z
		goto H
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	ac = ab
H:
	p = ac
	q = d
	goto l
E:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto r
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto s
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	T = w + 2
	if T < C {
		w = T
		goto D
	}
	goto p
i:
	h = d
	i = 1615
	goto a
F:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = 0
	y = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483646), W)
	a = m.M
	if y == W {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
q:
	aJ = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aJ {
		goto d
	}
	goto i
	goto i
}
func Fn4975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, av, b, x, y, z, G, A, H, B, aw, ax, I, ay, J, az int32
	var K, d, L, aA, N, aB, O, e, P, aC, Q, aD, R, f, aE, C int32
	var aF, D, S, E, T, aG, U, aH, aI, aJ, V, aK, aL, aM, W, aN int32
	var X, aO, aP, g, aQ, aR, aS, h, i, j, aT, aU, k, l, Y, Z int32
	var n, aa, ab, o, ac, ad, p, ae, af, q, ag, ah, ai, r, aV, aW int32
	var aX, s, aj, ak, t, al, am, u, an, ao, v, ap, aq, w, ar, as int32
	var at, c int32
	var au, aY, aZ, a0 int64
	_, _ = aS, aX
	F = 0
	av = m.G0
	b = av - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	x = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == F {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 16420
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, g+124861, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	at = m.G1
	Fn4890(m, at+16388, 85, at+2233)
	a = m.M
	c = 0
b:
	m.G0 = b + 128
	return c
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 16420
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+124861, b+32)
	a = m.M
	goto d
c:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = Fn4976(m, aT, aU, i, h, j)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		c = k
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		c = k
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		c = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = k
	goto b
m:
	if l2 != 2 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	aG = m.G18
	U = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < U {
		goto u
	}
	aH = m.G18
	*(*int32)(unsafe.Add(a, uint32(aH))) = U + 1
u:
	aI = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < V {
		goto v
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = V + 1
v:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	aM = m.G17
	W = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < W {
		goto w
	}
	aN = m.G17
	*(*int32)(unsafe.Add(a, uint32(aN))) = W + 1
w:
	X = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	aO = m.G18
	aP = m.G5
	h = aP
	i = aO
	j = X
	goto c
n:
	B = 0
	aw = m.G1
	ax = Fn4968(m, l3, l1+l2<<2, b+64, B, b+96, l2, y, aw+16420, B)
	a = m.M
	if ax < B {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I != 0 {
		d = I
		goto x
	}
	ay = m.G18
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto y
	}
	az = m.G18
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
y:
	K = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	d = K
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L != 0 {
		e = L
		goto z
	}
	aA = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < N {
		goto A
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = N + 1
A:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	e = O
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P != 0 {
		f = P
		goto B
	}
	aC = m.G17
	Q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Q {
		goto C
	}
	aD = m.G17
	*(*int32)(unsafe.Add(a, uint32(aD))) = Q + 1
C:
	R = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	f = R
B:
	if 1 < uint32(l2) {
		h = e
		i = d
		j = f
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aE == 0 {
		ai = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		h = e
		i = d
		j = f
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aF == 0 {
		ai = C
		goto p
	}
	h = e
	i = d
	j = f
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
}
func Fn5641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, p, G, v, H, w, I, av, aw, x, J, y, K int32
	var q, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, f, g int32
	var aD, aE, aF, aG, Q, R, C, h, aH, D, aI, l, S, T, aJ, aK int32
	var aL, U, c, d, V, W, X, Y, Z, aa, aM, aN, aO, aP, i, ab int32
	var ac, ad, ae, af, ag, ah, ai, E, aj, j, k, ak, al, e, r, am int32
	var an, n, s, aQ, aR, aS, t, ao, ap, u, aq, ar, as, o int32
	var aT int64
	_, _ = az, aS
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aT = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 99826
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+124861, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	as = m.G1
	Fn5596(m, as+99773, 19, as+3341)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 99826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+124861, b+32)
	a = m.M
	goto b
v:
	n = f + 2
	goto a
w:
	n = f + 3
	goto a
e:
	R = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[79])))
	aI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aH, D, aI)
	a = m.M
	if l == 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		c = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	c = l
k:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		af = c
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+56))
	if Z == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa == 0 {
		goto m
	}
	aM = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aM
n:
	if i == 0 {
		ag = d
		ah = c
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		j = i
		k = h
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		j = i
		k = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	k = h
g:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		e = j
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		e = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = j
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		o = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		o = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		o = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = e
	goto d
q:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto A
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
B:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		n = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto B
	}
	B = O
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
C:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		n = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto D
	}
	n = f + 1
	goto a
s:
	aA = m.G1
	aB = Fn5636(m, l3, G, b+56, b+72, l2, p, aA+99826)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto q
i:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5636(m, l3, G, b+56, b+72, l2, p, av+99826)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto j
D:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto w
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto C
	}
	goto e
o:
	Fn5583(m, ah)
	a = m.M
	Fn5583(m, ag)
	a = m.M
	ai = m.G1
	Fn5596(m, ai+99773, 20, ai+3341)
	a = m.M
	E = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == E {
		e = E
		goto h
	}
	j = E
	k = aj
	goto g
l:
	ag = 0
	ah = af
	goto o
r:
	af = 0
	goto l
x:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto I
	}
	aJ = m.G22
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, T, aK)
	a = m.M
	if aL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	U = Fn5602(m, D)
	a = m.M
	if U == 0 {
		goto r
	}
	c = U
	goto k
m:
	if Y == 0 {
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aN != 0 {
		aO = Fn5642(m, c, d)
		a = m.M
		i = aO
		goto n
	}
J:
	aP = Fn5643(m, c, d)
	a = m.M
	i = aP
	goto n
}
func Fn5647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, p, G, v, H, w, I, av, aw, x, J, y, K int32
	var q, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, f, g int32
	var aD, aE, aF, aG, Q, R, C, h, aH, D, aI, l, S, T, aJ, aK int32
	var aL, U, c, d, V, W, X, Y, Z, aa, aM, aN, aO, aP, i, ab int32
	var ac, ad, ae, af, ag, ah, ai, E, aj, j, k, ak, al, e, r, am int32
	var an, n, s, aQ, aR, aS, t, ao, ap, u, aq, ar, as, o int32
	var aT int64
	_, _ = az, aS
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aT = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 99672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+124861, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	as = m.G1
	Fn5596(m, as+99619, 22, as+3341)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 99672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+124861, b+32)
	a = m.M
	goto b
v:
	n = f + 2
	goto a
w:
	n = f + 3
	goto a
e:
	R = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[78])))
	D = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[79])))
	aI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aH, D, aI)
	a = m.M
	if l == 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		c = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	c = l
k:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		af = c
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+56))
	if Z == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa == 0 {
		goto m
	}
	aM = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aM
n:
	if i == 0 {
		ag = d
		ah = c
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		j = i
		k = h
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		j = i
		k = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	k = h
g:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		e = j
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		e = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = j
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		o = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		o = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		o = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = e
	goto d
q:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto A
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
B:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		n = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto B
	}
	B = O
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
C:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		n = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto D
	}
	n = f + 1
	goto a
s:
	aA = m.G1
	aB = Fn5636(m, l3, G, b+56, b+72, l2, p, aA+99672)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto q
i:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5636(m, l3, G, b+56, b+72, l2, p, av+99672)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto j
D:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto w
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto C
	}
	goto e
o:
	Fn5583(m, ah)
	a = m.M
	Fn5583(m, ag)
	a = m.M
	ai = m.G1
	Fn5596(m, ai+99619, 23, ai+3341)
	a = m.M
	E = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == E {
		e = E
		goto h
	}
	j = E
	k = aj
	goto g
l:
	ag = 0
	ah = af
	goto o
r:
	af = 0
	goto l
x:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto I
	}
	aJ = m.G22
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, T, aK)
	a = m.M
	if aL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	U = Fn5602(m, D)
	a = m.M
	if U == 0 {
		goto r
	}
	c = U
	goto k
m:
	if Y == 0 {
		goto J
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if aN != 0 {
		aO = Fn5642(m, c, d)
		a = m.M
		i = aO
		goto n
	}
J:
	aP = Fn5643(m, c, d)
	a = m.M
	i = aP
	goto n
}
func Fn5653(m *base.Module) int32 {
	a := m.M
	var K, b, o, L, p, N, q, O, P, Q, R, S, T, f, U, r int32
	var V, s, W, X, Y, Z, aa, ab, g, ac, t, ad, u, ae, af, ag int32
	var ah, ai, aj, h, ak, v, al, w, am, an, ao, ap, aq, ar, i, as int32
	var x, at, y, au, av, aw, ax, ay, az, j, aA, z, aB, A, aC, aD int32
	var aE, aF, aG, aH, k, aI, B, aJ, C, aK, aL, aM, aN, aO, aP, l int32
	var aQ, D, aR, E, aS, aT, aU, aV, aW, aX, n, aY, F, aZ, G, H int32
	var a0, a1, a2, a3, a4, c, I, a5, e, J, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, S, V, aa, ad, ai, al, aq, at, ay, aB, aG, aJ, aO, aR, aW
	_, _ = aZ, a4
	K = m.G0
	b = K - 144
	m.G0 = b
	o = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	N = m.Env.PyObject_GetOptionalAttr(m, L, p, b+140)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))) = q
		U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
		r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
		V = m.Env.PyObject_GetOptionalAttr(m, U, r, b+140)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if s != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84]))) = s
			ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
			t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
			ad = m.Env.PyObject_GetOptionalAttr(m, ac, t, b+140)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if u != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = u
				ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
				v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
				al = m.Env.PyObject_GetOptionalAttr(m, ak, v, b+140)
				a = m.M
				w = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if w != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88]))) = w
					as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
					x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
					at = m.Env.PyObject_GetOptionalAttr(m, as, x, b+140)
					a = m.M
					y = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if y != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = y
						aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
						z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
						aB = m.Env.PyObject_GetOptionalAttr(m, aA, z, b+140)
						a = m.M
						A = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if A != 0 {
							k = m.G1
							*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92]))) = A
							aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
							B = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
							aJ = m.Env.PyObject_GetOptionalAttr(m, aI, B, b+140)
							a = m.M
							C = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if C != 0 {
								l = m.G1
								*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))) = C
								aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
								D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
								aR = m.Env.PyObject_GetOptionalAttr(m, aQ, D, b+140)
								a = m.M
								E = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if E != 0 {
									n = m.G1
									*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96]))) = E
									aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
									F = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
									aZ = m.Env.PyObject_GetOptionalAttr(m, aY, F, b+140)
									a = m.M
									G = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if G != 0 {
										c = m.G1
										I = m.G55
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = I
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = I
										a5 = m.G14
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = a5
										e = m.G16
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = e
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = G
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = c + 1005152
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = c + 1006304
										J = c + 1005744
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = J
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = c + 1006396
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = J
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = c + 1005308
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = c + 1004952
										d = 0
									} else {
										H = -1
										a0 = m.Env.PyErr_Occurred(m)
										a = m.M
										if a0 != 0 {
											d = H
										} else {
											*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
											a1 = m.G1
											a2 = m.G11
											a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
											a4 = m.Env.PyErr_Format(m, a3, a1+71504, b+128)
											a = m.M
											d = H
										}
									}
								} else {
									aS = m.Env.PyErr_Occurred(m)
									a = m.M
									if aS != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
										aT = m.G1
										aU = m.G11
										aV = *(*int32)(unsafe.Add(a, uint32(aU)))
										aW = m.Env.PyErr_Format(m, aV, aT+71504, b+112)
										a = m.M
									}
									aX = m.G1
									*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[96]))) = 0
									d = -1
								}
							} else {
								aK = m.Env.PyErr_Occurred(m)
								a = m.M
								if aK != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
									aL = m.G1
									aM = m.G11
									aN = *(*int32)(unsafe.Add(a, uint32(aM)))
									aO = m.Env.PyErr_Format(m, aN, aL+71504, b+96)
									a = m.M
								}
								aP = m.G1
								*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[94]))) = 0
								d = -1
							}
						} else {
							aC = m.Env.PyErr_Occurred(m)
							a = m.M
							if aC != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
								aD = m.G1
								aE = m.G11
								aF = *(*int32)(unsafe.Add(a, uint32(aE)))
								aG = m.Env.PyErr_Format(m, aF, aD+71504, b+80)
								a = m.M
							}
							aH = m.G1
							*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[92]))) = 0
							d = -1
						}
					} else {
						au = m.Env.PyErr_Occurred(m)
						a = m.M
						if au != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
							av = m.G1
							aw = m.G11
							ax = *(*int32)(unsafe.Add(a, uint32(aw)))
							ay = m.Env.PyErr_Format(m, ax, av+71504, b+64)
							a = m.M
						}
						az = m.G1
						*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[90]))) = 0
						d = -1
					}
				} else {
					am = m.Env.PyErr_Occurred(m)
					a = m.M
					if am != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
						an = m.G1
						ao = m.G11
						ap = *(*int32)(unsafe.Add(a, uint32(ao)))
						aq = m.Env.PyErr_Format(m, ap, an+71504, b+48)
						a = m.M
					}
					ar = m.G1
					*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[88]))) = 0
					d = -1
				}
			} else {
				ae = m.Env.PyErr_Occurred(m)
				a = m.M
				if ae != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
					af = m.G1
					ag = m.G11
					ah = *(*int32)(unsafe.Add(a, uint32(ag)))
					ai = m.Env.PyErr_Format(m, ah, af+71504, b+32)
					a = m.M
				}
				aj = m.G1
				*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[86]))) = 0
				d = -1
			}
		} else {
			W = m.Env.PyErr_Occurred(m)
			a = m.M
			if W != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
				X = m.G1
				Y = m.G11
				Z = *(*int32)(unsafe.Add(a, uint32(Y)))
				aa = m.Env.PyErr_Format(m, Z, X+71504, b+16)
				a = m.M
			}
			ab = m.G1
			*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[84]))) = 0
			d = -1
		}
	} else {
		O = m.Env.PyErr_Occurred(m)
		a = m.M
		if O != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			P = m.G1
			Q = m.G11
			R = *(*int32)(unsafe.Add(a, uint32(Q)))
			S = m.Env.PyErr_Format(m, R, P+71504, b)
			a = m.M
		}
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[82]))) = 0
		d = -1
	}
	m.G0 = b + 144
	return d
}
func Fn6049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, B, am, n, C, t, D, u, E, an, ao, v, F, w, G int32
	var o, ap, aq, ar, as, at, H, x, y, I, au, J, K, z, g, h int32
	var av, aw, ax, ay, L, i, d, N, az, aA, c, O, P, aB, aC, aD int32
	var aE, Q, R, S, T, aF, A, aG, j, U, V, aH, aI, aJ, W, X int32
	var Y, p, Z, e, aa, ab, f, ac, ad, ae, af, k, q, aK, aL, aM int32
	var r, ag, ah, s, ai, aj, ak, l int32
	var aN int64
	_, _ = ar, aM
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aN = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 4659
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, o+124861, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	ak = m.G1
	Fn5700(m, ak+4608, 1129, ak+3818)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 4659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27635
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+124861, b+32)
	a = m.M
	goto b
t:
	k = g + 2
	goto a
u:
	k = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		goto w
	}
	aB = m.G18
	if c == aB {
		goto m
	}
	aC = m.G17
	if c == aC {
		goto m
	}
	aD = m.G5
	if c != aD {
		goto x
	}
m:
	aE = m.G18
	S = base.B2i32(c == aE)
y:
	if S != 0 {
		goto z
	}
	T = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[116])))
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[117])))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aF, A, aG)
	a = m.M
	if j == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	e = j
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		f = e
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		f = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
i:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if i == 0 {
		l = f
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		l = f
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = f
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto B
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
C:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		k = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto C
	}
	z = J
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = z
	h = b + 72 + z<<2
D:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if av == 0 {
		k = g
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aw != 0 {
		goto E
	}
	k = g + 1
	goto a
q:
	as = m.G1
	at = Fn5903(m, l3, C, b+56, b+72, l2, n, as+4659)
	a = m.M
	if at < 0 {
		goto b
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	an = m.G1
	ao = Fn5903(m, l3, C, b+56, b+72, l2, n, an+4659)
	a = m.M
	if ao < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
E:
	ax = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if ay == 0 {
		goto u
	}
	L = g + 4
	if L != 2 {
		g = L
		h = h + 16
		goto D
	}
	goto e
g:
	Z = m.G1
	Fn5700(m, Z+4608, p, Z+3818)
	a = m.M
	e = 0
	goto f
w:
	R = m.G1
	Fn5700(m, R+4608, 1130, R+3818)
	a = m.M
	f = 0
	goto i
x:
	Q = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= Q {
		S = Q
		goto y
	}
	p = 1131
	goto g
z:
	X = 0
	Y = Fn5898(m, c, X, X)
	a = m.M
	if Y != 0 {
		e = Y
		goto f
	}
	p = 1133
	goto g
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto p
	}
	aH = m.G22
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, V, aI)
	a = m.M
	if aJ != 0 {
		goto J
	}
	p = 1132
	goto g
p:
	W = Fn5703(m, A)
	a = m.M
	if W != 0 {
		e = W
		goto f
	}
	p = 1132
	goto g
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
}
func Fn7403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, at, b, au, y, z, I, A, av, aw, f, t, ax, ay, az, u int32
	var J, g, aA, K, aB, L, aC, v, aD, aE, aF, N, O, aG, e, l int32
	var P, aH, B, aI, n, Q, R, C, aJ, aK, aL, D, S, c, aM, T int32
	var aN, U, aO, aP, h, V, W, E, F, X, Y, Z, aQ, G, aR, o int32
	var aa, ab, aS, aT, aU, ac, d, aV, ad, aW, ae, aX, aY, i, af, ag int32
	var ah, w, ai, aj, x, ak, al, aZ, a0, p, am, an, j, k, ao, ap int32
	var q, r, aq, ar, as, s int32
	var a1 int64
	_, _ = az, aF
	H = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	au = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == H {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 52171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 125320
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, v+124861, b)
	a = m.M
a:
	as = m.G1
	Fn7353(m, as+52145, 72, as+2057)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
h:
	l = 0
	if e == l {
		j = l
		k = l
		goto b
	}
	P = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120])))
	B = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[121])))
	aI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aH, B, aI)
	a = m.M
	if n == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		c = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	c = n
i:
	aM = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[122])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if U == 0 {
		goto t
	}
	aO = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	h = aO
u:
	if h != 0 {
		goto v
	}
	an = c
w:
	j = 0
	k = an
b:
	Fn7332(m, e)
	a = m.M
	Fn7332(m, k)
	a = m.M
	Fn7332(m, j)
	a = m.M
	ao = m.G1
	Fn7353(m, ao+52145, 88, ao+2057)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		s = l
		goto c
	}
	q = ap
	r = l
j:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		s = r
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
x:
	aG = m.Env.PyObject_GetAttr(m, g, K)
	a = m.M
	e = aG
	goto h
y:
	if f == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aA = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[119])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if L == 0 {
		goto x
	}
	aC = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	e = aC
	goto h
f:
	if l2 != 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	g = u
	goto e
g:
	A = 0
	av = m.G1
	aw = Fn7404(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, av+52171, A)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw < A {
		goto y
	}
	if l2 != 0 {
		g = f
		goto e
	}
	if f != 0 {
		g = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 52171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125320
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, t+124861, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto g
s:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto B
	}
	C = 0
	aJ = m.G22
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, R, aK)
	a = m.M
	if aL == C {
		j = C
		k = C
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	D = 0
	S = Fn7355(m, B)
	a = m.M
	if S == D {
		j = D
		k = D
		goto b
	}
	c = S
	goto i
t:
	aP = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	h = aP
	goto u
v:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	E = 0
	F = Fn7405(m, e, h)
	a = m.M
	if F < E {
		j = h
		k = E
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if F != 0 {
		x = F
		goto d
	}
	Z = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[120])))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[121])))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, G, aR)
	a = m.M
	if o == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		d = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	d = o
m:
	aV = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[123])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ae == 0 {
		goto D
	}
	aX = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	i = aX
E:
	if i == 0 {
		j = d
		k = E
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ah = 0
	w = Fn7405(m, e, i)
	a = m.M
	if ah <= w {
		goto F
	}
	j = ah
	k = i
	goto b
o:
	an = 0
	goto w
d:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aZ = m.G17
	a0 = m.G18
	if x != 0 {
		goto G
	}
	p = aZ
H:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		q = g
		r = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	q = g
	r = p
	goto j
C:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto I
	}
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, ab, aT)
	a = m.M
	if aU == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ac = Fn7355(m, G)
	a = m.M
	if ac == 0 {
		goto o
	}
	d = ac
	goto m
D:
	aY = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	i = aY
	goto E
F:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		x = w
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		x = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = w
	goto d
G:
	p = a0
	goto H
}
func Fn7454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, b, E, k, F, r, G, s, H, t, I, u, aq, ar, v int32
	var J, w, K, x, L, l, as, at, au, y, av, aw, N, O, z, A int32
	var ax, B, C, d, e, ay, az, aA, aB, P, aC, Q, f, g, c, aD int32
	var R, aE, aF, S, T, aG, U, aH, V, aI, aJ, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae, af, ag, ah, i, n, aK, aL, aM, o, ai, aj int32
	var p, ak, al, q, am, an, ao, j int32
	var aN, aO int64
	_, _ = au, aM
	D = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == D {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ao = m.G1
	Fn7353(m, ao+93031, 317, ao+2057)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+124861, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + A
	goto a
e:
	aC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[126])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+76))
	if R == 0 {
		goto u
	}
	aE = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, g)
	a = m.M
	S = aE
v:
	T = 0
	if T <= S {
		goto w
	}
	aa = 318
x:
	ab = m.G1
	Fn7353(m, ab+93031, aa, ab+2057)
	a = m.M
	h = T
l:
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
	if g == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		j = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto y
	}
	z = b + 80 + l2<<2
	A = 0
z:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto z
	}
	C = l2 + B
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + C<<2
	e = C
A:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		i = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if az != 0 {
		goto B
	}
	i = e + 1
	goto a
o:
	y = 0
	av = m.G1
	aw = Fn7404(m, l3, F, b+64, y, b+80, l2, k, av+94045, y)
	a = m.M
	if aw < y {
		goto b
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	aq = m.G1
	ar = Fn7404(m, l3, F, b+64, u, b+80, l2, k, aq+94045, u)
	a = m.M
	if ar < u {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aB == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto A
	}
	goto e
u:
	aF = m.Env.PyObject_SetAttr(m, c, Q, g)
	a = m.M
	S = aF
	goto v
w:
	aG = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[127])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if V == 0 {
		goto I
	}
	aI = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, f)
	a = m.M
	W = aI
J:
	if 0 <= W {
		goto K
	}
	aa = 319
	goto x
I:
	aJ = m.Env.PyObject_SetAttr(m, c, U, f)
	a = m.M
	W = aJ
	goto J
K:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto l
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto l
}
func Fn8081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, an, b, ao, y, z, F, ap, aq, e, s, ar, as, at, t, G int32
	var c, H, au, av, f, I, aw, ax, A, J, K, L, N, O, u, ay int32
	var az, aA, P, Q, o, R, aB, S, aC, aD, d, aE, T, v, aF, aG int32
	var B, U, V, p, aH, C, W, aI, aJ, X, g, aK, w, Y, Z, aa int32
	var ab, h, i, j, ac, ad, q, k, ae, af, x, ag, ah, ai, D, aj int32
	var l, n, ak, al, am, r int32
	var aL int64
	_, _ = at, aA
	E = 0
	an = m.G0
	b = an - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	ao = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == E {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 96723
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125320
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+124861, b)
	a = m.M
a:
	am = m.G1
	Fn7921(m, am+96429, 249, am+2740)
	a = m.M
	r = 0
b:
	m.G0 = b + 64
	return r
c:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		r = l
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		r = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = l
	goto b
d:
	ai = m.G1
	Fn7921(m, ai+96429, 250, ai+2740)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj == D {
		r = D
		goto b
	}
	l = D
	n = aj
	goto c
k:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
e:
	if k == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if q == 0 {
		goto d
	}
	x = q
	goto k
r:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto s
	}
	R = 0
	h = R
	i = A
	j = R
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		q = h
		k = j
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		q = h
		k = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = h
	k = j
	goto e
t:
	if e == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
u:
	au = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	av = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[129])))
	if f == 0 {
		O = c
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
w:
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[130])))
	A = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483647), f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if A != 0 {
		goto r
	}
	O = 0
v:
	q = 0
	k = O
	goto e
i:
	if l2 != 1 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	c = t
	goto h
j:
	ap = m.G1
	aq = Fn8050(m, l3, l1+l2<<2, b+56, b+52, l2, y, ap+96723)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq < 0 {
		goto t
	}
	if l2 != 0 {
		c = e
		goto h
	}
	if e != 0 {
		c = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 96723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125320
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, s+124861, b+32)
	a = m.M
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
s:
	aB = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < S {
		goto z
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = S + 1
z:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = A
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aD
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		x = o
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aE))) = o
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
A:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	B = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483647), v)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if B == 0 {
		h = v
		i = d
		j = 0
		goto f
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		h = B
		i = d
		j = 0
		goto f
	}
	aH = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[132])))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		X = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[132])))
	X = aJ
B:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = X
	g = m.Env.PyList_New(m, int32(1))
	a = m.M
	if g == 0 {
		h = v
		i = d
		j = p
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aK))) = p
	w = m.Env.PyNumber_Add(m, d, g)
	a = m.M
	if w == 0 {
		h = g
		i = d
		j = 0
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		l = w
		n = c
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		l = w
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = w
	n = c
	goto c
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, E, ap, k, F, v, G, w, H, aq, ar, x, I, y, J int32
	var l, as, at, au, av, aw, K, z, A, L, ax, N, O, B, f, g int32
	var ay, az, aA, aB, P, Q, c, R, aC, aD, aE, h, i, S, T, C int32
	var D, U, V, n, d, e, o, aF, W, X, Y, Z, aa, ab, aG, aH int32
	var aI, ac, ad, ae, p, q, af, ag, ah, ai, j, r, aJ, aK, aL, s int32
	var aj, ak, t, al, am, an, u int32
	var aM int64
	_, _, _ = au, aI, aL
	ao = m.G0
	b = ao - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	E = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aM = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	if l3 == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto k
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 114592
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 27635
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124861, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	an = m.G1
	Fn8573(m, an+114517, 847, an+1635)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 114592
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 27635
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+124861, b+48)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
t:
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aC == 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = m.G12
	if aD == aE {
		goto v
	}
	n = b + 76
	d = 0
	e = c
	o = -2147483647
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	W = Fn8566(m, e, n, o)
	a = m.M
	if d == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if W == 0 {
		goto e
	}
	p = W
w:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		u = p
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		u = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = p
	goto g
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto x
	}
	z = l2
	A = b + 88 + l2<<2
	L = K
y:
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if ax == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto y
	}
	B = N
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = B
	g = b + 88 + B<<2
z:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if ay == 0 {
		j = f
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if az != 0 {
		goto A
	}
	j = f + 1
	goto a
o:
	av = m.G1
	aw = Fn8678(m, l3, F, b+72, b+88, l2, k, av+114592)
	a = m.M
	if aw < 0 {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	goto d
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	aq = m.G1
	ar = Fn8678(m, l3, F, b+72, b+88, l2, k, aq+114592)
	a = m.M
	if ar < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	goto l
A:
	aA = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aB == 0 {
		goto s
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto z
	}
	goto d
e:
	ae = m.G1
	Fn8573(m, ae+114517, 847, ae+1635)
	a = m.M
	p = 0
	goto w
u:
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 81380
	aG = m.G11
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, ab+62705, b)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
v:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
F:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
G:
	C = 2
	D = b + 72
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		n = D
		d = i
		e = h
		o = C
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		n = D
		d = i
		e = h
		o = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = D
	d = i
	e = h
	o = C
	goto h
}
func Fn8984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, y, am, k, z, r, A, s, B, an, ao, t, C, u, D int32
	var l, ap, aq, ar, as, at, E, v, w, F, au, G, H, x, e, f int32
	var av, aw, ax, ay, I, c, J, az, K, aA, L, aB, aC, d, aD, N int32
	var aE, O, aF, aG, g, P, Q, R, aH, aI, S, T, U, V, W, X int32
	var Y, Z, aa, ab, h, ac, ad, n, ae, af, i, o, aJ, aK, aL, p int32
	var ag, ah, q, ai, aj, ak, j int32
	var aM int64
	_, _ = ar, aL
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aM = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 82803
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+124861, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ak = m.G1
	Fn8765(m, ak+82763, 849, ak+3787)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 82803
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+124861, b+32)
	a = m.M
	goto c
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
v:
	az = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[137])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if L == 0 {
		goto w
	}
	aB = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	d = aB
x:
	if d == 0 {
		goto j
	}
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[138])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if O == 0 {
		goto y
	}
	aF = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	g = aF
z:
	if g == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if S == 0 {
		goto b
	}
	h = S
A:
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		j = h
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		j = h
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto e
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto B
	}
	v = l2
	w = b + 56 + l2<<2
	F = E
C:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if au == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto C
	}
	x = G
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = x
	f = b + 56 + x<<2
D:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		i = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto E
	}
	i = e + 1
	goto a
q:
	as = m.G1
	at = Fn8903(m, l3, z, b+64, b+56, l2, k, as+82803)
	a = m.M
	if at < 0 {
		goto c
	}
	goto o
h:
	if l2 != 2 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	an = m.G1
	ao = Fn8903(m, l3, z, b+64, b+56, l2, k, an+82803)
	a = m.M
	if ao < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
E:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto u
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto D
	}
	goto f
w:
	aC = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	d = aC
	goto x
b:
	ab = m.G1
	Fn8765(m, ab+82763, 858, ab+3787)
	a = m.M
	h = 0
	goto A
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
y:
	aG = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	g = aG
	goto z
}
func Fn8985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, y, am, k, z, r, A, s, B, an, ao, t, C, u, D int32
	var l, ap, aq, ar, as, at, E, v, w, F, au, G, H, x, e, f int32
	var av, aw, ax, ay, I, c, J, az, K, aA, L, aB, aC, d, aD, N int32
	var aE, O, aF, aG, g, P, Q, R, aH, aI, S, T, U, V, W, X int32
	var Y, Z, aa, ab, h, ac, ad, n, ae, af, i, o, aJ, aK, aL, p int32
	var ag, ah, q, ai, aj, ak, j int32
	var aM int64
	_, _ = ar, aL
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aM = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 83413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+124861, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ak = m.G1
	Fn8765(m, ak+83373, 860, ak+3787)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 83413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+124861, b+32)
	a = m.M
	goto c
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
v:
	az = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[137])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if L == 0 {
		goto w
	}
	aB = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	d = aB
x:
	if d == 0 {
		goto j
	}
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[138])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if O == 0 {
		goto y
	}
	aF = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	g = aF
z:
	if g == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if S == 0 {
		goto b
	}
	h = S
A:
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		j = h
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		j = h
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto e
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto B
	}
	v = l2
	w = b + 56 + l2<<2
	F = E
C:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if au == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto C
	}
	x = G
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = x
	f = b + 56 + x<<2
D:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		i = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto E
	}
	i = e + 1
	goto a
q:
	as = m.G1
	at = Fn8903(m, l3, z, b+64, b+56, l2, k, as+83413)
	a = m.M
	if at < 0 {
		goto c
	}
	goto o
h:
	if l2 != 2 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	an = m.G1
	ao = Fn8903(m, l3, z, b+64, b+56, l2, k, an+83413)
	a = m.M
	if ao < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
E:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto u
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto D
	}
	goto f
w:
	aC = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	d = aC
	goto x
b:
	ab = m.G1
	Fn8765(m, ab+83373, 869, ab+3787)
	a = m.M
	h = 0
	goto A
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
y:
	aG = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	g = aG
	goto z
}
func Fn8986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, y, am, k, z, r, A, s, B, an, ao, t, C, u, D int32
	var l, ap, aq, ar, as, at, E, v, w, F, au, G, H, x, e, f int32
	var av, aw, ax, ay, I, c, J, az, K, aA, L, aB, aC, d, aD, N int32
	var aE, O, aF, aG, g, P, Q, R, aH, aI, S, T, U, V, W, X int32
	var Y, Z, aa, ab, h, ac, ad, n, ae, af, i, o, aJ, aK, aL, p int32
	var ag, ah, q, ai, aj, ak, j int32
	var aM int64
	_, _ = ar, aL
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	y = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aM = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 83357
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+124861, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ak = m.G1
	Fn8765(m, ak+83317, 871, ak+3787)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 83357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+124861, b+32)
	a = m.M
	goto c
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
v:
	az = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[137])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if L == 0 {
		goto w
	}
	aB = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	d = aB
x:
	if d == 0 {
		goto j
	}
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[138])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if O == 0 {
		goto y
	}
	aF = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	g = aF
z:
	if g == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if S == 0 {
		goto b
	}
	h = S
A:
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		j = h
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		j = h
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto e
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto B
	}
	v = l2
	w = b + 56 + l2<<2
	F = E
C:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if au == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto C
	}
	x = G
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = x
	f = b + 56 + x<<2
D:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		i = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto E
	}
	i = e + 1
	goto a
q:
	as = m.G1
	at = Fn8903(m, l3, z, b+64, b+56, l2, k, as+83357)
	a = m.M
	if at < 0 {
		goto c
	}
	goto o
h:
	if l2 != 2 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	an = m.G1
	ao = Fn8903(m, l3, z, b+64, b+56, l2, k, an+83357)
	a = m.M
	if ao < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
E:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto u
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto D
	}
	goto f
w:
	aC = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	d = aC
	goto x
b:
	ab = m.G1
	Fn8765(m, ab+83317, 880, ab+3787)
	a = m.M
	h = 0
	goto A
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
y:
	aG = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	g = aG
	goto z
}
func Fn8990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, C, am, l, D, u, E, v, F, an, ao, w, G, x, H int32
	var n, ap, aq, ar, as, at, I, y, z, J, au, K, L, A, e, f int32
	var av, aw, ax, ay, N, d, O, c, P, az, aA, g, Q, R, aB, o int32
	var aC, aD, i, B, S, T, U, aE, aF, V, W, X, j, Y, p, Z int32
	var aa, ab, h, ac, ad, ae, af, k, q, aG, aH, aI, r, ag, ah, s int32
	var ai, aj, ak, t int32
	var aJ int64
	_, _ = ar, aI
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aJ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80944
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+124861, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ak = m.G1
	Fn8765(m, ak+80904, 939, ak+3787)
	a = m.M
	t = 0
g:
	m.G0 = b + 80
	return t
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27635
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, q+124861, b+32)
	a = m.M
	goto b
r:
	k = e + 2
	goto a
s:
	k = e + 3
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
t:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	g = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if g == 0 {
		goto u
	}
	aB = m.G5
	if g != aB {
		goto v
	}
	o = 950
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[145])))
	i = Fn8752(m, aD)
	a = m.M
	if i == 0 {
		j = o
		goto e
	}
	B = 0
	Fn8800(m, i, B, B, B)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		j = o
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		j = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = o
e:
	Y = m.G1
	Fn8765(m, Y+80904, j, Y+3787)
	a = m.M
	p = 0
w:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = p
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		h = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
h:
	if c == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		t = h
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		t = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = h
	goto g
m:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto x
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
y:
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if au == 0 {
		k = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto y
	}
	A = K
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = A
	f = b + 72 + A<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		k = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	k = e + 1
	goto a
o:
	as = m.G1
	at = Fn8903(m, l3, D, b+56, b+72, l2, l, as+80944)
	a = m.M
	if at < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto d
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	an = m.G1
	ao = Fn8903(m, l3, D, b+56, b+72, l2, l, an+80944)
	a = m.M
	if ao < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto s
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto z
	}
	goto d
u:
	ab = m.G1
	Fn8765(m, ab+80904, 948, ab+3787)
	a = m.M
	h = 0
	goto h
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if V != 0 {
		p = V
		goto w
	}
	j = 951
	goto e
}
func Fn9317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, an, b, C, k, D, r, E, s, F, t, G, ao, ap, u, H int32
	var v, I, w, J, l, aq, ar, as, at, au, K, L, x, y, av, z int32
	var A, d, e, aw, ax, ay, az, N, aA, O, f, g, c, aB, P, aC int32
	var aD, Q, R, aE, S, aF, T, aG, aH, U, V, W, X, Y, Z, h int32
	var aa, ab, ac, ad, ae, af, i, n, aI, aJ, aK, o, ag, ah, p, ai int32
	var aj, q, ak, al, am, j int32
	var aL, aM int64
	_, _ = as, aK
	B = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == B {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	am = m.G1
	Fn9155(m, am+92578, 1134, am+2093)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+124861, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + y
	goto a
e:
	aA = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[149])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if P == 0 {
		goto u
	}
	aC = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, g)
	a = m.M
	Q = aC
v:
	R = 0
	if R <= Q {
		goto w
	}
	Y = 1135
x:
	Z = m.G1
	Fn9155(m, Z+92578, Y, Z+2093)
	a = m.M
	h = R
l:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		j = h
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
n:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto y
	}
	x = b + 80 + l2<<2
	y = 0
z:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av == 0 {
		goto t
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto z
	}
	A = l2 + z
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + A<<2
	e = A
A:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw == 0 {
		i = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ax != 0 {
		goto B
	}
	i = e + 1
	goto a
o:
	at = m.G1
	au = Fn9212(m, l3, D, b+64, b+80, l2, k, at+94045)
	a = m.M
	if au < 0 {
		goto b
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ao = m.G1
	ap = Fn9212(m, l3, D, b+64, b+80, l2, k, ao+94045)
	a = m.M
	if ap < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	ay = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if az == 0 {
		goto s
	}
	N = e + 4
	if N != 3 {
		d = d + 16
		e = N
		goto A
	}
	goto e
u:
	aD = m.Env.PyObject_SetAttr(m, c, O, g)
	a = m.M
	Q = aD
	goto v
w:
	aE = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[150])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if T == 0 {
		goto I
	}
	aG = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, f)
	a = m.M
	U = aG
J:
	if 0 <= U {
		goto K
	}
	Y = 1136
	goto x
I:
	aH = m.Env.PyObject_SetAttr(m, c, S, f)
	a = m.M
	U = aH
	goto J
K:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto l
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto l
}
func Fn9899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, am, b, E, k, F, s, G, t, H, u, I, an, ao, v, J int32
	var w, K, x, L, l, ap, aq, ar, as, at, N, O, y, z, au, A int32
	var B, d, e, av, aw, ax, ay, P, az, Q, g, f, aA, R, aB, aC int32
	var c, S, aD, aE, T, U, C, V, W, X, Y, h, Z, aa, ab, ac int32
	var n, ad, ae, i, o, aF, aG, aH, p, af, ag, q, ah, ai, r, aj int32
	var ak, al, j int32
	var aI, aJ int64
	_, _ = ar, aH
	D = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == D {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 67410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn9657(m, al+67269, 2603, al+2429)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 67410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+124861, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + z
	goto a
e:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[153])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if R == 0 {
		goto u
	}
	aB = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aB
v:
	if c == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aE, b+64, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto h
	}
	C = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		W = C
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto h
	}
	W = V
y:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if T != 0 {
		h = T
		goto z
	}
w:
	Y = m.G1
	Fn9657(m, Y+67269, 2612, Y+2429)
	a = m.M
	h = 0
z:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		j = h
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		j = h
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	N = 3
	O = l2 & N
	if O == N {
		B = l2
		goto A
	}
	y = b + 80 + l2<<2
	z = 0
B:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		goto t
	}
	A = z + 1
	if O^A != 3 {
		y = y + 4
		z = A
		goto B
	}
	B = l2 + A
A:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + B<<2
	e = B
C:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		i = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto D
	}
	i = e + 1
	goto a
o:
	as = m.G1
	at = Fn9762(m, l3, F, b+64, b+80, l2, k, as+67410)
	a = m.M
	if at < 0 {
		goto b
	}
	goto n
j:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	an = m.G1
	ao = Fn9762(m, l3, F, b+64, b+80, l2, k, an+67410)
	a = m.M
	if ao < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto C
	}
	goto e
u:
	aC = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = aC
	goto v
}
func Fn9910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, v, ay, w, x, I, y, J, z, K, A, L, az, aA, N int32
	var aB, O, aC, P, g, Q, aD, R, aE, S, h, aF, B, aG, C, i int32
	var T, U, j, V, D, E, F, W, G, X, aH, Y, aI, Z, H, aJ int32
	var aa, aK, ab, c, aL, ac, ad, aM, aN, aO, d, e, aP, aQ, k, l int32
	var ae, af, n, ag, ah, o, ai, aj, p, ak, al, am, q, aR, aS, aT int32
	var r, an, ao, s, ap, aq, t, ar, as, u, at, au, av, f int32
	var aw, aU, aV int64
	_, _, _ = aL, aO, aT
	ax = m.G0
	b = ax - 112
	m.G0 = b
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	v = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	aU = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 75631
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 27635
	aL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	ac = c + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 2 {
		goto w
	}
	ad = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, c+124861, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	av = m.G1
	Fn9657(m, av+75602, 3117, av+2429)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 75631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+124861, b+32)
	a = m.M
	goto d
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = Fn9911(m, aP, aQ, e, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		f = k
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		f = k
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = k
	goto c
k:
	C = 0
	switch l2 + -2 {
	case 0:
		D = C
		E = C
		goto q
	case 1:
		U = C
		goto r
	case 2:
		goto y
	default:
		goto t
	}
l:
	az = m.G1
	aA = Fn9762(m, l3, l1+l2<<2, b+64, b+96, l2, w, az+75631)
	a = m.M
	if aA < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N != 0 {
		g = N
		goto z
	}
	aB = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < O {
		goto A
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = O + 1
A:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	g = P
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		h = Q
		goto B
	}
	aD = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < R {
		goto C
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = R + 1
C:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	h = S
B:
	if 1 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aF == 0 {
		am = l2
		goto p
	}
	B = l2 + 1
	if B == 2 {
		d = h
		e = g
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aG == 0 {
		am = B
		goto p
	}
	d = h
	e = g
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto n
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto o
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if E != 0 {
		H = E
		goto J
	}
	aH = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Y {
		goto K
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	H = Z
J:
	if D != 0 {
		d = D
		e = H
		goto a
	}
	aJ = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aa {
		goto L
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa + 1
L:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	d = ab
	e = H
	goto a
r:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	D = U
	E = j
	goto q
y:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	U = i
	goto r
u:
	ac = c + 7219
	goto v
w:
	ad = 2
	goto x
}
func Fn9914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ah, b, ai, s, t, F, aj, ak, e, k, al, am, an, l, G int32
	var h, u, H, ao, d, I, ap, v, aq, i, J, n, ar, as, at, K int32
	var L, N, au, av, aw, O, f, P, Q, R, ax, S, ay, T, az, aA int32
	var w, x, aB, aC, y, U, aD, aE, aF, aG, aH, aI, z, V, aJ, aK int32
	var aL, A, aM, B, W, aN, aO, aP, C, X, aQ, aR, aS, D, Y, aT int32
	var aU, Z, aV, aW, aa, o, p, ab, c, q, ac, ad, g, r, ae, af int32
	var ag, j int32
	var aX int64
	_, _ = an, at
	E = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ai = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == E {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125320
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+124861, b)
	a = m.M
b:
	ag = m.G1
	Fn9657(m, ag+64416, 3212, ag+2429)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = g
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		j = g
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = g
	goto c
j:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		g = q
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		g = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = q
	goto d
a:
	if d == 0 {
		g = c
		goto d
	}
	q = c
	goto j
e:
	Fn9629(m, p)
	a = m.M
	ab = m.G1
	Fn9657(m, ab+64416, o, ab+2429)
	a = m.M
	c = 0
	goto a
k:
	o = 3214
	p = 0
	goto e
f:
	P = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if 0 <= P {
		goto o
	}
	o = 3214
	p = f
	goto e
p:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto q
	}
	au = m.G22
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, N, av)
	a = m.M
	if aw == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	O = Fn9660(m, v)
	a = m.M
	if O == 0 {
		goto k
	}
	f = O
	goto f
r:
	if e == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		d = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = ao
s:
	I = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[160])))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ap, v, aq)
	a = m.M
	if i == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		f = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	f = i
	goto f
h:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	h = l
	goto g
i:
	aj = m.G1
	ak = Fn9762(m, l3, l1+l2<<2, b+64, b+76, l2, s, aj+64431)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak < 0 {
		goto r
	}
	if l2 != 0 {
		h = e
		goto g
	}
	if e != 0 {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 64431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125320
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+124861, b+32)
	a = m.M
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
o:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if P != 1 {
		goto v
	}
	ax = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[162])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if T == 0 {
		goto w
	}
	az = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	w = az
x:
	if w != 0 {
		q = w
		goto j
	}
	o = 3215
	p = 0
	goto e
v:
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if aB&1 == 0 {
		goto y
	}
	aC = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[164])))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		c = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[164])))
	c = aE
	goto a
w:
	aA = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	w = aA
	goto x
y:
	aF = m.G10
	if x == aF {
		goto z
	}
	aG = m.G10
	aH = m.Env.PyType_IsSubtype(m, x, aG)
	a = m.M
	if aH == 0 {
		goto A
	}
z:
	aI = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[161])))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		c = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[161])))
	c = aK
	goto a
A:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if A&268435456 == 0 {
		goto B
	}
	aM = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[165])))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		c = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[165])))
	c = aO
	goto a
B:
	if A&33554432 == 0 {
		goto C
	}
	aP = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[166])))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		c = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[166])))
	c = aR
	goto a
C:
	if A&536870912 == 0 {
		goto D
	}
	aS = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[167])))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		c = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[167])))
	c = aU
	goto a
D:
	Z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[162])))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[163])))
	aa = Fn9820(m, d, aV, aW)
	a = m.M
	if aa != 0 {
		c = aa
		goto a
	}
	o = 3230
	p = 0
	goto e
}
func Fn10447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, an, b, ao, y, z, F, ap, aq, e, s, ar, as, at, t, G int32
	var c, H, au, av, f, I, aw, ax, A, J, K, L, N, O, u, ay int32
	var az, aA, P, Q, o, R, aB, S, aC, aD, d, aE, T, v, aF, aG int32
	var B, U, V, p, aH, C, W, aI, aJ, X, g, aK, w, Y, Z, aa int32
	var ab, h, i, j, ac, ad, q, k, ae, af, x, ag, ah, ai, D, aj int32
	var l, n, ak, al, am, r int32
	var aL int64
	_, _ = at, aA
	E = 0
	an = m.G0
	b = an - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	ao = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == E {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 96723
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125320
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+124861, b)
	a = m.M
a:
	am = m.G1
	Fn10282(m, am+96464, 198, am+2765)
	a = m.M
	r = 0
b:
	m.G0 = b + 64
	return r
c:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		r = l
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		r = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	r = l
	goto b
d:
	ai = m.G1
	Fn10282(m, ai+96464, 199, ai+2765)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj == D {
		r = D
		goto b
	}
	l = D
	n = aj
	goto c
k:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
e:
	if k == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if q == 0 {
		goto d
	}
	x = q
	goto k
r:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto s
	}
	R = 0
	h = R
	i = A
	j = R
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		q = h
		k = j
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		q = h
		k = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = h
	k = j
	goto e
t:
	if e == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
u:
	au = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	av = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[169])))
	if f == 0 {
		O = c
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
w:
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[170])))
	A = m.Env.PyObject_VectorcallMethod(m, ax, b+56, int32(-2147483647), f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if A != 0 {
		goto r
	}
	O = 0
v:
	q = 0
	k = O
	goto e
i:
	if l2 != 1 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	c = t
	goto h
j:
	ap = m.G1
	aq = Fn10416(m, l3, l1+l2<<2, b+56, b+52, l2, y, ap+96723)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq < 0 {
		goto t
	}
	if l2 != 0 {
		c = e
		goto h
	}
	if e != 0 {
		c = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 96723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125320
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, s+124861, b+32)
	a = m.M
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
s:
	aB = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < S {
		goto z
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = S + 1
z:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = A
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aD
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		x = o
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aE))) = o
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
A:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	B = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483647), v)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if B == 0 {
		h = v
		i = d
		j = 0
		goto f
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		h = B
		i = d
		j = 0
		goto f
	}
	aH = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[172])))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		X = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[172])))
	X = aJ
B:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = X
	g = m.Env.PyList_New(m, int32(1))
	a = m.M
	if g == 0 {
		h = v
		i = d
		j = p
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aK))) = p
	w = m.Env.PyNumber_Add(m, d, g)
	a = m.M
	if w == 0 {
		h = g
		i = d
		j = 0
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		l = w
		n = c
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		l = w
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = w
	n = c
	goto c
}
func Fn10733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, G, aw, k, H, v, I, w, J, x, ax, ay, y, K, z int32
	var L, l, az, aA, aB, A, aC, aD, N, B, C, O, aE, P, Q, D int32
	var e, f, aF, aG, aH, aI, R, S, n, E, F, T, aJ, U, V, g int32
	var aK, aL, W, X, Y, Z, c, aa, ab, aM, o, aN, aO, ac, aP, p int32
	var ad, ae, h, af, ag, ah, ai, aj, ak, d, q, al, am, r, an, ao int32
	var i, s, aQ, aR, aS, t, ap, aq, u, ar, as, at, j int32
	var aT, au int64
	_, _, _ = aB, aK, aS
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aT = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 48943
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, l+124861, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn10601(m, at+48919, 242, at+2275)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 48943
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+124861, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	S = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[176])))
	if T < 1 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aJ != 20 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[176]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+1055396+V<<2)+1528))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	au = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(g))) = au
	aK = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	aM = m.G2
	o = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	p = Fn10735(m, aN, aM+5859, aO, c, ac, ac, aP)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		j = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
x:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE == 0 {
		i = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto x
	}
	D = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = D
	f = b + 72 + D<<2
y:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF == 0 {
		i = e
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aG != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	A = 0
	aC = m.G1
	aD = Fn10720(m, l3, H, b+56, A, b+72, l2, k, aC+48943, A)
	a = m.M
	if aD < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ax = m.G1
	ay = Fn10720(m, l3, H, b+56, x, b+72, l2, k, ax+48943, x)
	a = m.M
	if ay < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aH = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aH == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aI == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn10601(m, af+48919, 242, af+2275)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto f
	}
	aj = ai
	ak = h
	goto m
l:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+152))
	W = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto h
}
func Fn10771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, G, aw, k, H, v, I, w, J, x, ax, ay, y, K, z int32
	var L, l, az, aA, aB, A, aC, aD, N, B, C, O, aE, P, Q, D int32
	var e, f, aF, aG, aH, aI, R, S, n, E, F, T, aJ, U, V, g int32
	var aK, aL, W, X, Y, Z, c, aa, ab, aM, o, aN, aO, ac, aP, p int32
	var ad, ae, h, af, ag, ah, ai, aj, ak, d, q, al, am, r, an, ao int32
	var i, s, aQ, aR, aS, t, ap, aq, u, ar, as, at, j int32
	var aT, au int64
	_, _, _ = aB, aK, aS
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aT = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 37437
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, l+124861, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn10601(m, at+37413, 497, at+2275)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 37437
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+124861, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	S = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[183])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[184])))
	if T < 1 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aJ != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[184]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+1055396+V<<2)+1636))
	au = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(g))) = au
	aK = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	aM = m.G2
	o = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	p = Fn10735(m, aN, aM+5861, aO, c, ac, ac, aP)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		j = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
x:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE == 0 {
		i = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto x
	}
	D = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = D
	f = b + 72 + D<<2
y:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if aF == 0 {
		i = e
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aG != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	A = 0
	aC = m.G1
	aD = Fn10720(m, l3, H, b+56, A, b+72, l2, k, aC+37437, A)
	a = m.M
	if aD < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ax = m.G1
	ay = Fn10720(m, l3, H, b+56, x, b+72, l2, k, ax+37437, x)
	a = m.M
	if ay < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aH = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aH == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aI == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn10601(m, af+37413, 497, af+2275)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto f
	}
	aj = ai
	ak = h
	goto m
l:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+152))
	W = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto h
}
func Fn11336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, an, b, C, k, D, r, E, s, F, t, G, ao, ap, u, H int32
	var v, I, w, J, l, aq, ar, as, at, au, K, L, x, y, av, z int32
	var A, d, e, aw, ax, ay, az, N, aA, O, f, g, c, aB, P, aC int32
	var aD, Q, R, aE, S, aF, T, aG, aH, U, V, W, X, Y, Z, h int32
	var aa, ab, ac, ad, ae, af, i, n, aI, aJ, aK, o, ag, ah, p, ai int32
	var aj, q, ak, al, am, j int32
	var aL, aM int64
	_, _ = as, aK
	B = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == B {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	am = m.G1
	Fn11235(m, am+91017, 31, am+1772)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+124861, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + y
	goto a
e:
	aA = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[189])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if P == 0 {
		goto u
	}
	aC = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, g)
	a = m.M
	Q = aC
v:
	R = 0
	if R <= Q {
		goto w
	}
	Y = 32
x:
	Z = m.G1
	Fn11235(m, Z+91017, Y, Z+1772)
	a = m.M
	h = R
l:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		j = h
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
n:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto y
	}
	x = b + 80 + l2<<2
	y = 0
z:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av == 0 {
		goto t
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto z
	}
	A = l2 + z
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + A<<2
	e = A
A:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw == 0 {
		i = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ax != 0 {
		goto B
	}
	i = e + 1
	goto a
o:
	at = m.G1
	au = Fn11337(m, l3, D, b+64, b+80, l2, k, at+94045)
	a = m.M
	if au < 0 {
		goto b
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ao = m.G1
	ap = Fn11337(m, l3, D, b+64, b+80, l2, k, ao+94045)
	a = m.M
	if ap < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	ay = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if az == 0 {
		goto s
	}
	N = e + 4
	if N != 3 {
		d = d + 16
		e = N
		goto A
	}
	goto e
u:
	aD = m.Env.PyObject_SetAttr(m, c, O, g)
	a = m.M
	Q = aD
	goto v
w:
	aE = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[190])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if T == 0 {
		goto I
	}
	aG = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, f)
	a = m.M
	U = aG
J:
	if 0 <= U {
		goto K
	}
	Y = 33
	goto x
I:
	aH = m.Env.PyObject_SetAttr(m, c, S, f)
	a = m.M
	U = aH
	goto J
K:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto l
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto l
}
func Fn11764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, e, aL, r, I, c, j, J, aM, aN, aO, K, aP, aQ, L, N int32
	var O, s, P, aR, Q, b, t, w, f, aS, aT, R, aU, x, S, y int32
	var T, U, z, A, V, W, aV, aW, aX, X, Y, B, Z, u, aa, ab int32
	var ac, aY, C, aZ, o, ad, ae, a0, a1, a2, af, d, a3, ag, D, a4 int32
	var ah, a5, a6, l, a7, a8, E, F, ai, aj, ak, al, p, am, n, an int32
	var ao, k, ap, aq, ar, as, at, au, av, a9, G, ba, bb, aw, ax, v int32
	var ay, az, g, h, i, aA, aB, aC, aD, aE, aF, aG, aH, H, bc, aI int32
	var q, aJ int32
	_ = aO
	aK = m.G0
	e = aK - 16
	m.G0 = e
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aL != 0 {
		aJ = 0
		goto t
	}
	if l2 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = 0
	c = m.Env.PyList_New(m, I)
	a = m.M
	if c == I {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if j != 0 {
		goto u
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 117444
	aM = m.G41
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, J+9038, e)
	a = m.M
	v = 0
e:
	ay = v
	az = 0
v:
	g = 0
	h = ay
	i = az
b:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	H = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == H {
		q = H
		goto c
	}
	aI = m.G1
	Fn11692(m)
	a = m.M
	Fn11546(m, aI+35888, 1181, aI+2541)
	a = m.M
	q = H
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11559(m, l0)
	a = m.M
	aJ = q
t:
	m.G0 = e + 16
	return aJ
u:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = m.G14
	if K == aP {
		goto w
	}
	aQ = m.G13
	if K != aQ {
		goto x
	}
w:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L <= 1073741823 {
		goto y
	}
	b = j
	t = 0
	w = 0
k:
	f = w
l:
	if t != 0 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS != aT {
		goto A
	}
	if R <= f {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aU+f<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S < 1073741824 {
		U = S
		z = x
		goto m
	}
	A = x
n:
	B = f + 1
	Z = A
B:
	u = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	if u == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ac = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[191])))
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[192])))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aY, C, aZ)
	a = m.M
	if o == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	d = o
o:
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[193])))
	D = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ah == 0 {
		goto D
	}
	a5 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, D, ag)
	a = m.M
	l = a5
E:
	if l != 0 {
		goto F
	}
	g = d
	h = b
	i = 0
	goto b
x:
	O = 0
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto G
	}
	ay = 0
	az = O
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	N = 0
	b = j
	t = N
	w = N
	goto k
G:
	P = 0
	aR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if Q == P {
		g = P
		h = s
		i = O
		goto b
	}
	b = s
	t = Q
	w = -1
	goto k
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		q = c
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		q = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = c
	goto c
z:
	V = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if V != 0 {
		B = f
		Z = V
		goto B
	}
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto d
	}
	aV = m.G25
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn11570(m, W, aW)
	a = m.M
	if aX == 0 {
		v = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	A = z
	goto n
A:
	if R <= f {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		A = y
		goto n
	}
	U = T
	z = y
	goto m
C:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto H
	}
	a0 = m.G22
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ae, a1)
	a = m.M
	if a2 == 0 {
		v = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	af = Fn11549(m, C)
	a = m.M
	if af == 0 {
		v = b
		goto e
	}
	d = af
	goto o
D:
	a6 = m.Env.PyObject_GetAttr(m, D, ag)
	a = m.M
	l = a6
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G12
	if a7 == a8 {
		goto I
	}
	p = d
	am = -2147483647
	n = 0
	an = e + 12
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	ao = 0
	k = Fn11533(m, p, an, am, ao)
	a = m.M
	if n == ao {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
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
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	av = 0
	if k != 0 {
		goto K
	}
	g = av
	h = b
	i = 0
	goto b
I:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
L:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
M:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	p = E
	am = 2
	n = F
	an = e + 8
	goto J
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(a9 <= G) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
		ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(ba+G<<2))) = k
		f = B
		goto l
	}
	bb = m.Env.PyList_Append(m, c, k)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if bb == 0 {
		f = B
		goto l
	}
	g = av
	h = b
	i = k
	goto b
}
func Fn11765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, e, aL, r, I, c, j, J, aM, aN, aO, K, aP, aQ, L, N int32
	var O, s, P, aR, Q, b, t, w, f, aS, aT, R, aU, x, S, y int32
	var T, U, z, A, V, W, aV, aW, aX, X, Y, B, Z, u, aa, ab int32
	var ac, aY, C, aZ, o, ad, ae, a0, a1, a2, af, d, a3, ag, D, a4 int32
	var ah, a5, a6, l, a7, a8, E, F, ai, aj, ak, al, p, am, n, an int32
	var ao, k, ap, aq, ar, as, at, au, av, a9, G, ba, bb, aw, ax, v int32
	var ay, az, g, h, i, aA, aB, aC, aD, aE, aF, aG, aH, H, bc, aI int32
	var q, aJ int32
	_ = aO
	aK = m.G0
	e = aK - 16
	m.G0 = e
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aL != 0 {
		aJ = 0
		goto t
	}
	if l2 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = 0
	c = m.Env.PyList_New(m, I)
	a = m.M
	if c == I {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if j != 0 {
		goto u
	}
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 117444
	aM = m.G41
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, J+9038, e)
	a = m.M
	v = 0
e:
	ay = v
	az = 0
v:
	g = 0
	h = ay
	i = az
b:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a:
	H = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == H {
		q = H
		goto c
	}
	aI = m.G1
	Fn11692(m)
	a = m.M
	Fn11546(m, aI+35888, 1177, aI+2541)
	a = m.M
	q = H
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11559(m, l0)
	a = m.M
	aJ = q
t:
	m.G0 = e + 16
	return aJ
u:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = m.G14
	if K == aP {
		goto w
	}
	aQ = m.G13
	if K != aQ {
		goto x
	}
w:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L <= 1073741823 {
		goto y
	}
	b = j
	t = 0
	w = 0
k:
	f = w
l:
	if t != 0 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS != aT {
		goto A
	}
	if R <= f {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aU+f<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S < 1073741824 {
		U = S
		z = x
		goto m
	}
	A = x
n:
	B = f + 1
	Z = A
B:
	u = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	if u == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ac = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[191])))
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[192])))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aY, C, aZ)
	a = m.M
	if o == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	d = o
o:
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[193])))
	D = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ah == 0 {
		goto D
	}
	a5 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, D, ag)
	a = m.M
	l = a5
E:
	if l != 0 {
		goto F
	}
	g = d
	h = b
	i = 0
	goto b
x:
	O = 0
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto G
	}
	ay = 0
	az = O
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	N = 0
	b = j
	t = N
	w = N
	goto k
G:
	P = 0
	aR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if Q == P {
		g = P
		h = s
		i = O
		goto b
	}
	b = s
	t = Q
	w = -1
	goto k
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		q = c
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		q = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = c
	goto c
z:
	V = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if V != 0 {
		B = f
		Z = V
		goto B
	}
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto d
	}
	aV = m.G25
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn11570(m, W, aW)
	a = m.M
	if aX == 0 {
		v = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	A = z
	goto n
A:
	if R <= f {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		A = y
		goto n
	}
	U = T
	z = y
	goto m
C:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto H
	}
	a0 = m.G22
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ae, a1)
	a = m.M
	if a2 == 0 {
		v = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	af = Fn11549(m, C)
	a = m.M
	if af == 0 {
		v = b
		goto e
	}
	d = af
	goto o
D:
	a6 = m.Env.PyObject_GetAttr(m, D, ag)
	a = m.M
	l = a6
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G12
	if a7 == a8 {
		goto I
	}
	p = d
	am = -2147483647
	n = 0
	an = e + 12
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	ao = 0
	k = Fn11533(m, p, an, am, ao)
	a = m.M
	if n == ao {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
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
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	av = 0
	if k != 0 {
		goto K
	}
	g = av
	h = b
	i = 0
	goto b
I:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
L:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
M:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	p = E
	am = 2
	n = F
	an = e + 8
	goto J
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(a9 <= G) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
		ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(ba+G<<2))) = k
		f = B
		goto l
	}
	bb = m.Env.PyList_Append(m, c, k)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if bb == 0 {
		f = B
		goto l
	}
	g = av
	h = b
	i = k
	goto b
}
