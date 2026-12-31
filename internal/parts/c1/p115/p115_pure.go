//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p114"
	"unsafe"
)

func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a2, b, a3, E, F, R, G, a4, a5, k, x, a6, a7, a8, y int32
	var S, H, T, a9, I, ba, q, U, z, bb, bc, bd, V, W, X, be int32
	var bf, bg, Y, d, bh, Z, bi, aa, bj, bk, g, A, ab, bl, bm, J int32
	var K, ac, ad, ae, af, p, r, ag, ah, L, c, ai, aj, ak, al, am int32
	var bn, N, bo, s, an, ao, bp, bq, br, ap, h, bs, bt, O, P, aq int32
	var ar, as, at, i, au, e, av, bu, l, aw, f, ax, ay, az, aA, aB int32
	var aC, aD, bv, bw, bx, B, aE, aF, aG, aH, aI, aJ, by, bz, aK, aL int32
	var aM, aN, aO, t, C, aP, aQ, aR, aS, aT, n, o, aU, u, v, aV int32
	var aW, aX, aY, j, D, aZ, a0, a1, w int32
	var bA int64
	_, _ = a8, bd
	Q = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	a3 = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == Q {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 89682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107136
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, z+106516, b)
	a = m.M
b:
	a1 = m.G1
	Fn277(m, a1+89406, 434, a1+2009)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		w = j
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		w = j
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = j
	goto d
m:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if v == 0 {
		j = u
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		j = u
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		j = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = u
	goto c
a:
	aU = m.G1
	Fn277(m, aU+89406, n, aU+2009)
	a = m.M
	u = 0
	v = o
	goto m
e:
	n = 436
	o = 0
	goto a
o:
	j = 0
	goto c
f:
	aT = m.G1
	Fn277(m, aT+89406, 435, aT+2009)
	a = m.M
	goto o
g:
	bh = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aa == 0 {
		goto D
	}
	bj = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	g = bj
E:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto F
	}
	if 1073741823 < A {
		goto p
	}
	ab = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = m.G32
	if bl == bm {
		goto G
	}
	p = 0
	r = g
	ag = b + 68
	ah = -2147483648
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = Fn261(m, r, ag, ah, L)
	a = m.M
	if p == L {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if c == 0 {
		goto f
	}
	am = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[1])))
	N = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[4])))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, N, bo)
	a = m.M
	if s == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		h = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	h = s
r:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = m.G32
	if bs == bt {
		goto J
	}
	i = h
	au = b + 68
	e = 0
	av = -2147483648
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bu = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5])))
	if l == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
M:
	f = m.Env.PyObject_Vectorcall(m, i, au, av, l)
	a = m.M
	if e == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if f == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
N:
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	B = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483645), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if B != 0 {
		goto O
	}
	n = 437
	o = f
	goto a
P:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto Q
	}
	be = m.G20
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, X, bf)
	a = m.M
	if bg == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	Y = Fn278(m, I)
	a = m.M
	if Y == 0 {
		goto f
	}
	d = Y
	goto g
R:
	if k == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	T = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	I = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a9, I, ba)
	a = m.M
	if q == 0 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		d = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
	d = q
	goto g
k:
	if l2 != 1 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	H = y
	goto j
l:
	G = 0
	a4 = m.G1
	a5 = Fn411(m, l3, l1+l2<<2, b+64, G, b+60, l2, E, a4+89682, G)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a5 < G {
		goto R
	}
	if l2 != 0 {
		H = k
		goto j
	}
	if k != 0 {
		H = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 89682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107136
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+106516, b+32)
	a = m.M
	goto b
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
D:
	bk = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	g = bk
	goto E
F:
	if 1073741823 < A {
		goto v
	}
	aR = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aS = m.G1
	Fn277(m, aS+89406, 435, aS+2009)
	a = m.M
	goto o
G:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
U:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
V:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto w
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	p = K
	r = J
	ag = b + 64
	ah = 1
	goto H
I:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto W
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ao, bq)
	a = m.M
	if br == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ap = Fn278(m, N)
	a = m.M
	if ap == 0 {
		goto e
	}
	h = ap
	goto r
J:
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
X:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
Y:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	i = O
	au = b + 64
	e = P
	av = 1
	goto K
L:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	t = 0
	C = 436
	if e == t {
		n = C
		o = t
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		n = C
		o = t
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		n = C
		o = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = C
	o = t
	goto a
O:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
Z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aK = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483647), aJ)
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
	if aK != 0 {
		u = aK
		v = f
		goto m
	}
	n = 438
	o = f
	goto a
}
func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, a9, b, ba, L, N, ac, O, bb, bc, n, y, bd, be, bf, z int32
	var ad, c, s, A, bg, bh, bi, ae, af, bj, P, ag, bk, bl, ah, bm int32
	var B, o, g, ai, bn, bo, aj, ak, al, C, bp, am, Q, d, D, j int32
	var e, bq, br, an, bs, R, ao, S, ap, T, aq, U, ar, as, bt, bu int32
	var bv, at, au, av, aw, ax, E, V, bw, W, ay, bx, by, az, bz, p int32
	var X, u, aA, aB, F, Y, bA, bB, bC, aC, aD, bD, bE, k, aE, aF int32
	var aG, aH, aI, bF, bG, G, H, aJ, aK, aL, Z, t, aM, aN, aO, bH int32
	var bI, q, aP, aQ, bJ, aa, bK, bL, aR, aS, v, w, aT, aU, f, h int32
	var i, aV, aW, aX, aY, aZ, a0, I, J, a1, a2, a3, a4, l, a5, r int32
	var K, a6, a7, a8, x int32
	var bM int64
	_, _ = bf, bi
	ab = 0
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ba = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == ab {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 89682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107136
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+106516, b)
	a = m.M
c:
	a8 = m.G1
	Fn780(m, a8+88946, 289, a8+2244)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		x = r
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		x = r
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		x = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = r
	goto d
a:
	a5 = m.G1
	Fn780(m, a5+88946, l, a5+2244)
	a = m.M
	r = 0
	goto e
C:
	bj = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[9])))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		ah = P
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[9])))
	ah = bl
D:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ah
	B = 0
	o = 292
	g = m.Env.PyList_New(m, B)
	a = m.M
	if g != 0 {
		goto E
	}
	f = 0
	h = B
	i = o
b:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if g == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
		l = i
		goto a
	}
	I = h
	J = i
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		l = J
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		l = J
		goto a
	}
	a3 = I
	a4 = J
G:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	l = a4
	goto a
H:
	if n == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	s = m.Env.PyList_New(m, int32(1))
	a = m.M
	if s != 0 {
		goto C
	}
	l = 291
	goto a
l:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto i
m:
	O = 0
	bb = m.G1
	bc = Fn927(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bb+89682, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc < O {
		goto H
	}
	if l2 != 0 {
		c = n
		goto i
	}
	if n != 0 {
		c = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 89682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107136
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, y+106516, b+32)
	a = m.M
	goto c
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto m
E:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G11
	if ai == bn {
		goto K
	}
	bo = m.G13
	if ai != bo {
		goto L
	}
K:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		Q = aj
		d = c
		D = aj
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	al = 0
	Q = al
	d = c
	D = al
o:
	j = Q
	e = 0
p:
	if D != 0 {
		goto M
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq != br {
		goto N
	}
	if an <= j {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(bs+j<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if ao < 1073741824 {
		T = R
		aq = ao
		goto q
	}
	U = R
r:
	Z = j + 1
	t = U
O:
	if e == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if q != 0 {
		goto Q
	}
	v = t
	w = 0
t:
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		f = d
		h = w
		i = o
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		f = d
		h = w
		i = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = d
	h = w
	i = o
	goto b
L:
	C = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if C == 0 {
		f = 0
		h = B
		i = o
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	if am == 0 {
		f = C
		h = B
		i = o
		goto b
	}
	Q = -1
	d = C
	D = am
	goto o
u:
	v = t
	w = q
	goto t
R:
	bw = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[11])))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		az = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[11])))
	az = by
S:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(bz))) = az
	p = m.Env.PyList_New(m, int32(3))
	a = m.M
	if p != 0 {
		goto T
	}
	f = E
	h = ax
	i = 290
	goto b
U:
	V = 0
	if e == V {
		f = d
		h = V
		i = o
		goto b
	}
	v = e
	w = V
	goto t
f:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = 0
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto R
	}
	f = 0
	h = ax
	i = 293
	goto b
M:
	ar = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ar != 0 {
		Z = j
		t = ar
		goto O
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto f
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn804(m, as, bu)
	a = m.M
	if bv == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
	U = T
	goto r
N:
	if an <= j {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16+j<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		U = S
		goto r
	}
	T = S
	aq = ap
	goto q
T:
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		I = p
		J = 294
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = b + 68
	aB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[12])))
	Y = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[13])))
	if Y != bA {
		goto V
	}
	aC = 24
W:
	aD = *(*int32)(unsafe.Add(a, uint32(F+aC)))
	if aD == 0 {
		goto w
	}
	bD = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, aA, -2147483646, 0)
	a = m.M
	k = bD
X:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aI = 290
	if k == 0 {
		l = aI
		goto a
	}
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[14])))
	G = m.Env.PyUnicode_Join(m, bG, k)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == 0 {
		goto Y
	}
	if 1073741823 < H {
		r = G
		goto e
	}
	aJ = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		r = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = G
	goto e
w:
	bE = m.Env.PyObject_VectorcallDict(m, F, aA, int32(-2147483646), int32(0))
	a = m.M
	k = bE
	goto X
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if bB&8 == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	aC = bC
	goto W
Y:
	if 1073741823 < H {
		l = aI
		goto a
	}
	aK = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	aL = 290
	if aK != 0 {
		l = aL
		goto a
	}
	a3 = k
	a4 = aL
	goto G
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(bJ <= aa) {
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa + 1
		bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(bK+aa<<2))) = q
		j = Z
		e = t
		goto p
	}
	bL = m.Env.PyList_Append(m, g, q)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if bL == 0 {
		j = Z
		e = t
		goto p
	}
	goto u
	goto u
}
func Fn1305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, O, a3, s, P, D, Q, E, R, a4, a5, F, S, G, T int32
	var t, a6, a7, a8, a9, ba, U, H, I, V, bb, W, X, J, i, j int32
	var bc, bd, be, bf, Y, Z, k, c, bg, K, bh, o, aa, ab, bi, bj int32
	var bk, ac, e, bl, ad, bm, ae, bn, bo, f, u, af, bp, bq, L, N int32
	var ag, ah, ai, aj, p, l, ak, al, v, am, an, ao, ap, aq, ar, br int32
	var bs, bt, bu, as, at, au, av, aw, ax, bv, bw, g, ay, az, bx, aA int32
	var by, aB, bz, bA, aC, aD, aE, h, bB, aF, bC, aG, bD, bE, aH, aI int32
	var aJ, aK, aL, aM, aN, w, x, aO, aP, aQ, aR, d, aS, n, y, aT int32
	var aU, z, aV, aW, q, A, bF, bG, bH, B, aX, aY, C, aZ, a0, a1 int32
	var r int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto l
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+106516, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn1193(m, a1+83005, 520, a1+2429)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29060
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, A+106516, b+32)
	a = m.M
	goto d
D:
	q = i + 2
	goto b
E:
	q = i + 3
	goto b
g:
	Z = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[17])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[18])))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, K, bh)
	a = m.M
	if o == 0 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		e = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	e = o
m:
	bl = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[19])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ae == 0 {
		goto G
	}
	bn = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	f = bn
H:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto I
	}
	if 1073741823 < u {
		goto n
	}
	af = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = m.G32
	if bp == bq {
		goto J
	}
	p = f
	l = 0
	ak = b + 68
	al = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	v = Fn1200(m, p, ak, al)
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
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if v != 0 {
		goto L
	}
	d = 521
a:
	aS = m.G1
	Fn1193(m, aS+83005, d, aS+2429)
	a = m.M
	n = 0
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = n
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		r = n
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		r = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = n
	goto f
q:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto M
	}
	H = l2
	I = b + 56 + l2<<2
	V = U
N:
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if bb == 0 {
		q = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto N
	}
	J = W
M:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = J
	j = b + 56 + J<<2
O:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if bc == 0 {
		q = i
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bd != 0 {
		goto P
	}
	q = i + 1
	goto b
A:
	a9 = m.G1
	ba = Fn1234(m, l3, P, b+64, b+56, l2, s, a9+86993)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto q
k:
	if l2 != 2 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto g
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a4 = m.G1
	a5 = Fn1234(m, l3, P, b+64, b+56, l2, s, a4+86993)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
P:
	be = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if be == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bf == 0 {
		goto E
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto O
	}
	goto g
F:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ab, bj)
	a = m.M
	if bk != 0 {
		goto U
	}
	d = 521
	goto a
r:
	ac = Fn1199(m, K)
	a = m.M
	if ac != 0 {
		e = ac
		goto m
	}
	d = 521
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
G:
	bo = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	f = bo
	goto H
s:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d = aQ
	goto a
t:
	if av == 0 {
		goto V
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
W:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if g != 0 {
		goto X
	}
	d = 523
	goto a
I:
	if u <= 1073741823 {
		goto Y
	}
	d = 521
	goto a
J:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	p = L
	l = N
	ak = b + 64
	al = 3
	goto K
L:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	br = m.G26
	if k == br {
		goto x
	}
	bs = m.G14
	if k == bs {
		goto x
	}
	bt = m.G5
	if k != bt {
		goto ab
	}
x:
	bu = m.G26
	av = base.B2i32(k == bu)
	goto t
ab:
	as = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= as {
		av = as
		goto t
	}
	d = 522
	goto a
Y:
	at = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 521
	if at != 0 {
		d = au
		goto a
	}
	aQ = au
	aR = e
	goto s
y:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		d = w
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		d = w
		goto a
	}
	aQ = w
	aR = x
	goto s
c:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		n = aL
		goto p
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	n = aN
	goto p
z:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto c
V:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h != 0 {
		goto ac
	}
	d = 525
	goto a
X:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aB == 0 {
		goto ad
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, g)
	a = m.M
	aC = bz
ae:
	if 0 <= aC {
		goto af
	}
	w = 523
	x = g
	goto y
ad:
	bA = m.Env.PyObject_SetAttr(m, c, aA, g)
	a = m.M
	aC = bA
	goto ae
af:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE == 0 {
		aK = g
		goto z
	}
	goto c
ac:
	bB = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[21])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	if aG == 0 {
		goto ag
	}
	bD = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, h)
	a = m.M
	aH = bD
ah:
	if 0 <= aH {
		goto ai
	}
	w = 525
	x = h
	goto y
ag:
	bE = m.Env.PyObject_SetAttr(m, c, aF, h)
	a = m.M
	aH = bE
	goto ah
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto c
	}
	aK = h
	goto z
}
func Fn1310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, b, ae, bg, z, af, Q, ag, R, ah, bh, bi, S, ai, T, aj int32
	var A, bj, bk, bl, bm, bn, ak, U, V, al, bo, am, an, W, o, p int32
	var bp, bq, br, bs, ao, bt, ap, i, X, bu, aq, bv, bw, d, ar, bx int32
	var by, as, at, au, av, aw, B, bz, ax, bA, Y, C, D, E, ay, F int32
	var c, q, g, h, bB, bC, az, bD, Z, aA, aa, aB, ab, aC, ac, aD int32
	var aE, bE, bF, bG, aF, aG, aH, e, r, aI, aJ, bH, aK, bI, aL, bJ int32
	var bK, j, aM, aN, aO, bL, aP, bM, aQ, bN, bO, f, aR, aS, bP, bQ int32
	var G, aT, ad, aU, aV, aW, aX, aY, H, s, I, J, aZ, a0, k, l int32
	var n, a1, a2, t, u, a3, v, w, a4, a5, K, a6, a7, L, a8, a9 int32
	var x, N, bR, bS, bT, O, ba, bb, P, bc, bd, be, y int32
	var bU int64
	_, _ = bl, bT
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	bU = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto q
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto r
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 96276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29060
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, A+106516, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	be = m.G1
	Fn1193(m, be+96247, 554, be+2429)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 96276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 29060
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, N+106516, b+32)
	a = m.M
	goto b
C:
	x = o + 2
	goto a
D:
	x = o + 3
	goto a
e:
	bt = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[21])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aq == 0 {
		goto E
	}
	bv = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, X, ap)
	a = m.M
	d = bv
F:
	if d != 0 {
		goto G
	}
	t = 0
	u = 556
f:
	a3 = m.G1
	Fn1193(m, a3+96247, u, a3+2429)
	a = m.M
	v = t
	w = 0
H:
	if v == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		y = w
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		y = w
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = w
	goto d
s:
	ak = (2 - l2) & 3
	if ak == 0 {
		W = l2
		goto I
	}
	U = l2
	V = b + 72 + l2<<2
	al = ak
J:
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if bo == 0 {
		x = U
		goto a
	}
	am = U + 1
	an = al + -1
	if an != 0 {
		U = am
		V = V + 4
		al = an
		goto J
	}
	W = am
I:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = W
	p = b + 72 + W<<2
K:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if bp == 0 {
		x = o
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bq != 0 {
		goto L
	}
	x = o + 1
	goto a
z:
	bm = m.G1
	bn = Fn1234(m, l3, af, b+56, b+72, l2, z, bm+96276)
	a = m.M
	if bn < 0 {
		goto b
	}
	goto s
q:
	if l2 != 2 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aj + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto e
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	bh = m.G1
	bi = Fn1234(m, l3, af, b+56, b+72, l2, z, bh+96276)
	a = m.M
	if bi < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto r
L:
	br = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if br == 0 {
		goto C
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bs == 0 {
		goto D
	}
	ao = o + 4
	if ao != 2 {
		o = ao
		p = p + 16
		goto K
	}
	goto e
E:
	bw = m.Env.PyObject_GetAttr(m, X, ap)
	a = m.M
	d = bw
	goto F
G:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G11
	if ar == bx {
		goto Q
	}
	by = m.G13
	if ar != by {
		goto R
	}
Q:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto S
	}
	F = 0
	c = d
	q = 0
m:
	g = 0
	h = F
g:
	if q != 0 {
		goto T
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G11
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB != bC {
		goto U
	}
	if az <= h {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bD+h<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aA < 1073741824 {
		ab = Z
		aC = aA
		goto t
	}
	ac = Z
u:
	e = ac
	r = h + 1
V:
	if g == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bH = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[21])))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aL == 0 {
		goto W
	}
	bJ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	j = bJ
X:
	if j != 0 {
		goto Y
	}
	k = e
	l = c
	n = 557
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		t = k
		u = n
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		t = k
		u = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = k
	u = n
	goto f
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto v
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if I == 0 {
		t = H
		u = J
		goto f
	}
	k = H
	l = I
	n = J
	goto i
w:
	if 1073741823 < Y {
		F = C
		c = D
		q = E
		goto m
	}
	ay = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		F = C
		c = D
		q = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = C
	c = D
	q = E
	goto m
R:
	av = 0
	aw = 556
	B = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if B != 0 {
		goto Z
	}
	H = av
	s = d
	I = 0
	J = aw
	goto o
S:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = 0
	Y = at
	C = au
	D = d
	E = au
	goto w
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	if ax == 0 {
		H = av
		s = d
		I = B
		J = aw
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = bA
	C = -1
	D = B
	E = ax
	goto w
h:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aH + 1
aa:
	v = g
	w = i
	goto H
T:
	aD = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aD != 0 {
		e = aD
		r = h
		goto V
	}
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto h
	}
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = Fn1272(m, aE, bF)
	a = m.M
	if bG != 0 {
		goto ab
	}
	k = g
	l = c
	n = 556
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
	ac = ab
	goto u
U:
	if az <= h {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16+h<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		ac = aa
		goto u
	}
	ab = aa
	aC = aB
	goto t
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
W:
	bK = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	j = bK
	goto X
Y:
	aM = m.Env.PySequence_Contains(m, j, e)
	a = m.M
	if !(0 <= aM) {
		H = e
		s = j
		I = c
		J = 557
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if aM != 1 {
		g = e
		h = r
		goto g
	}
	bL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[21])))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aQ == 0 {
		goto ac
	}
	bN = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	f = bN
ad:
	aR = 558
	if f != 0 {
		goto ae
	}
	k = e
	l = c
	n = aR
	goto i
ac:
	bO = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	f = bO
	goto ad
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	G = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto p
	}
	ad = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		aV = ad
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU
ag:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if G == 0 {
		k = e
		l = c
		n = aR
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		g = e
		h = r
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		g = e
		h = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	g = e
	h = r
	goto g
}
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a8, b, a9, D, E, L, ba, bb, g, x, bc, bd, be, y, N int32
	var c, O, bf, F, bg, p, P, z, bh, bi, bj, Q, R, S, bk, bl int32
	var bm, T, U, e, bn, bo, A, h, V, W, X, Y, Z, bp, aa, G int32
	var ab, bq, ac, i, q, r, ad, ae, af, j, ag, ah, ai, aj, ak, al int32
	var br, am, bs, an, bt, bu, ao, ap, aq, ar, bv, H, bw, s, as, at int32
	var bx, by, bz, au, av, aw, B, ax, ay, az, f, bA, bB, I, J, aA int32
	var aB, aC, aD, t, aE, n, aF, aG, k, aH, aI, aJ, aK, bC, aL, bD int32
	var aM, bE, bF, aN, aO, aP, l, bG, aQ, bH, aR, bI, bJ, aS, aT, aU int32
	var bK, aV, bL, aW, bM, bN, bO, bP, aX, aY, aZ, a0, u, v, a1, a2 int32
	var a3, a4, d, a5, o, C, a6, a7, w int32
	var bQ int64
	_, _ = be, bj
	K = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	a9 = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107136
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, z+106516, b)
	a = m.M
b:
	U = m.G1
	Fn1914(m, U+86332, 54, U+2217)
	a = m.M
	w = 0
c:
	m.G0 = b + 64
	return w
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		w = o
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		w = o
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		w = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = o
	goto c
a:
	a5 = m.G1
	Fn1914(m, a5+86332, d, a5+2217)
	a = m.M
	o = 0
	goto d
e:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G32
	if bn != bo {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
C:
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
D:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	Z = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[29])))
	if aa == 0 {
		goto E
	}
	i = aa
	q = A
	r = h
	ad = b + 56
	ae = 1
F:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
G:
	j = m.Env.PyObject_Vectorcall(m, q, ad, ae, i)
	a = m.M
	if r == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if j != 0 {
		goto H
	}
	d = 57
	goto a
I:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto p
	}
	bk = m.G20
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, S, bl)
	a = m.M
	if bm != 0 {
		goto J
	}
	d = 57
	goto a
K:
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	O = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	F = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[27])))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bf, F, bg)
	a = m.M
	if p == 0 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		e = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	e = p
	goto e
k:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	c = y
	goto g
l:
	ba = m.G1
	bb = Fn2001(m, l3, l1+l2<<2, b+56, b+52, l2, D, ba+86993)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb < 0 {
		goto K
	}
	if l2 != 0 {
		c = g
		goto g
	}
	if g != 0 {
		c = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107136
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, x+106516, b+32)
	a = m.M
	goto b
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto l
p:
	T = Fn1917(m, F)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	d = 57
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
q:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	d = a3
	goto a
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		d = u
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		d = u
		goto a
	}
	a3 = u
	a4 = v
	goto q
i:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = m.G32
	if bA == bB {
		goto N
	}
	t = f
	aE = b + 60
	n = 0
	aF = -2147483648
O:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	k = Fn1906(m, t, aE, aF)
	a = m.M
	if n == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if k != 0 {
		goto P
	}
	d = 59
	goto a
s:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if ax <= 1073741823 {
		goto Q
	}
	d = 57
	goto a
E:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	B = A
	goto s
B:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	ab = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[29])))
	if ac == G {
		B = e
		goto s
	}
	i = ac
	q = e
	r = G
	ad = b + 60
	ae = -2147483648
	goto F
H:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[30])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if an == 0 {
		goto R
	}
	bt = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, j)
	a = m.M
	ao = bt
S:
	if 0 <= ao {
		goto T
	}
	u = 57
	v = j
	goto h
R:
	bu = m.Env.PyObject_SetAttr(m, c, am, j)
	a = m.M
	ao = bu
	goto S
T:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ar = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[31])))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bv, H, bw)
	a = m.M
	if s == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		f = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	f = s
	goto i
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto v
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, at, by)
	a = m.M
	if bz != 0 {
		goto V
	}
	d = 59
	goto a
v:
	au = Fn1917(m, H)
	a = m.M
	if au != 0 {
		f = au
		goto i
	}
	d = 59
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ay
	az = 57
	if ay != 0 {
		d = az
		goto a
	}
	a3 = az
	a4 = B
	goto q
N:
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
W:
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + 1
X:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	t = I
	aE = b + 56
	n = J
	aF = 1
	goto O
P:
	bC = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[32])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	if aM == 0 {
		goto Y
	}
	bE = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, k)
	a = m.M
	aN = bE
Z:
	if 0 <= aN {
		goto aa
	}
	u = 59
	v = k
	goto h
Y:
	bF = m.Env.PyObject_SetAttr(m, c, aL, k)
	a = m.M
	aN = bF
	goto Z
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		d = 61
		goto a
	}
	bG = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[33])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bH)+76))
	if aR == 0 {
		goto ab
	}
	bI = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, l)
	a = m.M
	aS = bI
ac:
	if 0 <= aS {
		goto ad
	}
	u = 61
	v = l
	goto h
ab:
	bJ = m.Env.PyObject_SetAttr(m, c, aQ, l)
	a = m.M
	aS = bJ
	goto ac
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bK = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[34])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if aW == 0 {
		goto ae
	}
	bM = m.G14
	bN = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, bM)
	a = m.M
	aX = bN
af:
	if 0 <= aX {
		goto ag
	}
	d = 63
	goto a
ae:
	bO = m.G14
	bP = m.Env.PyObject_SetAttr(m, c, aV, bO)
	a = m.M
	aX = bP
	goto af
ag:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		o = aY
		goto d
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	o = a0
	goto d
}
func Fn3009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aZ, b, d, a0, E, F, K, a1, a2, i, w, a3, a4, a5, x int32
	var L, y, N, a6, a7, O, z, a8, a9, ba, P, Q, bb, f, R, S int32
	var bc, G, bd, q, T, U, be, bf, bg, V, g, bh, bi, H, I, W int32
	var X, Y, Z, r, p, aa, ab, ac, s, ad, ae, af, ag, ah, bj, bk int32
	var A, ai, aj, ak, al, am, an, j, bl, bm, bn, ao, ap, aq, B, J int32
	var bo, bp, bq, ar, as, br, bs, h, at, au, bt, av, bu, aw, bv, bw int32
	var c, ax, ay, e, bx, az, by, aA, bz, bA, aB, bB, bC, bD, bE, aC int32
	var C, aD, aE, aF, aG, aH, aI, aJ, aK, aL, k, aM, aN, aO, l, n int32
	var aP, aQ, o, aR, t, D, aS, aT, aU, aV, aW, aX, aY, u int32
	var bF int64
	_, _ = a5, ba
	v = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == v {
		u = v
		goto d
	}
	a0 = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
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
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107136
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, z+106516, b)
	a = m.M
b:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aY = m.G1
	Fn2925(m, aY+82935, 99, aY+873)
	a = m.M
	u = v
d:
	m.G0 = b + 80
	return u
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		u = t
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		u = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = t
	goto d
a:
	aR = m.G1
	Fn2925(m, aR+82935, o, aR+873)
	a = m.M
	t = N
	goto g
E:
	if O != 0 {
		goto e
	}
	bb = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[39])))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
F:
	S = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[40])))
	G = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[41])))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bc, G, bd)
	a = m.M
	if q == 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		g = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	g = q
n:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G32
	if bh == bi {
		goto H
	}
	r = g
	p = 0
	aa = b + 68
	ab = -2147483648
I:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	s = Fn2918(m, r, aa, ab)
	a = m.M
	if p == ac {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s != 0 {
		goto J
	}
	l = 103
	n = f
f:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		o = l
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
	goto a
K:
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
j:
	N = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[36])))
	O = m.Env.PyDict_Contains(m, d, a7)
	a = m.M
	if N <= O {
		goto E
	}
	o = 102
	goto a
k:
	if l2 != 1 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = x
	goto j
l:
	a1 = m.G1
	a2 = Fn3010(m, l3, l1+l2<<2, b+64, d, b+60, l2, E, a1+86993, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 < 0 {
		goto K
	}
	if l2 != 0 {
		y = i
		goto j
	}
	if i != 0 {
		y = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107136
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+106516, b+32)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
p:
	o = 104
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto N
	}
	bl = m.G1
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+52915)
	a = m.M
	goto p
G:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto q
	}
	be = m.G20
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, U, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	l = 103
	n = f
	goto f
q:
	V = Fn2928(m, G)
	a = m.M
	if V != 0 {
		g = V
		goto n
	}
	l = 103
	n = f
	goto f
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	r = H
	p = I
	aa = b + 64
	ab = 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	ah = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	A = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483644), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if A == 0 {
		o = 103
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
N:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = b + 68
	aq = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[37])))
	J = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[38])))
	if J != bo {
		goto S
	}
	ar = 24
T:
	as = *(*int32)(unsafe.Add(a, uint32(B+ar)))
	if as == 0 {
		goto u
	}
	br = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, ap, -2147483646, 0)
	a = m.M
	h = br
U:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if h == 0 {
		goto p
	}
	bt = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[43])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aw == 0 {
		goto V
	}
	bv = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	c = bv
W:
	if c == 0 {
		k = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e != 0 {
		goto X
	}
	l = 104
	n = c
	goto f
u:
	bs = m.Env.PyObject_VectorcallDict(m, B, ap, int32(-2147483646), int32(0))
	a = m.M
	h = bs
	goto U
S:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bp&8 == 0 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ar = bq
	goto T
V:
	bw = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	c = bw
	goto W
c:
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
	aO = 104
	if c == 0 {
		o = aO
		goto a
	}
	l = aO
	n = c
	goto f
X:
	bx = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[44])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(by)+64))
	if aA == 0 {
		goto Y
	}
	bz = m.G1
	bA = m.Env.Py_EnterRecursiveCall(m, bz+14034)
	a = m.M
	if bA != 0 {
		k = e
		goto c
	}
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		C = aB
		goto y
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB != 0 {
		k = e
		goto c
	}
	bC = m.G1
	bD = m.G24
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+53068)
	a = m.M
	k = e
	goto c
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		t = aJ
		goto g
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	t = aL
	goto g
Y:
	aC = m.Env.PyObject_Call(m, c, az, e)
	a = m.M
	if aC == 0 {
		k = e
		goto c
	}
	C = aC
	goto y
}
func Fn3356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, U, a7, y, V, G, W, H, X, a8, a9, I, Y, J, Z int32
	var z, ba, bb, bc, bd, be, aa, K, L, ab, bf, ac, ad, N, j, k int32
	var bg, bh, bi, bj, ae, bk, p, O, af, ag, bl, P, bm, q, ah, ai int32
	var bn, bo, bp, aj, c, ak, bq, Q, br, r, al, am, bs, bt, bu, an int32
	var d, bv, bw, R, S, ao, ap, aq, ar, s, as, l, at, e, au, av int32
	var aw, ax, bx, by, A, f, ay, az, aA, aB, bz, aC, T, bA, aD, g int32
	var aE, t, aF, u, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var v, n, o, aS, aT, aU, aV, h, aW, i, B, aX, aY, C, aZ, a0 int32
	var w, D, bB, bC, bD, E, a1, a2, F, a3, a4, a5, x int32
	var bE int64
	_, _ = bc, bD
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	bE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto n
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 11850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 29060
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, z+106516, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	a5 = m.G1
	Fn3230(m, a5+11830, 53, a5+1058)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 11850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29060
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, D+106516, b+32)
	a = m.M
	goto c
E:
	w = j + 2
	goto b
F:
	w = j + 3
	goto b
f:
	bk = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bk != O {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		i = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	i = p
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		x = i
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		x = i
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		x = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = i
	goto e
p:
	aa = (2 - l2) & 3
	if aa == 0 {
		N = l2
		goto H
	}
	K = l2
	L = b + 56 + l2<<2
	ab = aa
I:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if bf == 0 {
		w = K
		goto b
	}
	ac = K + 1
	ad = ab + -1
	if ad != 0 {
		K = ac
		L = L + 4
		ab = ad
		goto I
	}
	N = ac
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 56 + N<<2
J:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if bg == 0 {
		w = j
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bh != 0 {
		goto K
	}
	w = j + 1
	goto b
B:
	bd = m.G1
	be = Fn3343(m, l3, V, b+64, b+56, l2, y, bd+11850)
	a = m.M
	if be < 0 {
		goto c
	}
	goto p
n:
	if l2 != 2 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	a8 = m.G1
	a9 = Fn3343(m, l3, V, b+64, b+56, l2, y, a8+11850)
	a = m.M
	if a9 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto o
K:
	bi = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bi == 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bj == 0 {
		goto F
	}
	ae = j + 4
	if ae != 2 {
		j = ae
		k = k + 16
		goto J
	}
	goto f
G:
	ag = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[47])))
	P = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[48])))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bl, P, bm)
	a = m.M
	if q == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		c = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ah + 1
	c = q
q:
	ak = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[47])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[49])))
	br = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, Q, br)
	a = m.M
	if r == 0 {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		d = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	d = r
r:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G32
	if bv == bw {
		goto R
	}
	s = d
	as = b + 68
	l = 0
	at = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	e = Fn3260(m, s, as, at)
	a = m.M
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
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if e == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G32
	if bx != by {
		goto T
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
U:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
V:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bz = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[50])))
	if aC == 0 {
		goto W
	}
	g = aC
	aE = b + 64
	t = A
	aF = 2
	u = f
X:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
Y:
	aH = m.Env.PyObject_Vectorcall(m, t, aE, aF, g)
	a = m.M
	if u == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if aH != 0 {
		i = aH
		goto h
	}
	h = 56
a:
	aW = m.G1
	Fn3230(m, aW+11830, h, aW+1058)
	a = m.M
	i = 0
	goto h
P:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto x
	}
	bn = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ai, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	h = 56
	goto a
x:
	aj = Fn3233(m, P)
	a = m.M
	if aj != 0 {
		c = aj
		goto q
	}
	h = 56
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
m:
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if o == 0 {
		h = n
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		h = n
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = n
	goto a
k:
	v = c
	n = 57
	o = 0
	goto m
Q:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto aa
	}
	bs = m.G20
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, am, bt)
	a = m.M
	if bu == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	an = Fn3233(m, Q)
	a = m.M
	if an == 0 {
		goto k
	}
	d = an
	goto r
R:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ac:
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
	s = R
	as = b + 64
	l = S
	at = 2
	goto S
ad:
	v = c
	n = 56
	o = e
	goto m
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	v = A
	n = 56
	o = e
	goto m
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bA = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[50])))
	if aD == T {
		goto ad
	}
	g = aD
	aE = b + 68
	t = c
	aF = -2147483647
	u = T
	goto X
}
func Fn3383(m *base.Module) int32 {
	a := m.M
	var ag, b, B, c, p, ah, ai, aj, ak, al, C, q, am, an, ao, ap int32
	var aq, D, r, ar, as, at, au, av, E, s, aw, ax, ay, az, aA, F int32
	var t, aB, aC, aD, aE, aF, G, l, aG, aH, aI, aJ, aK, aL, H, u int32
	var aM, aN, aO, aP, aQ, I, h, aR, aS, aT, aU, aV, aW, aX, J, v int32
	var aY, aZ, a0, a1, a2, K, w, a3, a4, a5, a6, a7, L, i, a8, a9 int32
	var N, ba, bb, bc, bd, O, x, be, bf, bg, bh, bi, P, d, bj, bk int32
	var bl, bm, Q, bn, bo, bp, bq, R, j, br, bs, bt, bu, bv, bw, bx int32
	var S, k, by, bz, bA, bB, bC, bD, bE, T, e, bF, bG, bH, bI, U int32
	var bJ, bK, bL, bM, V, f, bN, bO, bP, bQ, W, bR, bS, bT, bU, X int32
	var n, bV, bW, bX, bY, bZ, b0, Y, o, b1, b2, b3, b4, b5, b6, Z int32
	var g, b7, b8, b9, ca, cb, cc, cd, ce, aa, ab, ac, z, ad, A, ae int32
	var af, y int32
	ag = m.G0
	b = ag - 112
	m.G0 = b
	B = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		y = B
		goto b
	}
	p = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	C = Fn3397(m, b+76, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56]))) = C
	if C == 0 {
		goto a
	}
	q = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	D = Fn3397(m, b+72, b+80, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	E = Fn3397(m, b+68, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64]))) = E
	if E == 0 {
		goto a
	}
	s = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	F = Fn3397(m, b+64, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67]))) = F
	if F == 0 {
		goto a
	}
	t = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69])))
	G = Fn3397(m, b+60, b+80, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70]))) = G
	if G == 0 {
		goto a
	}
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	H = Fn3397(m, b+56, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76]))) = H
	if H == 0 {
		goto a
	}
	u = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	I = Fn3397(m, b+52, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	J = Fn3397(m, b+48, b+80, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = J
	if J == 0 {
		goto a
	}
	v = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	K = Fn3397(m, b+44, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91]))) = K
	if K == 0 {
		goto a
	}
	w = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	L = Fn3397(m, b+40, b+80, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95]))) = L
	if L == 0 {
		goto a
	}
	i = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	O = Fn3397(m, b+36, b+80, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99]))) = O
	if O == 0 {
		goto a
	}
	x = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[53])))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	bi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	P = Fn3397(m, b+32, b+80, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[103]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	R = Fn3397(m, b+28, b+80, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	S = Fn3397(m, b+24, b+80, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))) = S
	if S == 0 {
		goto a
	}
	k = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	T = Fn3397(m, b+20, b+80, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	V = Fn3397(m, b+16, b+80, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	X = Fn3397(m, b+12, b+80, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	Y = Fn3397(m, b+8, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	Z = Fn3397(m, b+4, b+80, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	aa = Fn3397(m, b, b+80, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		y = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	z = 0
	if ac == z {
		af = z
		goto c
	}
	y = z
b:
	m.G0 = b + 112
	return y
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		y = B
		goto b
	}
	A = -1
	ae = ad + A
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		y = A
		goto b
	}
	af = A
	goto c
}
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a6, b, a7, H, I, X, a8, a9, j, y, ba, bb, bc, z, Y int32
	var J, Z, bd, K, be, u, aa, A, bf, bg, bh, ab, ac, ad, bi, bj int32
	var bk, ae, af, g, bl, ag, bm, ah, bn, bo, d, ai, aj, e, ak, v int32
	var al, bp, bq, br, L, bs, bt, bu, p, bv, bw, bx, am, an, q, by int32
	var bz, bA, N, O, ao, ap, aq, ar, w, as, r, at, bB, bC, au, c int32
	var av, aw, ax, ay, az, aA, P, aB, Q, bD, bE, k, aC, bF, bG, l int32
	var aD, aE, aF, aG, aH, aI, R, S, h, B, aJ, aK, bH, bI, bJ, bK int32
	var aL, aM, aN, T, U, aO, aP, aQ, aR, f, aS, aT, bL, V, C, aU int32
	var aV, aW, s, n, t, aX, aY, D, E, aZ, a0, o, F, a1, a2, a3 int32
	var i, G, a4, a5, x int32
	var bM int64
	_, _ = bc, bh
	W = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	a7 = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == W {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 39184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107136
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, A+106516, b)
	a = m.M
b:
	af = m.G1
	Fn3552(m, af+39165, 409, af+3459)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = i
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		x = i
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		x = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = i
	goto e
f:
	if o == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	a3 = m.G1
	Fn3552(m, a3+39165, F, a3+3459)
	a = m.M
	i = 0
	goto c
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		o = D
		F = E
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		o = D
		F = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = D
	F = E
	goto f
d:
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if d == 0 {
		o = s
		F = t
		goto f
	}
	D = s
	E = t
	goto m
o:
	s = 0
	n = aV
	t = aW
	goto d
p:
	if 1073741823 < V {
		i = C
		goto c
	}
	aU = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		i = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = C
	goto c
D:
	aT = m.G1
	Fn3552(m, aT+39165, 413, aT+3459)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	V = bL
	C = aK
	goto p
a:
	aS = m.G1
	Fn3552(m, aS+39165, f, aS+3459)
	a = m.M
	i = 0
	goto c
h:
	bl = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[143])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ah == 0 {
		goto E
	}
	bn = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	d = bn
F:
	if d != 0 {
		goto G
	}
	aV = g
	aW = 410
	goto o
H:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto q
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ad, bj)
	a = m.M
	if bk != 0 {
		goto I
	}
	f = 410
	goto a
J:
	if j == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	Z = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[141])))
	K = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[142])))
	be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bd, K, be)
	a = m.M
	if u == 0 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aa {
		g = u
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
	g = u
	goto h
k:
	if l2 != 1 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	J = z
	goto i
l:
	a8 = m.G1
	a9 = Fn3650(m, l3, l1+l2<<2, b+64, b+60, l2, H, a8+39184)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 < 0 {
		goto J
	}
	if l2 != 0 {
		J = j
		goto i
	}
	if j != 0 {
		J = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107136
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+106516, b+32)
	a = m.M
	goto b
B:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto l
q:
	ae = Fn3555(m, K)
	a = m.M
	if ae != 0 {
		g = ae
		goto h
	}
	f = 410
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
E:
	bo = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	d = bo
	goto F
G:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		D = 0
		E = 411
		goto m
	}
	ak = 0
	v = 411
	al = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[144])))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[145])))
	br = m.Env.PyDict_SetItem(m, e, bp, bq)
	a = m.M
	if br < ak {
		s = ak
		n = e
		t = v
		goto d
	}
	L = 0
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[146])))
	bu = m.Env.PyDict_SetItem(m, e, bt, J)
	a = m.M
	if bu < L {
		s = L
		n = e
		t = v
		goto d
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		s = L
		n = e
		t = v
		goto d
	}
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[147])))
	bx = m.Env.PyDict_SetItem(m, e, bw, p)
	a = m.M
	if !(0 <= bx) {
		s = p
		n = e
		t = v
		goto d
	}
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
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		aV = e
		aW = v
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(by))) = e
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G32
	if bz == bA {
		goto M
	}
	w = d
	as = b + 68
	r = 0
	at = -2147483646
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	au = 0
	c = Fn3548(m, w, as, at, au)
	a = m.M
	if r == au {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if c != 0 {
		goto O
	}
	f = 410
	goto a
M:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
P:
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	w = N
	as = b + 64
	r = O
	at = 3
	goto N
O:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		Q = P
		goto R
	}
	aB = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	Q = aB
R:
	bD = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bE = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[149])))
	if k == 0 {
		goto S
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
T:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[150])))
	l = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), k)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	R = 412
	if l == 0 {
		f = R
		goto a
	}
	S = 0
	h = Fn3651(m, l, S, S)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == S {
		goto U
	}
	if 1073741823 < B {
		goto z
	}
	aJ = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aK = 0
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[147])))
	bJ = m.G5
	bK = m.Env.PyObject_SetItem(m, h, bI, bJ)
	a = m.M
	if bK < aK {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if aL <= 1073741823 {
		goto V
	}
	i = h
	goto c
A:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	f = 412
	goto a
S:
	T = 412
	if 1073741823 < Q {
		f = T
		goto a
	}
	U = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		aP = U
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		f = T
		goto a
	}
	aP = aO
W:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		f = T
		goto a
	}
	aR = c
	goto A
U:
	if 1073741823 < B {
		f = R
		goto a
	}
	aN = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN == 0 {
		aR = l
		goto A
	}
	f = R
	goto a
V:
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	V = aM
	C = h
	goto p
}
func Fn4002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, bb, b, n, bc, bd, U, be, bf, bg, bh, V, E, bi, W, bj int32
	var bk, f, r, bl, X, bm, Y, bn, bo, h, w, Z, bp, aa, bq, ab int32
	var br, bs, ac, bt, bu, bv, bw, ad, ae, g, af, ag, ah, ai, bx, by int32
	var aj, ak, F, al, am, an, bz, x, ao, bA, bB, bC, bD, ap, bE, aq int32
	var bF, bG, o, bH, ar, as, at, au, av, bI, G, bJ, s, aw, ax, bK int32
	var bL, bM, ay, az, d, bN, y, aA, bO, bP, bQ, bR, aB, bS, aC, bT int32
	var bU, e, H, I, bV, aD, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, z, aE, aF, b7, b8, p, J, aG, aH, aI, b9, ca, K, L, aJ int32
	var aK, aL, aM, aN, aO, i, q, cb, cc, t, aP, cd, aQ, aR, aS, aT int32
	var aU, aV, N, aW, aX, aY, aZ, a0, O, P, A, Q, a1, a2, j, k int32
	var l, a3, a4, u, v, B, C, a5, a6, c, D, a7, a8, R, ce, a9 int32
	var S, ba int32
	_, _ = bC, bQ
	T = 0
	bb = m.G0
	b = bb - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bc != 0 {
		ba = T
		goto x
	}
	bd = m.G5
	if l2 == bd {
		goto y
	}
	U = 1198
	if l2 == 0 {
		c = U
		goto a
	}
	be = m.G1
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+68209)
	a = m.M
	c = U
a:
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if D == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
d:
	R = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ce == R {
		S = R
		goto i
	}
	a9 = m.G1
	Fn3992(m)
	a = m.M
	Fn3811(m, a9+52889, c, a9+1634)
	a = m.M
	S = R
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3822(m, l0)
	a = m.M
	ba = S
x:
	m.G0 = b + 48
	return ba
y:
	bh = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[151])))
	E = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if W == 0 {
		goto z
	}
	bj = m.T0[W].(func(*base.Module, int32, int32) int32)(m, E, V)
	a = m.M
	f = bj
A:
	r = 1199
	if f == 0 {
		c = r
		goto a
	}
	bl = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[152])))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if Y == 0 {
		goto B
	}
	bn = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	h = bn
C:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto D
	}
	if 1073741823 < w {
		goto j
	}
	Z = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	bp = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[153])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bq)+64))
	if ab == 0 {
		goto E
	}
	br = m.G1
	bs = m.Env.Py_EnterRecursiveCall(m, br+14034)
	a = m.M
	if bs != 0 {
		goto e
	}
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, h, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ac != 0 {
		g = ac
		goto k
	}
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		goto e
	}
	bu = m.G1
	bv = m.G24
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+53068)
	a = m.M
e:
	B = h
	C = 1199
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = C
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	goto a
z:
	bk = m.Env.PyObject_GetAttr(m, E, V)
	a = m.M
	f = bk
	goto A
B:
	bo = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	h = bo
	goto C
c:
	if u != 0 {
		B = u
		C = v
		goto F
	}
	c = v
	goto a
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		u = j
		v = k
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		u = j
		v = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = j
	v = k
	goto c
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if Q == 0 {
		u = O
		v = P
		goto c
	}
	j = O
	k = P
	l = Q
	goto b
f:
	bN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if y != 0 {
		goto G
	}
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 59317
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aA+67619, b+16)
	a = m.M
	j = 0
	k = 1202
	l = d
	goto b
D:
	if 1073741823 < w {
		c = r
		goto a
	}
	az = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = r
	goto a
k:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
H:
	ai = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aj = m.Env.PyObject_VectorcallMethod(m, by, b+32, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto g
	}
	F = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		am = F
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto g
	}
	am = al
I:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if aj == 0 {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if x != 0 {
		goto J
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 59317
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, ao+67619, b)
	a = m.M
	c = 1200
	goto a
E:
	ad = 0
	ae = m.Env.PyObject_Call(m, h, aa, ad)
	a = m.M
	if ae == ad {
		goto e
	}
	g = ae
	goto k
J:
	bD = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[156])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aq == 0 {
		goto K
	}
	bF = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, x, ap)
	a = m.M
	o = bF
L:
	if o != 0 {
		goto M
	}
	c = 1200
	goto a
K:
	bG = m.Env.PyObject_GetAttr(m, x, ap)
	a = m.M
	o = bG
	goto L
M:
	bH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ar = Fn3997(m, bH, o)
	a = m.M
	if ar == 0 {
		as = 0
		O = as
		P = 1200
		A = o
		Q = as
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	av = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[157])))
	G = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[158])))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bI, G, bJ)
	a = m.M
	if s == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		d = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	d = s
	goto f
N:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto p
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ax, bL)
	a = m.M
	if bM != 0 {
		goto O
	}
	c = 1201
	goto a
p:
	ay = Fn3814(m, G)
	a = m.M
	if ay != 0 {
		d = ay
		goto f
	}
	c = 1201
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
G:
	bR = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[159])))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aC == 0 {
		goto P
	}
	bT = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, y, aB)
	a = m.M
	e = bT
Q:
	H = 1202
	if e != 0 {
		goto R
	}
	j = 0
	k = H
	l = d
	goto b
P:
	bU = m.Env.PyObject_GetAttr(m, y, aB)
	a = m.M
	e = bU
	goto Q
R:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bV = m.G33
	if I != bV {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
U:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[160])))
	p = Fn3998(m, b+44, b8)
	a = m.M
	if p != 0 {
		goto V
	}
	j = 0
	k = H
	l = d
	goto b
S:
	bW = m.G27
	if I != bW {
		goto W
	}
	bX = m.G27
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = bZ
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if z == 0 {
		j = e
		k = H
		l = d
		goto b
	}
	goto U
W:
	b0 = m.G25
	if I == b0 {
		b1 = m.G25
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		z = b3
		goto r
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[161])))
	b6 = m.Env.PyObject_Format(m, e, b5)
	a = m.M
	z = b6
	goto r
V:
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G32
	if b9 == ca {
		goto X
	}
	aN = b + 36
	aO = -2147483648
	i = aI
	q = d
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	cb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb
	cc = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	if t == 0 {
		goto Z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		aQ = t
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = cd
aa:
	aR = m.Env.PyObject_Vectorcall(m, q, aN, aO, aQ)
	a = m.M
	if i == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if aR != 0 {
		S = aR
		goto i
	}
	c = 1201
	goto a
X:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aJ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ + 1
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aN = b + 32
	aO = 1
	i = L
	q = K
	goto Y
Z:
	a0 = 1201
	if i == 0 {
		j = p
		k = a0
		l = q
		goto b
	}
	O = p
	P = a0
	A = i
	Q = q
	goto l
}
func Fn5048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bu, c, bv, v, l, Z, bw, bx, by, aa, bz, bA, ab, ac, E, bB int32
	var ad, b, L, ae, af, h, bC, bD, ag, bE, N, ah, O, ai, P, aj int32
	var Q, ak, al, bF, bG, bH, am, an, ao, ap, aq, ar, R, F, as, at int32
	var au, bI, S, bJ, w, av, aw, bK, bL, bM, ax, f, bN, bO, T, U int32
	var ay, az, aA, aB, x, aC, n, aD, bP, aE, e, aF, aG, aH, aI, i int32
	var o, bQ, bR, bS, bT, aJ, aK, aL, aM, aN, aO, bU, V, bV, y, aP int32
	var aQ, bW, bX, bY, aR, d, bZ, aS, W, b0, aT, b1, b2, g, b3, aU int32
	var b4, aV, b5, b6, p, aW, aX, b7, b8, X, Y, aY, aZ, a0, a1, z int32
	var q, a2, a3, a4, r, a5, a6, a7, a8, a9, ba, bb, b9, ca, bc, bd int32
	var be, cb, bf, cc, bg, cd, bh, ce, cf, bi, s, t, u, G, H, I int32
	var J, A, B, C, K, D, bj, bk, bl, bm, bn, bo, bp, bq, j, cg int32
	var br, bs, k, bt int32
	_ = by
	bu = m.G0
	c = bu - 16
	m.G0 = c
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bv != 0 {
		bt = 0
		goto C
	}
	if l2 != 0 {
		goto D
	}
	j = 1497
a:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg != 0 {
		goto E
	}
	k = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	bt = k
C:
	m.G0 = c + 16
	return bt
D:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if l == 0 {
		Z = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = Z + 98326
		bw = m.G43
		bx = *(*int32)(unsafe.Add(a, uint32(bw)))
		by = m.Env.PyErr_Format(m, bx, Z+10539, c)
		a = m.M
		j = 1498
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bz = m.G11
	if aa == bz {
		goto F
	}
	bA = m.G13
	if aa != bA {
		goto G
	}
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		ac = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ab + 1
	ac = 0
H:
	b = l
	L = ac
	ae = 0
I:
	af = c + 12
	h = ae
k:
	if L != 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bC != bD {
		goto K
	}
	if ag <= h {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bE+h<<2)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if ah < 1073741824 {
		P = N
		aj = ah
		goto l
	}
	Q = N
m:
	ar = Q
	R = h + 1
L:
	F = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ar
	if F == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	au = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[163])))
	S = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[164])))
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bI, S, bJ)
	a = m.M
	if w == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		f = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
	f = w
n:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = m.G32
	if bN == bO {
		goto N
	}
	x = f
	aC = -2147483647
	n = 0
	aD = af
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	bP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	aE = 0
	e = Fn4655(m, x, aD, aC, aE)
	a = m.M
	if n == aE {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	i = 1497
	o = 0
	if e == o {
		s = i
		t = b
		u = o
		goto c
	}
	bQ = m.G26
	if e == bQ {
		goto p
	}
	bR = m.G14
	if e == bR {
		goto p
	}
	bS = m.G5
	if e != bS {
		goto P
	}
p:
	bT = m.G26
	aL = base.B2i32(e == bT)
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if aL == 0 {
		h = R
		goto k
	}
	aO = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[163])))
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[165])))
	bV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bU, V, bV)
	a = m.M
	if y == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		d = y
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	d = y
r:
	bZ = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[166])))
	W = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aT == 0 {
		goto S
	}
	b1 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, W, aS)
	a = m.M
	g = b1
T:
	if g == 0 {
		G = d
		H = i
		I = b
		J = o
		goto g
	}
	b3 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[167])))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aV == 0 {
		goto U
	}
	b5 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, g, aU)
	a = m.M
	p = b5
V:
	if p == 0 {
		A = d
		B = g
		C = i
		K = b
		D = o
		goto W
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b8 = m.G32
	if b7 == b8 {
		goto X
	}
	z = d
	q = 0
	a2 = -2147483647
	a3 = af
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	a4 = 0
	r = Fn4655(m, z, a3, a2, a4)
	a = m.M
	if q == a4 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if r != 0 {
		goto Z
	}
	s = i
	t = b
	u = 0
c:
	G = 0
	H = s
	I = t
	J = u
g:
	A = G
	B = 0
	C = H
	K = I
	D = J
W:
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		goto v
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if D == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if A == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if B == 0 {
		j = C
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		j = C
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		j = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = C
	goto a
w:
	s = 1498
	t = bi
	u = 0
	goto c
G:
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if E == 0 {
		j = 1498
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	if ad == 0 {
		bi = E
		goto w
	}
	b = E
	L = ad
	ae = -1
	goto I
x:
	s = 1497
	t = b
	u = 0
	goto c
aa:
	cb = m.G26
	bf = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < bf {
		goto ab
	}
	cc = m.G26
	*(*int32)(unsafe.Add(a, uint32(cc))) = bf + 1
ab:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = m.G26
	if 1073741823 < bg {
		k = cd
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	ce = m.G26
	if bh != 0 {
		k = ce
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	cf = m.G26
	k = cf
	goto b
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto y
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		k = ao
		goto b
	}
	aq = m.G14
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	k = aq
	goto b
J:
	ak = m.T0[L].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ak != 0 {
		ar = ak
		R = h
		goto L
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto d
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn4694(m, al, bG)
	a = m.M
	if bH == 0 {
		bi = b
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
	Q = P
	goto m
K:
	if ag <= h {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		Q = O
		goto m
	}
	P = O
	aj = ai
	goto l
M:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, aw, bL)
	a = m.M
	if bM == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ax = Fn4666(m, S)
	a = m.M
	if ax == 0 {
		goto x
	}
	f = ax
	goto n
N:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto z
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	x = T
	aC = 2
	n = U
	aD = c + 8
	goto O
P:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto Q
	}
	G = aJ
	H = i
	I = b
	J = e
	goto g
R:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto af
	}
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aQ, bX)
	a = m.M
	if bY == 0 {
		s = i
		t = b
		u = o
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aR = Fn4666(m, V)
	a = m.M
	if aR == 0 {
		s = i
		t = b
		u = o
		goto c
	}
	d = aR
	goto r
S:
	b2 = m.Env.PyObject_GetAttr(m, W, aS)
	a = m.M
	g = b2
	goto T
U:
	b6 = m.Env.PyObject_GetAttr(m, g, aU)
	a = m.M
	p = b6
	goto V
X:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY + 1
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aZ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ + 1
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	z = X
	q = Y
	a2 = 2
	a3 = c + 8
	goto Y
Z:
	bb = 0
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	bc = m.Env.PySequence_Contains(m, r, ca)
	a = m.M
	if bc < bb {
		G = bb
		H = i
		I = b
		J = r
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if bc != 1 {
		h = R
		goto k
	}
	goto aa
E:
	br = 0
	Fn4949(m, br)
	a = m.M
	bs = m.G1
	Fn4659(m, bs+37159, j, bs+1823)
	a = m.M
	k = br
	goto b
}
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, b, S, a7, N, x, a8, a9, c, f, T, U, ba, bb, bc, bd int32
	var be, V, W, O, bf, bg, bh, bi, d, bj, X, bk, Y, bl, bm, l int32
	var bn, bo, bp, Z, aa, ab, ac, bq, br, bs, bt, ad, ae, y, bu, bv int32
	var bw, af, ag, bx, ah, by, ai, bz, bA, h, bB, aj, bC, ak, bD, bE int32
	var q, al, am, e, bF, bG, bH, bI, bJ, an, bK, ao, bL, bM, i, bN int32
	var ap, bO, aq, bP, bQ, g, ar, as, bR, bS, bT, bU, at, au, av, aw int32
	var bV, ax, bW, ay, bX, bY, j, bZ, az, b0, aA, b1, b2, n, aB, aC int32
	var aD, b3, b4, b5, aE, aF, aG, aH, z, aI, aJ, aK, A, B, C, r int32
	var D, aL, aM, E, F, G, H, aN, aO, s, t, I, aP, aQ, u, v int32
	var aR, P, aS, b6, Q, aT, aU, R, aV, o, p, aW, aX, aY, k, J int32
	var aZ, a0, K, a1, a2, L, a3, a4, a5, w int32
	var b7 int64
	_, _, _ = be, bi, bw
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	b7 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	x = 0
	a8 = m.G1
	a9 = Fn6687(m, l3, l1+l2<<2, b+56, x, b+72, x, N, a8+23264, x)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 < x {
		goto D
	}
	if c != 0 {
		goto E
	}
	T = b + 56
F:
	U = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(T)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 23264
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, U+96628, b+48)
	a = m.M
D:
	if c == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	a5 = m.G1
	Fn6255(m, a5+23248, 417, a5+2714)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		w = k
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a1 {
		w = k
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a2
	if a2 != 0 {
		w = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = k
	goto d
G:
	aY = m.G1
	Fn6255(m, aY+23248, 421, aY+2714)
	a = m.M
	k = 0
	goto b
j:
	if o == 0 {
		k = p
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		k = p
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		k = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = p
	goto b
n:
	if 1073741823 < R {
		goto o
	}
	aV = R + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	o = aU
	p = aT
	goto j
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = P
	aT = 0
	aU = aS
	R = b6
	goto n
c:
	aR = m.G1
	Fn6255(m, aR+23248, v, aR+2714)
	a = m.M
	P = d
	aS = u
	goto p
q:
	u = aQ
	v = 426
	goto c
e:
	aP = m.G1
	Fn6255(m, aP+23248, I, aP+2714)
	a = m.M
	if s == 0 {
		goto H
	}
	P = s
	aS = t
	goto p
r:
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		s = E
		t = F
		I = H
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		s = E
		t = F
		I = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	s = E
	t = F
	I = H
	goto e
k:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if C == 0 {
		s = A
		t = B
		I = D
		goto e
	}
	E = A
	F = B
	G = C
	H = D
	goto r
t:
	if af == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		e = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	e = c
f:
	bF = m.G5
	if e == bF {
		goto u
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[170])))
	bI = m.Env.PyDict_SetItem(m, d, bH, e)
	a = m.M
	if 0 <= bI {
		goto u
	}
	u = e
	v = 429
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 23264
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 29060
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, y+106516, b+16)
	a = m.M
	goto a
J:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto G
	}
	bj = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[171])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if Y == 0 {
		goto K
	}
	bl = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	l = bl
L:
	if l != 0 {
		goto M
	}
	Z = 0
N:
	aa = 0
	A = aa
	B = aa
	C = Z
	r = d
	D = 421
	goto k
l:
	if l2 != 0 {
		goto m
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 23264
	bf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, O+96628, b)
	a = m.M
	goto a
E:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f != 0 {
		goto J
	}
	T = b + 56 | 4
	goto F
K:
	bm = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	l = bm
	goto L
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	bq = m.G26
	if c == bq {
		goto w
	}
	br = m.G14
	if c == br {
		goto w
	}
	bs = m.G5
	if c != bs {
		goto P
	}
w:
	bt = m.G26
	af = base.B2i32(c == bt)
	goto t
M:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[172])))
	bp = m.Env.PyDict_SetItem(m, d, bo, l)
	a = m.M
	if 0 <= bp {
		goto O
	}
	Z = l
	goto N
P:
	ad = 0
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ad <= ae {
		af = ae
		goto t
	}
	aQ = ad
	goto q
I:
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[173])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ai == 0 {
		goto Q
	}
	bz = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	h = bz
R:
	if h != 0 {
		goto S
	}
	aQ = 0
	goto q
Q:
	bA = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	h = bA
	goto R
S:
	bB = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[170])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ak == 0 {
		goto T
	}
	bD = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, h, aj)
	a = m.M
	q = bD
U:
	if q != 0 {
		goto V
	}
	E = d
	F = 0
	G = h
	H = 426
	goto r
T:
	bE = m.Env.PyObject_GetAttr(m, h, aj)
	a = m.M
	q = bE
	goto U
V:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		e = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = q
	goto f
u:
	bJ = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[173])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ao == 0 {
		goto W
	}
	bL = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	i = bL
X:
	if i != 0 {
		goto Y
	}
	u = e
	v = 430
	goto c
W:
	bM = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	i = bM
	goto X
Y:
	bN = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[170])))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aq == 0 {
		goto Z
	}
	bP = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, i, ap)
	a = m.M
	g = bP
aa:
	if g != 0 {
		goto ab
	}
	A = d
	B = e
	C = 0
	r = i
	D = 430
	goto k
Z:
	bQ = m.Env.PyObject_GetAttr(m, i, ap)
	a = m.M
	g = bQ
	goto aa
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto x
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bR = m.G26
	if g == bR {
		goto y
	}
	bS = m.G14
	if g == bS {
		goto y
	}
	bT = m.G5
	if g != bT {
		goto ac
	}
y:
	bU = m.G26
	au = base.B2i32(g == bU)
ad:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if au == 0 {
		goto g
	}
	bV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[173])))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ay == 0 {
		goto ae
	}
	bX = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	j = bX
af:
	if j != 0 {
		goto ag
	}
	u = e
	v = 431
	goto c
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	u = e
	v = aI
	goto c
ac:
	at = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= at {
		au = at
		goto ad
	}
	z = g
	aI = 430
	goto A
g:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG <= 1073741823 {
		goto ah
	}
	o = e
	p = d
	goto j
ae:
	bY = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	j = bY
	goto af
ag:
	bZ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[170])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aA == 0 {
		goto ai
	}
	b1 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	n = b1
aj:
	if n != 0 {
		goto ak
	}
	z = j
	aI = 431
	goto A
ai:
	b2 = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	n = b2
	goto aj
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto C
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	aD = 0
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[170])))
	b5 = m.Env.PyDict_SetItem(m, d, b4, n)
	a = m.M
	if !(aD <= b5) {
		A = d
		B = e
		C = aD
		r = n
		D = 431
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
ah:
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	Q = d
	aT = d
	aU = e
	R = aH
	goto n
H:
	o = t
	p = 0
	goto j
}
func Fn6762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, ba, b, g, bb, bc, W, bd, be, bf, bg, n, X, bh, bi, bj int32
	var bk, J, bl, Y, Z, aa, bm, bn, bo, bp, bq, ab, h, p, u, ac int32
	var v, br, ad, bs, bt, bu, bv, bw, ae, l, C, af, bx, K, by, w int32
	var ag, ah, bz, bA, bB, ai, i, bC, aj, bD, ak, bE, bF, j, L, al int32
	var am, bG, bH, N, O, an, ao, ap, aq, q, x, ar, as, bI, bJ, at int32
	var y, au, av, aw, ax, P, ay, az, aA, Q, aB, aC, D, aD, aE, aF int32
	var aG, R, S, f, o, r, z, aH, aI, aJ, bK, E, aK, aL, T, F int32
	var G, aM, aN, bL, aO, aP, bM, bN, bO, aQ, A, bP, aR, bQ, bR, bS int32
	var bT, bU, bV, B, H, aS, aT, bW, aU, aV, aW, aX, bX, bY, aY, U int32
	var aZ, a0, c, d, e, a1, a2, a3, a4, k, bZ, a5, I, s, a6, a7 int32
	var a8, a9, b0, b1, t int32
	_, _, _ = bj, bq, bO
	V = 0
	ba = m.G0
	b = ba - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bb {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		t = V
	}
c:
	m.G0 = b + 48
	return t
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = b1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto g
f:
	m.Env.PyErr_Clear(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		goto e
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = a9 + 1
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = B
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	t = I
	goto c
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bZ == 0 {
		goto e
	}
	Fn6696(m, 1)
	a = m.M
	a5 = m.G1
	Fn6255(m, a5+52422, k, a5+2714)
	a = m.M
	goto e
a:
	if c == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if e == 0 {
		k = d
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		k = d
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = d
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bW = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[175])))
	if aU == 0 {
		goto E
	}
	aV = m.G1
	aW = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[175]))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aV+960100+aW<<2)+uint32(_consts[176])))
	m.Env.X_Py_NewReference(m, aX)
	a = m.M
	I = aX
	goto q
r:
	c = F
	d = 741
	e = 0
	goto a
F:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = Fn6779(m, aO, bV)
	a = m.M
	if B != 0 {
		goto D
	}
	goto r
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aQ == 0 {
		c = f
		d = r
		e = o
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if A == 0 {
		c = f
		d = r
		e = o
		goto a
	}
	bP = m.G63
	aR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if A == aR {
		s = f
		goto f
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.G35
	if A == bR {
		c = f
		d = r
		e = o
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if A == bT {
		c = f
		d = r
		e = o
		goto a
	}
	bU = Fn6292(m, A, aR)
	a = m.M
	if bU != 0 {
		s = f
		goto f
	}
	c = f
	d = r
	e = o
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	if G == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(bL)+24))
	if aO != 0 {
		goto F
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 51568
	bM = m.G17
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aP+67619, b+16)
	a = m.M
	goto r
d:
	o = 0
	r = 740
	z = Fn6774(m, f)
	a = m.M
	if z == o {
		c = f
		d = r
		e = o
		goto a
	}
	aH = Fn6701(m, l0, z, b+44)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if aH == 1 {
		goto H
	}
	if aH != 0 {
		goto G
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	T = bK
	F = f
	goto j
l:
	c = R
	d = 744
	e = S
	goto a
C:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aG
	if l2 != 0 {
		f = aF
		goto d
	}
	R = aF
	S = aG
	goto l
B:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	if l2 != 0 {
		goto I
	}
	c = l
	d = 741
	e = C
	goto a
A:
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	if l2 != 0 {
		goto J
	}
	u = 740
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ac == 0 {
		c = h
		d = u
		e = p
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if v == 0 {
		c = h
		d = u
		e = p
		goto a
	}
	br = m.G63
	ad = *(*int32)(unsafe.Add(a, uint32(br)))
	if v == ad {
		s = h
		goto f
	}
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.G35
	if v == bt {
		c = h
		d = u
		e = p
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if v == bv {
		c = h
		d = u
		e = p
		goto a
	}
	bw = Fn6292(m, v, ad)
	a = m.M
	if bw == 0 {
		c = h
		d = u
		e = p
		goto a
	}
	s = h
	goto f
z:
	bc = m.G5
	if l2 == bc {
		goto K
	}
	W = 739
	if l2 == 0 {
		k = W
		goto b
	}
	bd = m.G1
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+38893)
	a = m.M
	k = W
	goto b
K:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	if n == 0 {
		X = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = X + 50804
		bh = m.G17
		bi = *(*int32)(unsafe.Add(a, uint32(bh)))
		bj = m.Env.PyErr_Format(m, bi, X+67619, b)
		a = m.M
		k = 740
		goto b
	}
	bk = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[174])))
	if J != bl {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		f = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	f = n
	goto d
L:
	Z = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if Z == 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa != 0 {
		goto N
	}
M:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = m.G1
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, bn+28917, b+32)
	a = m.M
	k = 740
	goto b
N:
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ab != 0 {
		f = ab
		goto d
	}
	k = 740
	goto b
J:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ae {
		T = l2
		F = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae + 1
	T = l2
	F = h
	goto j
I:
	af = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[177])))
	K = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[178])))
	by = *(*int32)(unsafe.Add(a, uint32(K)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bx, K, by)
	a = m.M
	if w == 0 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ag {
		i = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ag + 1
	i = w
t:
	bC = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[179])))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ak == 0 {
		goto P
	}
	bE = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, i, aj)
	a = m.M
	j = bE
Q:
	L = 744
	if j != 0 {
		goto R
	}
	c = l
	d = L
	e = i
	goto a
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto S
	}
	bz = m.G20
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, ah, bA)
	a = m.M
	if bB == 0 {
		R = l
		S = C
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ai = Fn6258(m, K)
	a = m.M
	if ai == 0 {
		R = l
		S = C
		goto l
	}
	i = ai
	goto t
P:
	bF = m.Env.PyObject_GetAttr(m, i, aj)
	a = m.M
	j = bF
	goto Q
R:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bH = m.G32
	if bG == bH {
		goto T
	}
	q = 0
	x = j
	ar = b + 40
	as = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bJ
	at = 0
	y = Fn6235(m, x, ar, as, at)
	a = m.M
	if q == at {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	P = 0
	if y == P {
		c = l
		d = L
		e = P
		goto a
	}
	ay = Fn6701(m, l0, y, b+44)
	a = m.M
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
	if ay == 1 {
		goto V
	}
	if ay != 0 {
		c = l
		d = L
		e = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	f = l
	goto d
T:
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto y
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	q = O
	x = N
	ar = b + 36
	as = 2
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
E:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[181])))
	aY = m.Env.X_PyObject_GC_New(m, bY)
	a = m.M
	if aY != 0 {
		I = aY
		goto q
	}
	U = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		t = U
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		t = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = U
	goto c
}
func Fn6805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aV, b, R, r, S, y, T, z, U, A, V, B, aW, aX, C int32
	var W, D, X, E, Y, s, aY, aZ, a0, F, a1, a2, Z, aa, G, H int32
	var a3, I, J, h, i, a4, a5, a6, a7, ab, c, ac, e, j, ad, a8 int32
	var K, a9, l, ae, af, ba, bb, bc, ag, k, bd, be, d, ah, ai, aj int32
	var ak, bf, bg, al, am, an, ao, bh, L, bi, n, ap, aq, ar, bj, bk int32
	var bl, N, bm, o, O, as, at, bn, bo, bp, t, au, av, aw, ax, ay int32
	var az, aA, aB, bq, P, aC, aD, aE, aF, f, aG, aH, g, aI, aJ, aK int32
	var aL, aM, aN, p, u, br, bs, bt, v, aO, aP, w, aQ, aR, x, aS int32
	var aT, aU, q int32
	var bu, bv int64
	_, _ = a0, bt
	Q = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == Q {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto n
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 3857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+106516, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aU = m.G1
	Fn6255(m, aU+3841, 1028, aU+2714)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 3857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29060
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, u+106516, b+32)
	a = m.M
	goto b
G:
	p = i + 2
	goto a
H:
	p = i + 3
	goto a
I:
	p = l2 + H
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
J:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[177])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a8, K, a9)
	a = m.M
	if l == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		k = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	k = l
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if d == 0 {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+87)))
	if bg&32 != 0 {
		goto M
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = al
		goto f
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	f = an
f:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = f
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		g = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = f
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if j == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if e == 0 {
		q = g
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		q = g
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		q = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = g
	goto d
u:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		J = l2
		goto N
	}
	G = b + 80 + l2<<2
	H = 0
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		goto I
	}
	I = H + 1
	if aa^I != 3 {
		G = G + 4
		H = I
		goto O
	}
	J = l2 + I
N:
	if uint32(l2) < 3 {
		goto e
	}
	h = b + 80 + J<<2
	i = J
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a4 == 0 {
		p = i
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a5 != 0 {
		goto Q
	}
	p = i + 1
	goto a
D:
	F = 0
	a1 = m.G1
	a2 = Fn6687(m, l3, S, b+64, F, b+80, l2, r, a1+3857, F)
	a = m.M
	if a2 < F {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto F
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aW = m.G1
	aX = Fn6687(m, l3, S, b+64, B, b+80, l2, r, aW+3857, B)
	a = m.M
	if aX < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto u
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto o
E:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto p
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a6 == 0 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a7 == 0 {
		goto H
	}
	ab = i + 4
	if ab != 3 {
		h = h + 16
		i = ab
		goto P
	}
	goto e
g:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		f = aD
		goto f
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	f = aF
	goto f
l:
	aC = m.G1
	Fn6255(m, aC+3841, P, aC+2714)
	a = m.M
	f = 0
	goto f
m:
	bq = m.Env.PyObject_SetItem(m, d, j, e)
	a = m.M
	if 0 <= bq {
		goto g
	}
	P = 1035
	goto l
v:
	P = 1032
	goto l
w:
	g = 0
	goto j
L:
	aB = m.G1
	Fn6255(m, aB+3841, 1029, aB+2714)
	a = m.M
	goto w
x:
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
	aA = m.G1
	Fn6255(m, aA+3841, 1029, aA+2714)
	a = m.M
	goto w
K:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto X
	}
	ba = m.G20
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, af, bb)
	a = m.M
	if bc == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	ag = Fn6258(m, K)
	a = m.M
	if ag == 0 {
		goto x
	}
	k = ag
	goto q
M:
	ao = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[177])))
	L = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[186])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bh, L, bi)
	a = m.M
	if n == 0 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if ap < 1073741824 {
		goto Z
	}
	if e != n {
		goto m
	}
z:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
aa:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483645), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if t != 0 {
		goto ab
	}
	P = 1033
	goto l
B:
	if 1073741823 < O {
		goto C
	}
	as = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if e != o {
		goto m
	}
	goto z
Y:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ac
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ar, bk)
	a = m.M
	if bl == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	N = Fn6258(m, L)
	a = m.M
	if N == 0 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	o = N
	O = bm
	goto B
Z:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	o = n
	O = aq
	goto B
C:
	if e != o {
		goto m
	}
	goto z
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto g
}
func Fn6861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, ba, b, i, bb, bc, N, bd, be, bf, O, bg, z, bh, o, P int32
	var Q, bi, bj, bk, R, d, bl, S, A, bm, T, bn, bo, e, bp, U int32
	var bq, V, br, bs, k, W, X, bt, bu, B, C, Y, Z, aa, ab, l int32
	var p, ac, ad, bv, ae, w, af, ag, ah, ai, aj, ak, al, am, an, bw int32
	var D, bx, q, ao, ap, by, bz, bA, aq, ar, as, x, at, au, g, bB int32
	var bC, E, F, av, aw, ax, ay, n, r, az, aA, bD, aB, h, aC, aD int32
	var aE, aF, s, aG, bE, G, bF, t, aH, aI, bG, bH, bI, aJ, j, bJ int32
	var bK, aK, aL, aM, aN, bL, aO, H, bM, aP, bN, u, aQ, aR, aS, aT int32
	var bO, f, I, aU, bP, bQ, bR, v, aV, J, aW, aX, aY, aZ, a0, a1 int32
	var K, a2, a3, a4, a5, bS, y, a6, a7, c, bT, a8, bU, a9 int32
	var bV int64
	L = 0
	ba = m.G0
	b = ba - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bb {
	case 0:
		goto B
	case 1:
		goto C
	default:
		a9 = L
	}
D:
	m.G0 = b + 32
	return a9
j:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = bU
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto j
a:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bT == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	a8 = m.G1
	Fn6255(m, a8+71146, c, a8+2714)
	a = m.M
	goto b
E:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
c:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		goto b
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = a5 + 1
	goto b
e:
	bl = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[189])))
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if T == 0 {
		goto F
	}
	bn = m.T0[T].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	e = bn
G:
	if e == 0 {
		goto k
	}
	bp = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[190])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if V == 0 {
		goto H
	}
	br = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	k = br
I:
	if k == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G32
	if bt == bu {
		goto J
	}
	l = 0
	p = d
	ac = b + 4
	ad = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	ae = 0
	w = Fn6235(m, p, ac, ad, ae)
	a = m.M
	if l == ae {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if w != 0 {
		goto L
	}
	c = 2092
	goto a
C:
	if l2 != 0 {
		goto c
	}
	c = 2094
	goto a
B:
	bc = m.G5
	if l2 == bc {
		goto M
	}
	N = 2091
	if l2 == 0 {
		c = N
		goto a
	}
	bd = m.G1
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+68209)
	a = m.M
	c = N
	goto a
M:
	O = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[188])))
	bh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, z, bh)
	a = m.M
	if o == 0 {
		goto N
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		d = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	d = o
	goto e
N:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto o
	}
	bi = m.G20
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, Q, bj)
	a = m.M
	if bk != 0 {
		goto O
	}
	c = 2092
	goto a
o:
	R = Fn6258(m, z)
	a = m.M
	if R != 0 {
		d = R
		goto e
	}
	c = 2092
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
F:
	bo = m.Env.PyObject_GetAttr(m, A, S)
	a = m.M
	e = bo
	goto G
g:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bC = m.G32
	if bB == bC {
		goto P
	}
	n = 0
	r = g
	az = -2147483647
	aA = b + 4
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	bD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	aB = 0
	h = Fn6235(m, r, aA, az, aB)
	a = m.M
	if n == aB {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = 2093
	if h == 0 {
		c = s
		goto a
	}
	aG = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[177])))
	G = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[191])))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bE, G, bF)
	a = m.M
	if t == 0 {
		goto R
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		j = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aH + 1
	j = t
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bK = m.Env.PyObject_SetItem(m, h, j, bJ)
	a = m.M
	if bK < 0 {
		u = j
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bL = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[192])))
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aP == 0 {
		goto S
	}
	bN = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, H, aO)
	a = m.M
	f = bN
T:
	I = 2094
	if f == 0 {
		c = I
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aU + 1
U:
	bV = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bV, int64(32))
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	v = m.Env.PyObject_VectorcallMethod(m, bR, b, int32(-2147483644), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto i
	}
	J = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		aX = J
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW
V:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if v == 0 {
		c = I
		goto a
	}
	aZ = Fn6701(m, l0, v, b+28)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto u
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if aZ == 1 {
		goto E
	}
	if aZ != 0 {
		c = I
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
k:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	x = 2092
	if e == 0 {
		c = x
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		c = x
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = x
	goto a
H:
	bs = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	k = bs
	goto I
J:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
W:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
X:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto w
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	l = C
	p = B
	ac = b
	ad = 3
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	an = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[177])))
	D = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[194])))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bw, D, bx)
	a = m.M
	if q == 0 {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		g = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	g = q
	goto g
Y:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto y
	}
	by = m.G20
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ap, bz)
	a = m.M
	if bA != 0 {
		goto Z
	}
	c = 2093
	goto a
y:
	aq = Fn6258(m, D)
	a = m.M
	if aq != 0 {
		g = aq
		goto g
	}
	c = 2093
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
P:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aw + 1
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	n = F
	r = E
	az = 2
	aA = b
	goto Q
S:
	bO = m.Env.PyObject_GetAttr(m, H, aO)
	a = m.M
	f = bO
	goto T
r:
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
	if u == 0 {
		c = s
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		c = s
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = s
	goto a
R:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ac
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aI, bH)
	a = m.M
	if bI == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aJ = Fn6258(m, G)
	a = m.M
	if aJ != 0 {
		j = aJ
		goto q
	}
ad:
	u = 0
	goto r
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, aa, a5, t, ab, G, ac, H, ad, a6, a7, I, ae, J, af int32
	var u, a8, a9, ba, bb, bc, ag, K, L, ah, bd, ai, aj, N, j, k int32
	var be, bf, bg, bh, ak, bi, g, h, al, am, bj, bk, an, bl, bm, ao int32
	var ap, aq, O, bn, ar, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var v, c, as, P, l, n, bz, at, au, av, Q, bA, d, i, aw, ax int32
	var bB, w, x, R, e, S, ay, bC, az, aA, T, bD, o, U, aB, bE int32
	var aC, aD, bF, aE, y, z, V, aF, bG, aG, aH, bH, aI, bI, bJ, bK int32
	var aJ, aK, aL, aM, aN, aO, aP, bL, bM, p, aQ, aR, W, aS, aT, aU int32
	var f, aV, X, bN, A, Y, Z, aW, B, q, C, aX, aY, r, D, bO int32
	var bP, bQ, E, aZ, a0, F, a1, a2, a3, s int32
	var bR int64
	_, _ = ba, bQ
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aa = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bR = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto o
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto p
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 68612
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29060
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+106516, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	a3 = m.G1
	Fn7625(m, a3+68600, 36, a3+2777)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 68612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29060
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, D+106516, b+32)
	a = m.M
	goto c
A:
	r = j + 2
	goto b
B:
	r = j + 3
	goto b
f:
	bi = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == g {
		goto C
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = 0
	am = 37
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[197])))
	an = m.Env.PySequence_Contains(m, g, bk)
	a = m.M
	if an < al {
		f = am
		goto a
	}
	if an == 1 {
		goto q
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[198])))
	ao = m.Env.PySequence_Contains(m, g, bm)
	a = m.M
	if ao < 0 {
		f = am
		goto a
	}
	if ao == 1 {
		goto q
	}
C:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		B = g
		goto j
	}
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	A = g
	Y = g
	Z = aq
D:
	if 1073741823 < Z {
		B = A
		goto j
	}
	aW = Z + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW
	if aW != 0 {
		B = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	B = A
j:
	q = B
E:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = q
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		s = q
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		s = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = q
	goto e
r:
	ag = (2 - l2) & 3
	if ag == 0 {
		N = l2
		goto F
	}
	K = l2
	L = b + 72 + l2<<2
	ah = ag
G:
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if bd == 0 {
		r = K
		goto b
	}
	ai = K + 1
	aj = ah + -1
	if aj != 0 {
		K = ai
		L = L + 4
		ah = aj
		goto G
	}
	N = ai
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 72 + N<<2
H:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		r = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto I
	}
	r = j + 1
	goto b
x:
	bb = m.G1
	bc = Fn7665(m, l3, ab, b+56, b+72, l2, t, bb+68612)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto r
o:
	if l2 != 2 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	a6 = m.G1
	a7 = Fn7665(m, l3, ab, b+56, b+72, l2, t, a6+68612)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
I:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto B
	}
	ak = j + 4
	if ak != 2 {
		j = ak
		k = k + 16
		goto H
	}
	goto f
a:
	aV = m.G1
	Fn7625(m, aV+68600, f, aV+2777)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		q = al
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	A = 0
	Y = X
	Z = bN
	goto D
q:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = m.G33
	if O != bn {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		c = h
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	c = h
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[199])))
	n = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[200])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = bz + 28
	au = as<<25>>31 + int32(uint32(as)>>2)&7
	av = 4
	if au < av {
		goto O
	}
	Q = av
P:
	bA = *(*int32)(unsafe.Add(a, uint32(P+436672+Q<<2)))
	d = m.Env.PyUnicode_New(m, at, bA)
	a = m.M
	if d == 0 {
		goto k
	}
	i = Q >> 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aw&32 == 0 {
		goto Q
	}
	if aw&64 != 0 {
		goto R
	}
	ax = 28
S:
	w = d + ax
T:
	x = int32(base.Ui32(int32(2147483647)) >> (uint(i) % 32))
	if x < at {
		goto g
	}
	R = int32(1) << (uint(i) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e == 0 {
		goto l
	}
	if x < e {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if S&32 == 0 {
		goto U
	}
	if S&64 != 0 {
		goto V
	}
	ay = 28
W:
	az = n + ay
X:
	if int32(uint32(S)>>2)&7 != R {
		goto Y
	}
	aA = e << (uint(i) % 32)
	if aA == 0 {
		goto l
	}
	base.MemoryCopy(m, w, az, aA)
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		y = e
		goto t
	}
	if x-o < e {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U&32 == 0 {
		goto Z
	}
	if U&64 != 0 {
		goto aa
	}
	aB = 28
ab:
	aC = c + aB
ac:
	if int32(uint32(U)>>2)&7 == R {
		goto ad
	}
	aD = 0
	bF = m.Env.PyUnicode_CopyCharacters(m, d, e, c, aD, o)
	a = m.M
	if aD <= bF {
		goto m
	}
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aL = 38
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		f = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		f = aL
		goto a
	}
	aU = c
ae:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	f = 38
	goto a
N:
	bo = m.G27
	if O != bo {
		goto af
	}
	bp = m.G27
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+44))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	v = br
u:
	if v == 0 {
		f = 38
		goto a
	}
	c = v
	goto s
af:
	bs = m.G25
	if O == bs {
		bt = m.G25
		bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
		bv = m.T0[bu].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		v = bv
		goto u
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[201])))
	by = m.Env.PyObject_Format(m, h, bx)
	a = m.M
	v = by
	goto u
h:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bL = m.G34
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	p = Fn7624(m, bM, b+60, -2147483647)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	W = 38
	if p == 0 {
		f = W
		goto a
	}
	Fn7666(m, p)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		f = W
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		f = W
		goto a
	}
	aU = p
	goto ae
O:
	Q = au
	goto P
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = bB
	goto T
R:
	ax = 20
	goto S
g:
	bI = m.G1
	bJ = m.G40
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+58795)
	a = m.M
	goto n
U:
	bC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	az = bC
	goto X
V:
	ay = 20
	goto W
Y:
	T = 0
	bD = m.Env.PyUnicode_CopyCharacters(m, d, T, n, T, e)
	a = m.M
	if bD < T {
		goto n
	}
	goto l
t:
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if z == 0 {
		goto h
	}
	if x-z < y {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if V&32 == 0 {
		goto ag
	}
	if V&64 != 0 {
		goto ah
	}
	aF = 28
ai:
	aG = l + aF
aj:
	if int32(uint32(V)>>2)&7 == R {
		goto ak
	}
	aH = 0
	bH = m.Env.PyUnicode_CopyCharacters(m, d, y, l, aH, z)
	a = m.M
	if bH < aH {
		goto n
	}
	goto h
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = bE
	goto ac
aa:
	aB = 20
	goto ab
m:
	y = o + e
	goto t
ad:
	aE = o << (uint(i) % 32)
	if aE == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(w)+int64(e<<(uint(i)%32))), aC, aE)
	goto m
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aG = bG
	goto aj
ah:
	aF = 20
	goto ai
ak:
	aI = z << (uint(i) % 32)
	if aI == 0 {
		goto h
	}
	base.MemoryCopy(m, int32(int64(w)+int64(y<<(uint(i)%32))), aG, aI)
	goto h
}
func Fn7996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, J, aU, t, K, D, L, aV, aW, E, aX, aY, aZ, a0, u int32
	var a1, a2, a3, a4, a5, a6, v, a7, a8, a9, d, N, ba, bb, bc, bd int32
	var be, w, O, P, x, Q, R, S, bf, T, c, bg, U, bh, bi, k int32
	var V, W, X, Y, bj, F, bk, q, Z, aa, bl, bm, bn, ab, f, ac int32
	var bo, G, bp, r, ad, ae, bq, br, bs, af, h, ag, bt, i, ah, bu int32
	var bv, g, ai, aj, ak, al, am, an, ao, ap, y, bw, aq, bx, ar, by int32
	var bz, as, z, at, bA, au, bB, av, bC, bD, aw, bE, bF, bG, ax, bH int32
	var ay, bI, bJ, l, az, aA, aB, bK, bL, bM, aC, bN, aD, bO, aE, bP int32
	var bQ, H, aF, aG, n, o, p, aH, aI, aJ, aK, aL, aM, e, aN, I int32
	var aO, A, B, aP, aQ, j, C, aR, aS, s int32
	var bR int64
	_, _, _, _ = a0, a3, a9, be
	aT = m.G0
	b = aT - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	J = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	bR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto i
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 44315
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 107136
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+106516, b+16)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	S = m.G1
	Fn7830(m, S+44275, 232, S+2662)
	a = m.M
	s = 0
d:
	m.G0 = b + 112
	return s
B:
	bf = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[205])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if U == 0 {
		goto C
	}
	bh = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	k = bh
D:
	if k != 0 {
		goto E
	}
	e = 233
a:
	aN = m.G1
	Fn7830(m, aN+44275, e, aN+2662)
	a = m.M
	I = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == I {
		j = I
		goto f
	}
	A = I
	B = aO
F:
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		j = A
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		j = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = A
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if C == 0 {
		s = j
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aR {
		s = j
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aS
	if aS != 0 {
		s = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = j
	goto d
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d != 0 {
		goto B
	}
	N = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 44315
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, N+96628, b+48)
	a = m.M
	goto b
y:
	a4 = m.G1
	a5 = Fn7962(m, l3, K, b+96, b+88, l2, t, a4+44315)
	a = m.M
	if a5 < 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a6 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 44315
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 107136
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+106516, b+64)
	a = m.M
	goto b
i:
	if l2 != 1 {
		goto A
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 44315
	aX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, E+96628, b)
	a = m.M
	goto b
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	aV = m.G1
	aW = Fn7962(m, l3, K, b+96, b+88, l2, t, aV+44315)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto j
C:
	bi = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	k = bi
	goto D
E:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if d == k {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
H:
	Y = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[206])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[207])))
	bk = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bj, F, bk)
	a = m.M
	if q == 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		f = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
	f = q
m:
	ac = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[206])))
	G = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[208])))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bo, G, bp)
	a = m.M
	if r == 0 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		h = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	h = r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	ag = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	i = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[210])))
	if i == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
L:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[211])))
	g = m.Env.PyObject_VectorcallMethod(m, bv, b+96, int32(-2147483645), i)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	y = 234
	if g == 0 {
		e = y
		goto a
	}
	bw = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[212])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if ar == 0 {
		goto M
	}
	by = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, g)
	a = m.M
	as = by
N:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if as < 0 {
		goto O
	}
	if 1073741823 < z {
		goto s
	}
	at = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bA = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[205])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if av == 0 {
		goto P
	}
	bC = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, d)
	a = m.M
	aw = bC
Q:
	if 0 <= aw {
		goto l
	}
	e = 237
	goto a
g:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if o == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if n == 0 {
		e = p
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		e = p
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = p
	goto a
u:
	aG = 0
	n = aG
	o = aG
	p = 235
	goto g
v:
	n = 0
	o = f
	p = 235
	goto g
K:
	n = h
	o = f
	p = 234
	goto g
O:
	if 1073741823 < z {
		e = y
		goto a
	}
	aF = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		e = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = y
	goto a
l:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[213])))
	if bF == 0 {
		goto w
	}
	bG = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[212])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ay == 0 {
		goto R
	}
	bI = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	l = bI
S:
	az = 238
	if l == 0 {
		e = az
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	bK = m.G5
	if l != bK {
		goto w
	}
	bL = m.G12
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aC = 0
	Fn7865(m, bM, aC, aC)
	a = m.M
	e = az
	goto a
I:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto T
	}
	bl = m.G20
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, aa, bm)
	a = m.M
	if bn == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn7833(m, F)
	a = m.M
	if ab == 0 {
		goto u
	}
	f = ab
	goto m
J:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto U
	}
	bq = m.G20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ae, br)
	a = m.M
	if bs == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	af = Fn7833(m, G)
	a = m.M
	if af == 0 {
		goto v
	}
	h = af
	goto n
M:
	bz = m.Env.PyObject_SetAttr(m, c, aq, g)
	a = m.M
	as = bz
	goto N
P:
	bD = m.Env.PyObject_SetAttr(m, c, au, d)
	a = m.M
	aw = bD
	goto Q
w:
	bN = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[212])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aE == 0 {
		goto V
	}
	bP = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	H = bP
W:
	if H != 0 {
		A = H
		B = c
		goto F
	}
	e = 239
	goto a
R:
	bJ = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	l = bJ
	goto S
V:
	bQ = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	H = bQ
	goto W
}
func Fn8354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, Q, a2, r, R, C, S, D, T, a3, a4, E, U, F, V int32
	var s, a5, a6, a7, a8, a9, W, G, H, X, ba, Y, Z, I, i, j int32
	var bb, bc, bd, be, aa, g, bf, bg, bh, h, ab, ac, ad, ae, t, J int32
	var bi, bj, bk, af, ag, bl, bm, c, ah, ai, aj, ak, al, bn, bo, u int32
	var am, K, an, ao, ap, aq, ar, as, bp, L, bq, n, at, au, br, bs int32
	var bt, av, e, bu, bv, N, O, aw, ax, ay, az, aA, k, aB, o, P int32
	var f, aC, aD, aE, aF, v, bw, aG, bx, aH, by, bz, aI, w, aJ, bA int32
	var aK, bB, aL, bC, bD, aM, aN, aO, aP, aQ, d, aR, l, x, aS, aT int32
	var y, aU, aV, p, z, bE, bF, bG, A, aW, aX, B, aY, aZ, a0, q int32
	var bH int64
	_, _ = a7, bG
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bH = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+106516, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a0 = m.G1
	Fn8161(m, a0+84953, 68, a0+1010)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29060
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, z+106516, b+32)
	a = m.M
	goto c
z:
	p = i + 2
	goto b
A:
	p = i + 3
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto B
	}
	bf = m.G1
	bg = m.G6
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.Env.PyErr_SetString(m, bh, bf+52915)
	a = m.M
	d = 69
a:
	aR = m.G1
	Fn8161(m, aR+84953, d, aR+1010)
	a = m.M
	l = 0
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		q = l
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		q = l
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		q = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = l
	goto e
n:
	W = (2 - l2) & 3
	if W == 0 {
		I = l2
		goto C
	}
	G = l2
	H = b + 56 + l2<<2
	X = W
D:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		p = G
		goto b
	}
	Y = G + 1
	Z = X + -1
	if Z != 0 {
		G = Y
		H = H + 4
		X = Z
		goto D
	}
	I = Y
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
E:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if bb == 0 {
		p = i
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bc != 0 {
		goto F
	}
	p = i + 1
	goto b
w:
	a8 = m.G1
	a9 = Fn8339(m, l3, R, b+64, b+56, l2, r, a8+86993)
	a = m.M
	if a9 < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a3 = m.G1
	a4 = Fn8339(m, l3, R, b+64, b+56, l2, r, a3+86993)
	a = m.M
	if a4 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto l
F:
	bd = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bd == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if be == 0 {
		goto A
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto E
	}
	goto f
B:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[216])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[217])))
	if J != bi {
		goto L
	}
	af = 24
M:
	ag = *(*int32)(unsafe.Add(a, uint32(t+af)))
	if ag == 0 {
		goto o
	}
	bl = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ad, -2147483646, 0)
	a = m.M
	c = bl
N:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aj = 69
	if c == 0 {
		d = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
O:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto i
	}
	K = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		ao = K
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto i
	}
	ao = an
P:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if u == 0 {
		d = aj
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	as = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[219])))
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[220])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if n == 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		e = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	e = n
r:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G32
	if bu == bv {
		goto R
	}
	aA = -2147483648
	k = 0
	aB = b + 68
	o = e
S:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	f = Fn8154(m, o, aB, aA, P)
	a = m.M
	if k == P {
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
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	v = 70
	if f == 0 {
		d = v
		goto a
	}
	bw = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[221])))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aH == 0 {
		goto T
	}
	by = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, h, aG, f)
	a = m.M
	aI = by
U:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI < 0 {
		goto V
	}
	if 1073741823 < w {
		goto t
	}
	aJ = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bA = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[222])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if aL == 0 {
		goto W
	}
	bC = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, h, aK, ac)
	a = m.M
	aM = bC
X:
	if 0 <= aM {
		goto Y
	}
	d = 71
	goto a
o:
	bm = m.Env.PyObject_VectorcallDict(m, t, ad, int32(-2147483646), int32(0))
	a = m.M
	c = bm
	goto N
L:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bj&8 == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)+28))
	af = bk
	goto M
Q:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	br = m.G20
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, au, bs)
	a = m.M
	if bt != 0 {
		goto Z
	}
	d = 70
	goto a
u:
	av = Fn8164(m, L)
	a = m.M
	if av != 0 {
		e = av
		goto r
	}
	d = 70
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
R:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aA = 1
	k = O
	aB = b + 64
	o = N
	goto S
T:
	bz = m.Env.PyObject_SetAttr(m, h, aG, f)
	a = m.M
	aI = bz
	goto U
V:
	if 1073741823 < w {
		d = v
		goto a
	}
	aQ = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = v
	goto a
W:
	bD = m.Env.PyObject_SetAttr(m, h, aK, ac)
	a = m.M
	aM = bD
	goto X
Y:
	aN = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		l = aN
		goto m
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	l = aP
	goto m
}
func Fn8415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var be, b, c, bf, bg, bh, bi, bj, i, W, bk, bl, bm, y, bn, bo int32
	var X, Y, z, bp, Z, J, A, aa, ab, ac, ad, bq, j, K, f, br int32
	var ae, bs, L, af, N, ag, ah, O, P, ai, o, Q, aj, ak, bt, bu int32
	var bv, p, al, am, an, ao, ap, aq, g, ar, as, B, at, au, av, bw int32
	var R, bx, r, aw, ax, by, bz, bA, ay, e, bB, az, bC, aA, bD, bE int32
	var d, aB, aC, bF, aD, h, aE, bG, aF, bH, aG, bI, bJ, bK, aH, s int32
	var aI, aJ, bL, bM, S, T, aK, aL, aM, aN, aO, q, t, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, C, aY, aZ, a0, a1, bN, bO, bP, bQ, D int32
	var a2, a3, a4, u, v, w, x, E, F, G, H, a5, a6, k, l, n int32
	var a7, a8, a9, ba, bb, bc, U, bR, bd, I, V int32
	_, _ = bm, bQ
	be = m.G0
	b = be - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bf {
	case 0:
		goto A
	case 1:
		goto B
	default:
		V = 0
	}
m:
	m.G0 = b + 32
	return V
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8172(m, l0)
	a = m.M
	V = I
	goto m
a:
	U = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bR == U {
		I = U
		goto b
	}
	bd = m.G1
	Fn8364(m)
	a = m.M
	Fn8161(m, bd+37159, 329, bd+1010)
	a = m.M
	I = U
	goto b
c:
	if k == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		k = E
		l = G
		n = H
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		k = E
		l = G
		n = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	k = E
	l = G
	n = H
	goto c
d:
	if v == 0 {
		k = u
		l = w
		n = x
		goto c
	}
	E = u
	F = v
	G = w
	H = x
	goto n
o:
	a4 = 0
	u = a2
	v = a3
	w = a4
	x = a4
	goto d
e:
	a2 = 0
	a3 = D
	goto o
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	if B == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	av = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[219])))
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[223])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if r == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		e = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	e = r
q:
	bB = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[224])))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aA == 0 {
		goto D
	}
	bD = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, e, az)
	a = m.M
	d = bD
E:
	if d == 0 {
		a2 = e
		a3 = g
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bF = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if h != 0 {
		goto F
	}
	a0 = bF + 59317
	a1 = 0
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	bN = m.G1
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+67619, b+16)
	a = m.M
	u = 0
	v = g
	w = a1
	x = d
	goto d
f:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		I = an
		goto b
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	I = ap
	goto b
t:
	aj = m.T0[Q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aj != 0 {
		aq = ai
		g = o
		ar = aj
		as = Q
		goto p
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		p = o
		goto f
	}
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn8195(m, ak, bu)
	a = m.M
	if bv == 0 {
		D = o
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	p = o
	goto f
j:
	br = m.G11
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K != br {
		goto H
	}
	if ae <= j {
		p = f
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bs+j<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if af < 1073741824 {
		ah = af
		O = L
		goto u
	}
	P = L
v:
	aq = j + 1
	g = f
	ar = P
	as = 0
	goto p
B:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	if l2 != 0 {
		goto I
	}
	ab = 0
	u = ab
	v = A
	w = ab
	x = aa
	goto d
A:
	bg = m.G5
	if l2 == bg {
		goto J
	}
	if l2 == 0 {
		goto a
	}
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+38801)
	a = m.M
	goto a
J:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		W = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = W + 98326
		bk = m.G43
		bl = *(*int32)(unsafe.Add(a, uint32(bk)))
		bm = m.Env.PyErr_Format(m, bl, W+10539, b)
		a = m.M
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bn = m.G11
	if y == bn {
		goto K
	}
	bo = m.G13
	if y != bo {
		goto L
	}
K:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		j = X
		K = y
		f = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	j = X
	K = y
	f = i
	goto j
L:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	if Z != 0 {
		ai = -1
		o = z
		Q = Z
		goto t
	}
	J = 0
	E = J
	F = z
	G = J
	H = J
	goto n
I:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ad != 0 {
		ai = ac
		o = A
		Q = ad
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = ac
	K = bq
	f = A
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
	P = O
	goto v
H:
	if ae <= j {
		p = f
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+j<<2+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		P = N
		goto v
	}
	ah = ag
	O = N
	goto u
C:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto M
	}
	by = m.G20
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ax, bz)
	a = m.M
	if bA == 0 {
		D = g
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ay = Fn8164(m, R)
	a = m.M
	if ay == 0 {
		D = g
		goto e
	}
	e = ay
	goto q
D:
	bE = m.Env.PyObject_GetAttr(m, e, az)
	a = m.M
	d = bE
	goto E
F:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		aF = aD
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aE + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = bG
N:
	bH = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if aG == 0 {
		a0 = bH + 14636
		a1 = h
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	aH = 0
	s = m.Env.PyObject_VectorcallMethod(m, bK, b+20, int32(-2147483645), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if s == 0 {
		u = aH
		v = g
		w = 0
		x = d
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G32
	if bL == bM {
		goto O
	}
	aO = b + 24
	q = 0
	t = d
	aP = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	aQ = 0
	aR = Fn8154(m, t, aO, aP, aQ)
	a = m.M
	if q == aQ {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if aR == 0 {
		D = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	V = aR
	goto m
O:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
R:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aO = b + 20
	q = T
	t = S
	aP = 2
	goto P
}
func Fn9156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, t, U, D, V, E, W, F, a4, a5, G, X, H int32
	var Y, u, a6, a7, a8, I, a9, ba, Z, J, K, aa, bb, ab, ac, L int32
	var f, g, bc, bd, be, bf, ad, h, i, bg, bh, bi, bj, bk, bl, v int32
	var bm, bn, bo, ae, af, bp, N, bq, n, ag, ah, br, bs, bt, ai, d int32
	var bu, bv, O, P, aj, ak, al, am, j, o, an, ao, e, ap, aq, ar int32
	var as, at, bw, au, bx, av, by, bz, aw, w, ax, bA, ay, bB, az, bC int32
	var bD, aA, aB, aC, aD, aE, aF, Q, bE, bF, p, R, aG, aH, aI, bG int32
	var bH, q, aJ, aK, S, aL, aM, aN, aO, aP, c, x, aQ, aR, k, aS int32
	var l, y, aT, aU, z, aV, aW, r, A, bI, bJ, bK, B, aX, aY, C int32
	var aZ, a0, a1, s int32
	var bL int64
	_, _ = a8, bK
	a2 = m.G0
	b = a2 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bL = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	U = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+106516, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a1 = m.G1
	Fn8862(m, a1+86679, 1023, a1+1770)
	a = m.M
	s = 0
f:
	m.G0 = b + 96
	return s
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29060
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, A+106516, b+32)
	a = m.M
	goto d
A:
	r = f + 2
	goto b
B:
	r = f + 3
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	if bh != 0 {
		goto C
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[228])))
	bk = m.Env.PyObject_HasAttrWithError(m, i, bj)
	a = m.M
	switch bk + 1 {
	case 0:
		c = 1024
		goto a
	case 1:
		goto D
	default:
	}
C:
	af = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[229])))
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[230])))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bp, N, bq)
	a = m.M
	if n == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
	d = n
m:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G32
	if bu == bv {
		goto F
	}
	j = 0
	o = d
	an = b + 68
	ao = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	e = Fn8850(m, o, an, ao)
	a = m.M
	if j == 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	at = 1027
	if e == 0 {
		c = at
		goto a
	}
	bw = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[231])))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if av == 0 {
		goto H
	}
	by = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, h, au, e)
	a = m.M
	aw = by
I:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw < 0 {
		goto J
	}
	if 1073741823 < w {
		goto o
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bA = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[232])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if az == 0 {
		goto K
	}
	bC = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, h, ay, i)
	a = m.M
	aA = bC
L:
	if 0 <= aA {
		goto M
	}
	c = 1028
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		k = c
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		k = c
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = c
c:
	aS = m.G1
	Fn8862(m, aS+86679, k, aS+1770)
	a = m.M
	l = 0
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		s = l
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		s = l
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		s = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto f
q:
	Z = (2 - l2) & 3
	if Z == 0 {
		L = l2
		goto N
	}
	J = l2
	K = b + 80 + l2<<2
	aa = Z
O:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		r = J
		goto b
	}
	ab = J + 1
	ac = aa + -1
	if ac != 0 {
		J = ab
		K = K + 4
		aa = ac
		goto O
	}
	L = ab
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	f = L
	g = b + 80 + L<<2
P:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		r = f
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto Q
	}
	r = f + 1
	goto b
x:
	I = 0
	a9 = m.G1
	ba = Fn9023(m, l3, U, b+64, I, b+80, l2, t, a9+86993, I)
	a = m.M
	if ba < I {
		goto d
	}
	goto q
k:
	if l2 != 2 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto g
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn9023(m, l3, U, b+64, F, b+80, l2, t, a4+86993, F)
	a = m.M
	if a5 < F {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto l
Q:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto B
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto P
	}
	goto g
r:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	c = aO
	goto a
s:
	Q = 1025
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[233])))
	p = Fn9155(m, b+92, bF)
	a = m.M
	if p == 0 {
		c = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	q = Fn8850(m, bH, b+68, -2147483647)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if q == 0 {
		c = Q
		goto a
	}
	S = 0
	Fn8895(m, q, S, S, S)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		c = Q
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	aN = 1025
	if aM != 0 {
		c = aN
		goto a
	}
	aO = aN
	aP = q
	goto r
D:
	bl = m.G1
	v = m.Env.PyObject_Repr(m, i)
	a = m.M
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
		k = 1025
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[234])))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bo = m.G33
	if bn == bo {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
		goto s
	}
	ae = Fn9085(m, v, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if ae != 0 {
		goto s
	}
	k = 1025
	goto c
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto v
	}
	br = m.G20
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ah, bs)
	a = m.M
	if bt != 0 {
		goto V
	}
	c = 1027
	goto a
v:
	ai = Fn8860(m, N)
	a = m.M
	if ai != 0 {
		d = ai
		goto m
	}
	c = 1027
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
W:
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
X:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	j = P
	o = O
	an = b + 64
	ao = 2
	goto G
H:
	bz = m.Env.PyObject_SetAttr(m, h, au, e)
	a = m.M
	aw = bz
	goto I
J:
	if 1073741823 < w {
		c = at
		goto a
	}
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	aF = 1027
	if aE != 0 {
		c = aF
		goto a
	}
	aO = aF
	aP = e
	goto r
K:
	bD = m.Env.PyObject_SetAttr(m, h, ay, i)
	a = m.M
	aA = bD
	goto L
M:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		l = aB
		goto p
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	l = aD
	goto p
}
func Fn9356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a9, b, A, B, C, U, ba, bb, V, bc, W, bd, X, D, Y int32
	var be, Z, bf, aa, E, ab, bg, ac, bh, ad, F, ae, bi, af, bj, ag int32
	var G, bk, k, bl, bm, bn, l, ah, ai, H, aj, bo, n, bp, ak, bq int32
	var br, bs, o, bt, al, bu, I, am, J, K, L, N, an, bv, bw, O int32
	var bx, i, ao, p, by, bz, bA, q, ap, aq, r, ar, as, s, at, au int32
	var t, av, aw, ax, ay, bB, bC, bD, az, e, bE, bF, P, Q, aA, aB int32
	var aC, aD, d, f, aE, aF, bG, h, aG, c, aH, aI, aJ, aK, aL, aM int32
	var bH, bI, bJ, aN, aO, aP, R, S, u, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, g, v, aY, aZ, w, a0, a1, x, a2, a3, y, a4, a5, z, a6 int32
	var a7, j int32
	var a8, bK, bL, bM int64
	_, _ = bn, bA
	T = 0
	a9 = m.G0
	b = a9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	A = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	if l3 == T {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107136
	by = m.G16
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, p+106516, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ax = m.G1
	Fn9206(m, ax+80204, 16, ax+3054)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		j = g
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		j = g
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = g
	goto d
a:
	aX = m.G1
	Fn9206(m, aX+80204, 43, aX+3054)
	a = m.M
	g = 0
	goto b
n:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bF = m.G32
	if bE == bF {
		goto D
	}
	d = 0
	f = e
	aE = b + 96 | 4
	aF = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	bG = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[240])))
	if h == 0 {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
G:
	c = m.Env.PyObject_Vectorcall(m, f, aE, aF, h)
	a = m.M
	if d == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = m.G11
	if bH != bI {
		goto v
	}
	bJ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if bJ == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN <= 1073741823 {
		goto H
	}
	g = c
	goto b
I:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto J
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ay, bC)
	a = m.M
	if bD == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	az = Fn9213(m, O)
	a = m.M
	if az == 0 {
		goto a
	}
	e = az
	goto n
p:
	an = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[238])))
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[239])))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bw, O, bx)
	a = m.M
	if i == 0 {
		goto I
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
	e = i
	goto n
r:
	if l2 != 1 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bo = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	if n < 1073741824 {
		goto L
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
w:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	bs = m.G14
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	if o < 1073741824 {
		goto M
	}
	bt = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
x:
	I = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	am = m.G5
	J = I
	K = am
	L = am
	N = I
	goto p
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
s:
	ba = m.G1
	bb = Fn9357(m, l3, l1+l2<<2, b+96, b+64, l2, B, ba+80219)
	a = m.M
	if bb < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V != 0 {
		D = V
		goto N
	}
	bc = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < W {
		goto O
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = W + 1
O:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	D = X
N:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y != 0 {
		E = Y
		goto P
	}
	be = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Z {
		goto Q
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = Z + 1
Q:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	E = aa
P:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab != 0 {
		F = ab
		goto R
	}
	bg = m.G14
	ac = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ac {
		goto S
	}
	bh = m.G14
	*(*int32)(unsafe.Add(a, uint32(bh))) = ac + 1
S:
	ad = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	F = ad
R:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae != 0 {
		G = ae
		goto T
	}
	bi = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < af {
		goto U
	}
	bj = m.G14
	*(*int32)(unsafe.Add(a, uint32(bj))) = af + 1
U:
	ag = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	G = ag
T:
	if l2 != 0 {
		J = G
		K = D
		L = E
		N = F
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk != 0 {
		J = G
		K = D
		L = E
		N = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 80219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107136
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, k+106516, b+32)
	a = m.M
	goto e
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto s
L:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	if n == 1073741823 {
		goto w
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = n + 2
	goto w
M:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(al))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	if o == 1073741823 {
		goto x
	}
	bu = m.G14
	*(*int32)(unsafe.Add(a, uint32(bu))) = o + 2
	goto x
D:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA + 1
W:
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
X:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	d = Q
	f = P
	aE = b + 96
	aF = 2
	goto E
z:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto a
F:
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
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto a
	}
	aW = f
	goto z
Y:
	if 1073741823 < R {
		goto a
	}
	aR = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR == 0 {
		aW = c
		goto z
	}
	goto a
A:
	if 1073741823 < S {
		g = u
		goto b
	}
	aQ = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		g = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
	goto b
v:
	aP = m.Env.PySequence_List(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP == 0 {
		goto Y
	}
	S = R
	u = aP
	goto A
H:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	S = aO
	u = c
	goto A
}
func Fn10401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, h, bH, E, b, aa, bI, bJ, bK, ab, H, ac, ad, bL, I, ae int32
	var F, af, ag, ah, bM, J, bN, y, ai, aj, bO, bP, bQ, ak, k, bR int32
	var al, bS, am, bT, bU, i, an, ao, p, bV, bW, ap, aq, ar, as, at int32
	var au, av, aw, q, bX, bY, K, L, ax, ay, az, aA, aB, z, r, aC int32
	var j, aD, aE, aF, aG, aH, aI, bZ, b0, b1, b2, aJ, aK, aL, aM, aN int32
	var b3, aO, b4, aP, b5, aQ, b6, b7, aR, aS, aT, s, t, u, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, b8, A, N, b9, c, ca, d, cb, cc, cd int32
	var ce, a2, cf, a3, O, a4, P, Q, a5, a6, R, a7, cg, B, a8, S int32
	var T, a9, ch, ba, U, v, ci, cj, ck, G, V, bb, W, bc, cl, bd int32
	var X, be, cm, bf, C, Y, cn, Z, co, e, bg, bh, cp, bi, f, bj int32
	var g, bk, bl, bm, bn, D, bo, bp, bq, br, l, n, o, bs, bt, bu int32
	var bv, bw, bx, by, cq, cr, w, bz, bA, cs, ct, bB, bC, bD, bE, x int32
	var bF int32
	_ = bK
	bG = m.G0
	h = bG - 32
	m.G0 = h
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bH != 0 {
		bF = 0
		goto H
	}
	if l2 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if b != 0 {
		goto I
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa + 98326
	bI = m.G43
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aa+10539, h+16)
	a = m.M
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b8 == 0 {
		goto J
	}
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if N != 0 {
		goto K
	}
	c = 0
L:
	ca = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(ca)))
	if c == d {
		e = N
		goto M
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+84))
	if -1 < cc {
		goto h
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if cd&64 == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	if -1 < a2 {
		goto r
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cf&64 == 0 {
		goto r
	}
	a3 = 1
	if c == d {
		B = a3
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if O == 0 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if 1 <= a4 {
		goto O
	}
	a8 = 0
P:
	Z = a8
s:
	if Z == 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(A)+88))
	e = co
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bg
	if e != 0 {
		goto Q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	l = bg
	n = bi
	o = cp
d:
	if o == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto k
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 49121
	cq = m.G6
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	w = m.Env.PyObject_CallFunction(m, cr, by+29060, h)
	a = m.M
	if w != 0 {
		goto R
	}
	if e == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA == 0 {
		bD = e
		goto t
	}
a:
	bE = m.G1
	Fn10311(m, bE+37159, 181, bE+2132)
	a = m.M
J:
	x = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10323(m, l0)
	a = m.M
	bF = x
H:
	m.G0 = h + 32
	return bF
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
S:
	H = b + 16
	ac = -1
T:
	ad = ac + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bL <= ad {
		goto U
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
V:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = I
	if F == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	ah = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[241])))
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[242])))
	bN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bM, J, bN)
	a = m.M
	if y == 0 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		k = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
	k = y
u:
	bR = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[243])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if am == 0 {
		goto X
	}
	bT = m.T0[am].(func(*base.Module, int32, int32) int32)(m, k, al)
	a = m.M
	i = bT
Y:
	if i != 0 {
		goto Z
	}
	aS = k
	aT = 0
aa:
	s = aS
	t = aT
	u = 0
v:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
w:
	if t == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	aR = 0
	aS = aR
	aT = aR
	goto aa
ab:
	b3 = m.G26
	aO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aO {
		goto ac
	}
	b4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b4))) = aO + 1
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = m.G26
	if 1073741823 < aP {
		x = b5
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	b6 = m.G26
	if aQ != 0 {
		x = b6
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b7 = m.G26
	x = b7
	goto e
p:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G32
	if bX == bY {
		goto ad
	}
	aB = -2147483647
	z = i
	r = 0
	aC = h + 28
ae:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	j = Fn10303(m, z, aC, aB)
	a = m.M
	if r == 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if j == 0 {
		goto o
	}
	bZ = m.G26
	if j == bZ {
		goto z
	}
	b0 = m.G14
	if j == b0 {
		goto z
	}
	b1 = m.G5
	if j != b1 {
		goto af
	}
z:
	b2 = m.G26
	aL = base.B2i32(j == b2)
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if aL == 0 {
		H = H + 4
		ac = ad
		goto T
	}
	goto ab
U:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto B
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	au = m.G14
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		x = au
		goto e
	}
	aw = m.G14
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	x = aw
	goto e
W:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto ah
	}
	bO = m.G20
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aj, bP)
	a = m.M
	if bQ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	ak = Fn10304(m, J)
	a = m.M
	if ak == 0 {
		goto o
	}
	k = ak
	goto u
X:
	bU = m.Env.PyObject_GetAttr(m, k, al)
	a = m.M
	i = bU
	goto Y
Z:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto C
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	p = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bW = m.G33
	if bV != bW {
		goto ai
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		q = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	q = p
	goto p
ai:
	aq = m.Env.PyObject_Str(m, p)
	a = m.M
	if aq != 0 {
		q = aq
		goto p
	}
	ar = 0
	s = ar
	t = ar
	u = i
	goto v
ad:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
aj:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
ak:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto D
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aB = 2
	z = K
	r = L
	aC = h + 24
	goto ae
af:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto ag
	}
	s = 0
	t = j
	u = aJ
	goto v
K:
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = b9
	goto L
h:
	cn = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	Z = cn
	goto s
r:
	if a2&67108864 == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= S {
		goto al
	}
	Y = 0
E:
	Z = Y
	goto s
c:
	a8 = B
	goto P
N:
	R = c
am:
	if R == 0 {
		goto an
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if a7 != d {
		R = a7
		goto am
	}
	B = a3
	goto c
O:
	P = O + 16
	Q = a4 + -1
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	a6 = base.B2i32(a5 == d)
	if a5 == d {
		B = a6
		goto c
	}
	if Q != 0 {
		P = P + 4
		Q = Q + -1
		goto ao
	}
	B = a6
	goto c
an:
	cg = m.G23
	B = base.B2i32(d == cg)
	goto c
al:
	T = d + 16
	a9 = S
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if c == ch {
		goto aq
	}
	ba = a9 + -1
	if ba != 0 {
		T = T + 4
		a9 = ba
		goto ap
	}
	U = 0
ar:
	v = *(*int32)(unsafe.Add(a, uint32(d+16+U<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	if -1 < cj {
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if ck&64 == 0 {
		goto f
	}
	G = 1
	if c == v {
		C = G
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V == 0 {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if bb < 1 {
		goto f
	}
	W = V + 16
	bc = bb
at:
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if cl == v {
		C = G
		goto g
	}
	bd = bc + -1
	if bd == 0 {
		goto f
	}
	W = W + 4
	bc = bd
	goto at
aq:
	Y = 1
	goto E
g:
	Y = C
	goto E
au:
	C = 0
	goto g
f:
	bf = U + 1
	if bf != S {
		U = bf
		goto ar
	}
	goto au
as:
	X = c
av:
	if X == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if be != v {
		X = be
		goto av
	}
	C = G
	goto g
aw:
	cm = m.G23
	if v == cm {
		C = G
		goto g
	}
	goto f
Q:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bj + 1
ax:
	g = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if g == 0 {
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
F:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
ay:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
az:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+92))
	D = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = e
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if g == 0 {
		l = f
		n = 0
		o = D
		goto d
	}
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		l = f
		n = g
		o = D
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		l = f
		n = g
		o = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
	n = g
	o = D
	goto d
G:
	if g != 0 {
		goto aA
	}
	l = f
	n = 0
	o = D
	goto d
t:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto a
R:
	m.Env.PyException_SetCause(m, w, e)
	a = m.M
	cs = m.G6
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetObject(m, ct, w)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto a
	}
	bD = w
	goto t
}
func Fn10461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, af, bo, u, ag, N, ah, O, ai, bp, bq, P, aj, Q, ak int32
	var v, br, bs, bt, bu, bv, al, R, S, am, bw, an, ao, T, i, j int32
	var bx, by, bz, bA, ap, f, c, U, V, bB, aq, bC, bD, ar, w, as int32
	var at, au, av, aw, o, bE, ax, bF, bG, bH, ay, bI, bJ, az, bK, aA int32
	var aB, aC, aD, h, aE, aF, bL, bM, W, X, aG, aH, bN, x, y, p int32
	var Y, Z, g, aI, aJ, aa, d, e, bO, ab, aK, aL, aM, ac, aN, aO int32
	var aP, bP, z, A, B, aQ, aR, C, D, E, F, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, q, r, a1, a2, a3, ad, ae, a4, a5, a6, G, a7 int32
	var a8, a9, k, l, n, ba, bb, bc, bd, H, be, bf, I, bg, bh, s int32
	var J, bQ, bR, bS, K, bi, bj, L, bk, bl, bm, t int32
	var bT int64
	_, _, _ = bt, bH, bS
	bn = m.G0
	b = bn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	bT = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	if l3 == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto q
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto r
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 78945
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 29060
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+106516, b+16)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bm = m.G1
	Fn10311(m, bm+78921, 565, bm+2132)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 78945
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 29060
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+106516, b+48)
	a = m.M
	goto b
E:
	s = i + 2
	goto a
F:
	s = i + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if bB&16 == U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ar = 0
	w = m.Env.PyObject_VectorcallMethod(m, bD, b+72, int32(-2147483646), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if w != 0 {
		goto I
	}
	ad = ar
	ae = 572
t:
	a4 = ad
	a5 = 0
	a6 = ae
J:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	a9 = m.G1
	Fn10311(m, a9+78921, a6, a9+2132)
	a = m.M
	k = a4
	l = 0
	n = a5
u:
	if n == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		t = l
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		t = l
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		t = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	t = l
	goto d
v:
	al = (2 - l2) & 3
	if al == 0 {
		T = l2
		goto K
	}
	R = l2
	S = b + 88 + l2<<2
	am = al
L:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if bw == 0 {
		s = R
		goto a
	}
	an = R + 1
	ao = am + -1
	if ao != 0 {
		R = an
		S = S + 4
		am = ao
		goto L
	}
	T = an
K:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = T
	j = b + 88 + T<<2
M:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx == 0 {
		s = i
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if by != 0 {
		goto N
	}
	s = i + 1
	goto a
B:
	bu = m.G1
	bv = Fn10403(m, l3, ag, b+72, b+88, l2, u, bu+78945)
	a = m.M
	if bv < 0 {
		goto b
	}
	goto v
q:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	goto e
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	bp = m.G1
	bq = Fn10403(m, l3, ag, b+72, b+88, l2, u, bp+78945)
	a = m.M
	if bq < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto r
N:
	bz = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bz == 0 {
		goto E
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bA == 0 {
		goto F
	}
	ap = i + 4
	if ap != 2 {
		i = ap
		j = j + 16
		goto M
	}
	goto e
f:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		k = q
		l = a1
		n = r
		goto u
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	k = q
	l = a3
	n = r
	goto u
w:
	q = aZ
	r = a0
	goto f
x:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aZ = aW
	a0 = aX
	goto w
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bE = m.G5
	if c != bE {
		goto S
	}
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 21168
	bF = m.G4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, ax+106776, b)
	a = m.M
	ay = 0
	C = ay
	D = ay
	E = 575
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	a4 = C
	a5 = D
	a6 = E
	goto J
I:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		q = au
		r = au
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	o = 0
	if aw == o {
		aW = o
		aX = o
		aY = w
		goto x
	}
	q = o
	r = o
	goto f
T:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		aZ = d
		a0 = e
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		q = d
		r = e
		goto f
	}
	aW = d
	aX = e
	aY = g
	goto x
S:
	bI = m.G9
	bJ = m.G1
	if V == bI {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[247])))
	bK = m.G10
	if V != bK {
		goto V
	}
U:
	aA = m.Env.PyDict_Size(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		p = c
		Y = aA
		Z = 1
		goto y
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + aC
	p = c
	Y = aA
	Z = aC
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		g = p
		aI = Y
		aJ = Z
		goto z
	}
	ad = 0
	ae = 575
	goto t
z:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	d = aa
	e = aa
W:
	bO = Fn10439(m, g, aI, b+104, b+108, b+100, aJ)
	a = m.M
	switch bO + 1 {
	case 0:
		z = d
		A = e
		B = 575
		goto X
	case 1:
		goto T
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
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
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d == aM {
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
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	bP = m.Env.PyObject_SetItem(m, f, ab, ac)
	a = m.M
	if aP <= bP {
		d = ac
		e = ab
		goto W
	}
	z = ac
	A = ab
	B = 576
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		C = z
		D = A
		E = B
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		C = z
		D = A
		E = B
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	C = z
	D = A
	E = B
	goto m
A:
	g = h
	aI = 0
	aJ = aD
	goto z
V:
	if az == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aD = 0
	h = m.Env.PyObject_VectorcallMethod(m, az, b+72, int32(-2147483647), aD)
	a = m.M
	if h != 0 {
		goto Z
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	ad = aE
	ae = 575
	goto t
g:
	p = x
	Y = y
	Z = 0
	goto y
Y:
	bN = m.Env.PyObject_GetIter(m, c)
	a = m.M
	x = bN
	y = 0
	goto g
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = m.G13
	if aF == bL {
		goto A
	}
	bM = m.G11
	if aF == bM {
		goto A
	}
	W = m.Env.PyObject_GetIter(m, h)
	a = m.M
	X = 0
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		x = W
		y = X
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		x = W
		y = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = W
	y = X
	goto g
}
func Fn11049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a8, b, a9, K, L, R, N, ba, bb, n, D, bc, bd, be, E int32
	var S, k, q, bf, bg, e, T, bh, U, bi, V, bj, F, bk, bl, bm int32
	var W, X, bn, r, Y, bo, bp, c, Z, aa, ab, ac, ad, bq, ae, br int32
	var af, bs, bt, f, ag, ah, ai, bu, bv, d, aj, O, ak, al, am, bw int32
	var an, bx, ao, by, bz, j, ap, bA, aq, bB, ar, bC, bD, as, G, at int32
	var bE, au, bF, av, H, aw, bG, ax, ay, o, bH, bI, az, aA, aB, aC int32
	var aD, aE, aF, p, aG, bJ, w, bK, bL, bM, bN, bO, x, aH, aI, bP int32
	var bQ, aJ, aK, aL, bR, aM, bS, aN, aO, y, I, aP, aQ, bT, aR, bU int32
	var bV, s, t, u, v, aS, aT, aU, aV, aW, aX, g, h, i, aY, z int32
	var A, B, aZ, a0, a1, a2, a3, a4, l, J, a5, a6, a7, C int32
	var bW, P int64
	_, _, _ = be, bm, bH
	Q = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a9 = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == Q {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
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
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 50458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 107136
	bk = m.G16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, F+106516, b)
	a = m.M
b:
	a7 = m.G1
	Fn10742(m, a7+50430, 852, a7+3421)
	a = m.M
	C = 0
d:
	m.G0 = b + 64
	return C
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		C = l
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		C = l
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		C = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = l
	goto d
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if z == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if A == 0 {
		l = B
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		l = B
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		l = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = B
	goto c
a:
	aY = m.G1
	Fn10742(m, aY+50430, i, aY+3421)
	a = m.M
	z = g
	A = h
	B = 0
	goto l
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	g = aU
	h = aV
	i = aX
	goto a
e:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		g = s
		h = t
		i = v
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		g = s
		h = t
		i = v
		goto a
	}
	aU = s
	aV = t
	aW = u
	aX = v
	goto n
g:
	I = 860
	aP = m.G1
	Fn10742(m, aP+35592, I, aP+3421)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	bT = m.G9
	if 1073741823 < aQ {
		s = c
		t = d
		u = bT
		v = I
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	bU = m.G9
	if aR != 0 {
		s = c
		t = d
		u = bU
		v = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bV = m.G9
	s = c
	t = d
	u = bV
	v = I
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
z:
	bJ = m.G2
	w = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[253])))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[254])))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[255])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[256])))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[257])))
	x = Fn10942(m, bK, bJ+6103, bL, p, bM, bN, bO)
	a = m.M
	if x == 0 {
		y = p
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[258])))
	aJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aL {
		goto q
	}
	bR = m.G9
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM
	if aM != 0 {
		goto q
	}
	bS = m.G9
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aK != 0 {
		z = c
		A = d
		B = aK
		goto l
	}
	g = c
	h = d
	i = 860
	goto a
A:
	aF = m.G1
	Fn10742(m, aF+50430, 854, aF+3421)
	a = m.M
	l = q
	goto c
s:
	if r != 0 {
		goto B
	}
	Y = 0
	s = Y
	t = Y
	u = e
	v = 856
	goto e
C:
	bn = m.Env.PyObject_GetAttr(m, k, U)
	a = m.M
	r = bn
	goto s
D:
	if n == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	q = 0
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[249])))
	e = Fn10727(m, bg, q, q, q, q)
	a = m.M
	if e == q {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
E:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[250])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if V == 0 {
		goto C
	}
	bj = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, U)
	a = m.M
	r = bj
	goto s
j:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	k = E
	goto h
k:
	N = 0
	ba = m.G1
	bb = Fn10931(m, l3, l1+l2<<2, b+56, N, b+52, l2, K, ba+50458, N)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb < N {
		goto D
	}
	if l2 != 0 {
		k = n
		goto h
	}
	if n != 0 {
		k = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 50458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 107136
	bc = m.G16
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, D+106516, b+32)
	a = m.M
	goto b
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	ad = 0
	if c == 0 {
		g = 0
		h = ad
		i = 856
		goto a
	}
	bq = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[250])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if af == 0 {
		goto H
	}
	bs = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = bs
I:
	ag = 857
	if f == 0 {
		g = c
		h = ad
		i = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
J:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	O = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		al = O
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
K:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if d != 0 {
		goto L
	}
	g = c
	h = 0
	i = ag
	goto a
H:
	bt = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = bt
	goto I
L:
	bw = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[259])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ao == 0 {
		goto M
	}
	by = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	j = by
N:
	ap = 858
	if j == 0 {
		g = c
		h = d
		i = ap
		goto a
	}
	bA = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[259])))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ar == 0 {
		goto O
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, k, aq, j)
	a = m.M
	as = bC
P:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if as < 0 {
		goto Q
	}
	if 1073741823 < G {
		goto v
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bE = m.G9
	au = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < au {
		goto R
	}
	bF = m.G9
	*(*int32)(unsafe.Add(a, uint32(bF))) = au + 1
R:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[260])))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[261])))
	if aw < 1 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bG != 28 {
		goto w
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[261]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+1017588+ay<<2)+3976))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(o))) = P
	bH = m.Env.PyObject_Init(m, o, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
	goto o
M:
	bz = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	j = bz
	goto N
O:
	bD = m.Env.PyObject_SetAttr(m, k, aq, j)
	a = m.M
	as = bD
	goto P
Q:
	if 1073741823 < G {
		g = c
		h = d
		i = ap
		goto a
	}
	aD = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	aE = 858
	if aD != 0 {
		g = c
		h = d
		i = aE
		goto a
	}
	aU = c
	aV = d
	aW = j
	aX = aE
	goto n
w:
	bI = *(*int32)(unsafe.Add(a, uint32(H)+152))
	az = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if az != 0 {
		p = az
		goto o
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		y = aA
		goto g
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	y = aC
	goto g
}
func Fn12003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bt, u, b, bu, bv, aj, K, bw, bx, by, t, bz, v, ak, al, e int32
	var am, an, ao, ap, k, aq, bA, bB, ar, as, at, w, L, bC, au, N int32
	var O, P, av, aw, bD, bE, Q, ax, bF, ay, R, az, aA, aB, aC, aD int32
	var bG, bH, bI, bJ, bK, aE, c, x, aF, S, g, bL, bM, aG, bN, T int32
	var aH, U, aI, V, aJ, W, aK, aL, X, y, aM, aN, bO, aO, Y, bP int32
	var aP, bQ, aQ, bR, bS, bT, bU, f, z, A, bV, aR, Z, bW, aS, bX int32
	var bY, d, aT, bZ, b0, l, aa, aU, aV, aW, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, ab, aX, b9, aY, ac, aZ, a0, a1, a2, B, ad, a3, ca, a4 int32
	var ae, a5, cb, a6, C, a7, a8, a9, ba, cc, n, h, bb, bc, bd, be int32
	var bf, bg, bh, bi, D, af, bj, cd, bk, ag, bl, ce, bm, E, bn, bo int32
	var F, G, H, bp, i, j, ah, o, p, q, r, s, ai, cf, bq, I int32
	var J int32
	var cg, ch, br, bs int64
	var ci float64
	_ = bK
	bt = m.G0
	u = bt - 16
	m.G0 = u
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bu {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		J = 0
	}
g:
	m.G0 = u + 16
	return J
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11810(m, l0)
	a = m.M
	J = I
	goto g
b:
	Fn11758(m, s)
	a = m.M
	Fn11758(m, r)
	a = m.M
	Fn11758(m, o)
	a = m.M
	Fn11758(m, q)
	a = m.M
	ai = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cf == ai {
		I = ai
		goto d
	}
	bq = m.G1
	Fn12007(m)
	a = m.M
	Fn11799(m, bq+72275, p, bq+1278)
	a = m.M
	I = ai
	goto d
a:
	ah = 0
	o = ah
	p = i
	q = j
	r = ah
	s = ah
	goto b
e:
	bp = 0
	o = bp
	p = F
	q = G
	r = bp
	s = H
	goto b
l:
	i = 178
	j = 0
	goto a
m:
	S = aE
	g = aF
n:
	switch S {
	case 0:
		goto B
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aX {
		aY = ab
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = b9
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	S = 0
	goto n
D:
	bG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	bH = m.G1
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+38511, u)
	a = m.M
	i = 172
	j = t
	goto a
A:
	if l2 == 0 {
		goto l
	}
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		I = aB
		goto d
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	I = aD
	goto d
z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	if l2 != 0 {
		goto E
	}
	F = 175
	G = aw
	H = av
	goto e
y:
	bv = m.G5
	if l2 == bv {
		goto F
	}
	aj = 161
	K = 0
	if l2 == K {
		i = aj
		j = K
		goto a
	}
	bw = m.G1
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.Env.PyErr_SetString(m, by, bw+38801)
	a = m.M
	i = aj
	j = K
	goto a
F:
	t = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = m.Env.PyObject_GetIter(m, bz)
	a = m.M
	if v == 0 {
		i = 171
		j = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	ak = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	if al == 0 {
		goto D
	}
	e = m.T0[al].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if e == 0 {
		Fn12005(m)
		a = m.M
		i = 172
		j = t
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = m.G11
	if aq == bA {
		goto I
	}
	bB = m.G13
	if aq != bB {
		goto J
	}
I:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if ar <= 1073741823 {
		goto K
	}
	N = k
	O = 0
	P = 0
q:
	aE = 0
	c = N
	x = O
	aF = P
	goto m
J:
	at = 173
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w == 0 {
		i = at
		j = t
		goto a
	}
	L = 0
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	if au == L {
		o = L
		p = at
		q = t
		r = L
		s = w
		goto b
	}
	N = w
	O = au
	P = -1
	goto q
K:
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
	as = 0
	N = k
	O = as
	P = as
	goto q
E:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		ay = Q
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = bF
L:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	aE = 1
	c = av
	x = bE
	aF = bD
	goto m
M:
	S = 1
	g = X
	goto n
h:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bd = 0
	be = Fn12006(m, f, h)
	a = m.M
	if bd <= be {
		goto N
	}
	o = bd
	p = z
	q = h
	r = f
	s = c
	goto b
c:
	if n == 0 {
		o = d
		p = z
		q = A
		r = f
		s = c
		goto b
	}
	h = n
	goto h
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV != 0 {
		goto P
	}
	ba = a9
Q:
	cc = m.Env.PyLong_FromLong(m, ba+1)
	a = m.M
	n = cc
	goto c
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a3 {
		a4 = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a3 + 1
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a4 = ca
R:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a4
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a5 {
		a6 = ae
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a5 + 1
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = cb
S:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = a6
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	J = B
	goto g
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	if x != 0 {
		goto U
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bL != bM {
		goto V
	}
	if aG <= g {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bN+g<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if aH < 1073741824 {
		V = T
		aJ = aH
		goto u
	}
	W = T
v:
	aL = W
	X = g + 1
W:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	if y == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[262])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aP == 0 {
		goto X
	}
	bQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, Y, aO)
	a = m.M
	f = bQ
Y:
	z = 174
	A = 0
	if f == A {
		F = z
		G = A
		H = c
		goto e
	}
	bV = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[262])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aS == 0 {
		goto Z
	}
	bX = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, Z, aR)
	a = m.M
	d = bX
aa:
	if d != 0 {
		goto ab
	}
	o = 0
	p = z
	q = A
	r = f
	s = c
	goto b
X:
	bU = m.Env.PyObject_GetAttr(m, Y, aO)
	a = m.M
	f = bU
	goto Y
ac:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto f
	}
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn11822(m, aQ, bS)
	a = m.M
	if bT != 0 {
		goto T
	}
	F = 173
	G = 0
	H = c
	goto e
U:
	aK = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aK == 0 {
		goto ac
	}
	aL = aK
	X = g
	goto W
u:
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
	W = V
	goto v
V:
	if aG <= g {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+g<<2+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		W = U
		goto v
	}
	V = U
	aJ = aI
	goto u
Z:
	bY = m.Env.PyObject_GetAttr(m, Z, aR)
	a = m.M
	d = bY
	goto aa
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bZ = m.G27
	b0 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[263])))
	if aT != bZ {
		goto ad
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa&1 == 0 {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		h = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aU + 1
	h = l
	goto h
ad:
	b6 = m.G25
	if aT != b6 {
		goto af
	}
	ci = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b7 = m.Env.PyFloat_FromDouble(m, base.F64_add(ci, float64(1)))
	a = m.M
	n = b7
	goto c
ae:
	aV = aa & 2
	aW = int32(uint32(aa) >> 3)
	if aW == 1 {
		goto O
	}
	if aW != 2 {
		goto ag
	}
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	br = cg<<30 | ch
	if aV != 0 {
		goto ah
	}
	bs = br
ai:
	b1 = m.Env.PyLong_FromLongLong(m, bs+1)
	a = m.M
	n = b1
	goto c
ag:
	b2 = m.G27
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	n = b5
	goto c
ah:
	bs = 0 - br
	goto ai
af:
	b8 = m.Env.PyNumber_Add(m, d, l)
	a = m.M
	n = b8
	goto c
P:
	ba = 0 - a9
	goto Q
N:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if be == 0 {
		goto M
	}
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		F = 175
		G = 0
		H = c
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bj {
		bk = af
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bj + 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = cd
aj:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bk
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bl {
		bm = ag
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl + 1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = ce
ak:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = D
	goto g
}
func Fn12196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a3, b, a4, F, G, P, a5, a6, j, B, a7, a8, a9, C, Q int32
	var c, ba, R, bb, S, bc, D, bd, be, bf, T, U, bg, f, V, bh int32
	var H, bi, v, W, X, bj, bk, bl, Y, g, bm, bn, I, J, Z, aa int32
	var ab, ac, w, ad, n, ae, bo, bp, o, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, bq, ap, br, aq, bs, bt, e, ar, bu, K, bv, x, as int32
	var at, bw, bx, by, au, h, bz, bA, L, N, av, aw, ax, ay, y, az int32
	var p, aA, bB, bC, q, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, bD, aN, bE, aO, bF, bG, d, bH, bI, bJ, bK, aP, aQ, aR, aS int32
	var aT, bL, bM, z, aU, r, s, k, aV, aW, t, u, aX, aY, l, aZ int32
	var i, E, a0, a1, a2, A int32
	var bN int64
	_, _ = a9, bf
	O = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	a4 = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == O {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 54438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 107136
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+106516, b)
	a = m.M
a:
	a2 = m.G1
	Fn11799(m, a2+54416, 1551, a2+1278)
	a = m.M
	A = 0
c:
	m.G0 = b + 64
	return A
l:
	if f != 0 {
		goto E
	}
	l = 1561
b:
	aZ = m.G1
	Fn11799(m, aZ+54416, l, aZ+1278)
	a = m.M
	i = 0
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		A = i
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		A = i
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		A = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	A = i
	goto c
F:
	bg = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	f = bg
	goto l
G:
	if j == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	ba = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[265])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if S == 0 {
		goto F
	}
	bc = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	f = bc
	goto l
j:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto f
k:
	a5 = m.G1
	a6 = Fn11985(m, l3, l1+l2<<2, b+56, b+52, l2, F, a5+54438)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto G
	}
	if l2 != 0 {
		c = j
		goto f
	}
	if j != 0 {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 54438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107136
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+106516, b+32)
	a = m.M
	goto a
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
E:
	V = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[266])))
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[267])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if v == 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		g = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	g = v
m:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = m.G32
	if bm == bn {
		goto K
	}
	w = g
	ad = b + 60
	n = 0
	ae = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	o = Fn11792(m, w, ad, ae)
	a = m.M
	if n == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	aj = 1561
	if o != 0 {
		goto M
	}
	r = aj
	s = 0
	k = f
e:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if s == 0 {
		l = r
		goto b
	}
	t = r
	u = s
h:
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		l = t
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		l = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	goto b
p:
	r = 1561
	s = 0
	k = f
	goto e
J:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto N
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, X, bk)
	a = m.M
	if bl == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Y = Fn11806(m, H)
	a = m.M
	if Y == 0 {
		goto p
	}
	g = Y
	goto m
K:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
O:
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
P:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	w = I
	ad = b + 56
	n = J
	ae = 2
	goto L
M:
	ak = m.Env.PySequence_Contains(m, o, f)
	a = m.M
	if ak < 0 {
		r = aj
		s = o
		k = f
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if ak != 1 {
		goto t
	}
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[269])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto Q
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	e = bs
R:
	if e != 0 {
		goto S
	}
	l = 1562
	goto b
t:
	bD = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[270])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aO == 0 {
		goto T
	}
	bF = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	d = bF
U:
	if d != 0 {
		goto V
	}
	l = 1563
	goto b
Q:
	bt = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	e = bt
	goto R
S:
	ar = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[266])))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[267])))
	bv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bu, K, bv)
	a = m.M
	if x == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		h = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = as + 1
	h = x
u:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = m.G32
	if bz == bA {
		goto X
	}
	y = h
	az = b + 60
	p = 0
	aA = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bC
	q = Fn11792(m, y, az, aA)
	a = m.M
	if p == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if q != 0 {
		goto Z
	}
	t = 1562
	u = e
	goto h
W:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bw = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, at, bx)
	a = m.M
	if by != 0 {
		goto aa
	}
	t = 1562
	u = e
	goto h
w:
	au = Fn11806(m, K)
	a = m.M
	if au != 0 {
		h = au
		goto u
	}
	t = 1562
	u = e
	goto h
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
X:
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	y = L
	az = b + 56
	p = N
	aA = 2
	goto Y
Z:
	aF = m.Env.PySequence_Contains(m, q, e)
	a = m.M
	if !(0 <= aF) {
		r = 1562
		s = e
		k = q
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if aF != 1 {
		goto t
	}
	aK = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		i = aK
		goto d
	}
	aM = m.G14
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	i = aM
	goto d
T:
	bG = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	d = bG
	goto U
V:
	bH = m.G26
	if d == bH {
		goto A
	}
	bI = m.G14
	if d == bI {
		goto A
	}
	bJ = m.G5
	if d != bJ {
		goto ad
	}
A:
	bK = m.G26
	aR = base.B2i32(d == bK)
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	bL = m.G26
	bM = m.G14
	if aR != 0 {
		goto af
	}
	z = bL
ag:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		i = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aU + 1
	i = z
	goto d
ad:
	aP = 0
	aQ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aP <= aQ {
		aR = aQ
		goto ae
	}
	r = 1563
	s = aP
	k = d
	goto e
af:
	z = bM
	goto ag
}
func Fn12204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, u, P, z, Q, A, R, aT, aU, B, S, C, T int32
	var v, aV, aW, aX, aY, aZ, U, D, E, V, a0, W, X, F, i, j int32
	var a1, a2, a3, a4, Y, a5, Z, c, k, a6, aa, a7, a8, e, ab, ac int32
	var a9, ba, d, ad, G, ae, af, ag, bb, bc, bd, be, ah, ai, aj, ak int32
	var bf, H, bg, al, bh, bi, bj, bk, l, o, bl, bm, p, am, an, I int32
	var ao, ap, aq, bn, J, ar, bo, bp, h, bq, as, br, bs, bt, bu, n int32
	var bv, bw, q, at, au, K, av, aw, ax, r, ay, az, aA, bx, aB, by int32
	var bz, L, bA, bB, aC, bC, aD, bD, bE, bF, bG, N, aE, aF, aG, f int32
	var aH, g, aI, aJ, aK, aL, s, w, bH, bI, bJ, x, aM, aN, y, aO int32
	var aP, aQ, t int32
	var bK int64
	_, _ = aX, bJ
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 12386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+106516, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn11799(m, aQ+12368, 1761, aQ+1278)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 12386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29060
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, w+106516, b+32)
	a = m.M
	goto d
z:
	s = i + 2
	goto b
A:
	s = i + 3
	goto b
g:
	a5 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[273])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aa == 0 {
		goto B
	}
	a7 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, k, Z)
	a = m.M
	e = a7
C:
	ab = 1777
	if e == 0 {
		f = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	G = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		af = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto j
	}
	af = ae
E:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if d == 0 {
		f = ab
		goto a
	}
	bb = m.G26
	if d == bb {
		goto m
	}
	bc = m.G14
	if d == bc {
		goto m
	}
	bd = m.G5
	if d != bd {
		goto F
	}
m:
	be = m.G26
	ai = base.B2i32(d == be)
G:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if ai != 0 {
		goto H
	}
	bf = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[275])))
	bg = m.G5
	if H == bg {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+84))
	bi = m.G33
	if al == bi {
		goto o
	}
	if bh&268435456 == 0 {
		goto o
	}
I:
	bj = m.Env.PyNumber_Remainder(m, H, c)
	a = m.M
	l = bj
J:
	o = 1778
	if l == 0 {
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bl = m.G34
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	p = Fn11792(m, bm, b+68, -2147483647)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if p == 0 {
		f = o
		goto a
	}
	I = 0
	Fn11833(m, p, I, I, I)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		f = o
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = o
a:
	aH = m.G1
	Fn11799(m, aH+12368, f, aH+1278)
	a = m.M
K:
	g = 0
c:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if c == 0 {
		t = g
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		t = g
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		t = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = g
	goto f
r:
	U = (2 - l2) & 3
	if U == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	V = U
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		s = D
		goto b
	}
	W = D + 1
	X = V + -1
	if X != 0 {
		D = W
		E = E + 4
		V = X
		goto M
	}
	F = W
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = F
	j = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		s = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto O
	}
	s = i + 1
	goto b
w:
	aY = m.G1
	aZ = Fn11985(m, l3, P, b+64, b+56, l2, u, aY+12386)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn11985(m, l3, P, b+64, b+56, l2, u, aT+12386)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto A
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto N
	}
	goto g
B:
	a8 = m.Env.PyObject_GetAttr(m, k, Z)
	a = m.M
	e = a8
	goto C
T:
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
	aG = m.G1
	Fn11799(m, aG+12368, 1777, aG+1278)
	a = m.M
	goto K
F:
	ah = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ah < 0 {
		goto T
	}
	ai = ah
	goto G
H:
	aq = m.Env.PyObject_Size(m, c)
	a = m.M
	if aq != -1 {
		goto U
	}
	f = 1781
	goto a
o:
	bk = m.Env.PyUnicode_Format(m, H, c)
	a = m.M
	l = bk
	goto J
U:
	if aq < 5 {
		goto V
	}
	bn = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[276])))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		h = J
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[276])))
	h = bp
W:
	bq = m.G5
	if h == bq {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(as)+84))
	bs = m.G33
	if as == bs {
		goto t
	}
	if br&268435456 == 0 {
		goto t
	}
X:
	bt = m.Env.PyNumber_Remainder(m, h, c)
	a = m.M
	n = bt
Y:
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bv = m.G34
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	q = Fn11792(m, bw, b+68, -2147483647)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if q == 0 {
		goto h
	}
	K = 0
	Fn11833(m, q, K, K, K)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	ax = m.G1
	Fn11799(m, ax+12368, 1783, ax+1278)
	a = m.M
	r = 0
	if h == r {
		g = r
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		g = r
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		g = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = r
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aA = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	aB = b + 68
	by = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[278])))
	bz = m.G27
	L = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if by != L {
		goto Z
	}
	aC = 24
aa:
	bC = m.G27
	aD = *(*int32)(unsafe.Add(a, uint32(bC+aC)))
	if aD == 0 {
		goto v
	}
	bD = m.G27
	bE = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, bD, aB, -2147483646, 0)
	a = m.M
	N = bE
ab:
	if N != 0 {
		g = N
		goto c
	}
	f = 1785
	goto a
t:
	bu = m.Env.PyUnicode_Format(m, h, c)
	a = m.M
	n = bu
	goto Y
v:
	bF = m.G27
	bG = m.Env.PyObject_VectorcallDict(m, bF, aB, int32(-2147483646), int32(0))
	a = m.M
	N = bG
	goto ab
Z:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bA&8 == 0 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)+28))
	aC = bB
	goto aa
}
func Fn12250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bf, b, c, bg, bh, ad, J, bi, bj, bk, bl, ae, K, bm, af int32
	var bn, bo, e, bp, bq, ag, ah, ai, br, L, y, aj, z, ak, bs, al int32
	var N, bt, am, bu, bv, d, bw, bx, O, an, ao, P, A, Q, ap, j int32
	var aq, by, bz, p, R, ar, as, at, bA, bB, bC, bD, bE, bF, bG, bH int32
	var au, S, bI, T, av, aw, ax, bJ, q, n, k, ay, bK, bL, r, U int32
	var az, aA, aB, bM, bN, bO, bP, bQ, bR, bS, bT, aC, aD, bU, s, t int32
	var aE, bV, bW, bX, V, bY, bZ, aF, b0, aG, b1, b2, b3, b4, o, aH int32
	var aI, aJ, aK, W, B, u, b5, C, aL, aM, f, w, x, aN, b6, b7 int32
	var b8, aO, b9, ca, aP, cb, cc, X, D, aQ, aR, v, aS, cd, ce, cf int32
	var aT, Y, aU, aV, E, aW, aX, aY, aZ, a0, a1, a2, Z, a3, F, G int32
	var g, h, i, H, a4, a5, a6, a7, a8, a9, l, aa, cg, ba, I, ab int32
	var ch, ci, bb, bc, cj, ck, bd, be int64
	var cl, cm float64
	ac = 0
	bf = m.G0
	b = bf - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bg {
	case 0:
		goto A
	case 1:
		goto B
	default:
		ab = ac
	}
p:
	m.G0 = b + 16
	return ab
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11810(m, l0)
	a = m.M
	ab = I
	goto p
a:
	aa = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cg == aa {
		I = aa
		goto e
	}
	ba = m.G1
	Fn12007(m)
	a = m.M
	Fn11799(m, ba+15415, l, ba+1278)
	a = m.M
	I = aa
	goto e
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		l = g
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		l = g
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		l = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = g
	goto a
f:
	g = F
	h = G
	i = 0
	goto b
j:
	a3 = 0
	g = Z
	h = a3
	i = a3
	goto b
g:
	x = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if x != 0 {
		goto C
	}
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto q
	}
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = Fn11822(m, aN, b7)
	a = m.M
	if b8 != 0 {
		goto D
	}
	g = 2355
	h = 0
	i = f
	goto b
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bK = m.G27
	bL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[263])))
	if ay != bK {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if U&1 == 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		t = r
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	t = r
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aE = b + 4
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[278])))
	bX = m.G41
	V = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if bW != V {
		goto G
	}
	aF = 24
H:
	b0 = m.G41
	aG = *(*int32)(unsafe.Add(a, uint32(b0+aF)))
	if aG == 0 {
		goto s
	}
	b1 = m.G41
	b2 = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b1, aE, -2147483646, 0)
	a = m.M
	o = b2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	W = 2355
	B = 0
	if o == B {
		F = W
		G = B
		goto f
	}
	u = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if u == 0 {
		F = W
		G = B
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b5)+112))
	if C == 0 {
		g = W
		h = B
		i = u
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		f = u
		w = C
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		f = u
		w = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = u
	w = C
	goto g
c:
	if q != 0 {
		n = q
		goto k
	}
	Z = 2355
	goto j
J:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as != 0 {
		goto K
	}
	ax = aw
L:
	bJ = m.Env.PyLong_FromLong(m, ax+1)
	a = m.M
	q = bJ
	goto c
M:
	T = 2354
	if 1073741823 < P {
		l = T
		goto a
	}
	av = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = T
	goto a
B:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	if l2 == S {
		goto N
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = au
	w = bI
	goto g
A:
	bh = m.G5
	if l2 == bh {
		goto O
	}
	ad = 2346
	J = 0
	if l2 == J {
		F = ad
		G = J
		goto f
	}
	bi = m.G1
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+38801)
	a = m.M
	F = ad
	G = J
	goto f
O:
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[265])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if af == 0 {
		goto P
	}
	bn = m.T0[af].(func(*base.Module, int32, int32) int32)(m, K, ae)
	a = m.M
	e = bn
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		goto R
	}
	l = 2353
	goto a
P:
	bo = m.Env.PyObject_GetAttr(m, K, ae)
	a = m.M
	e = bo
	goto Q
R:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G27
	if bp != bq {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag <= 1073741823 {
		goto T
	}
	z = e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[269])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if am == ak {
		goto U
	}
	bu = m.T0[am].(func(*base.Module, int32, int32) int32)(m, N, al)
	a = m.M
	d = bu
V:
	if d != 0 {
		goto W
	}
	Z = 2354
	goto j
v:
	if 1073741823 < L {
		z = y
		goto l
	}
	aj = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		z = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = y
	goto l
S:
	ai = m.Env.PyNumber_Long(m, e)
	a = m.M
	if ai != 0 {
		goto X
	}
	Z = 2353
	goto j
T:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	L = ah
	y = e
	goto v
X:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	L = br
	y = ai
	goto v
U:
	bv = m.Env.PyObject_GetAttr(m, N, al)
	a = m.M
	d = bv
	goto V
W:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G27
	if bw != bx {
		goto Y
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O <= 1073741823 {
		goto Z
	}
	A = O
	Q = d
w:
	if 1073741823 < A {
		goto x
	}
	ap = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = m.G27
	bz = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[263])))
	if aq != by {
		goto aa
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&1 == 0 {
		goto ab
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		n = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	n = p
	goto k
Y:
	ao = m.Env.PyNumber_Long(m, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao == 0 {
		goto M
	}
	A = P
	Q = ao
	goto w
Z:
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	A = an
	Q = d
	goto w
aa:
	bF = m.G25
	if aq != bF {
		goto ac
	}
	cl = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bG = m.Env.PyFloat_FromDouble(m, base.F64_add(cl, float64(1)))
	a = m.M
	q = bG
	goto c
ab:
	as = R & 2
	at = int32(uint32(R) >> 3)
	if at == 1 {
		goto J
	}
	if at != 2 {
		goto ad
	}
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	bb = ch<<30 | ci
	if as != 0 {
		goto ae
	}
	bc = bb
af:
	bA = m.Env.PyLong_FromLongLong(m, bc+1)
	a = m.M
	q = bA
	goto c
ad:
	bB = m.G27
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, j, p)
	a = m.M
	q = bE
	goto c
ae:
	bc = 0 - bb
	goto af
ac:
	bH = m.Env.PyNumber_Add(m, j, p)
	a = m.M
	q = bH
	goto c
N:
	g = 2356
	h = S
	i = au
	goto b
K:
	ax = 0 - aw
	goto L
d:
	if s != 0 {
		t = s
		goto r
	}
	g = 2355
	h = n
	i = 0
	goto b
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aA != 0 {
		goto ah
	}
	aD = aC
ai:
	bU = m.Env.PyLong_FromLong(m, aD+1)
	a = m.M
	s = bU
	goto d
E:
	bR = m.G25
	if ay != bR {
		goto aj
	}
	cm = *(*float64)(unsafe.Add(a, uint32(k)+8))
	bS = m.Env.PyFloat_FromDouble(m, base.F64_add(cm, float64(1)))
	a = m.M
	s = bS
	goto d
F:
	aA = U & 2
	aB = int32(uint32(U) >> 3)
	if aB == 1 {
		goto ag
	}
	if aB != 2 {
		goto ak
	}
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	bd = cj<<30 | ck
	if aA != 0 {
		goto al
	}
	be = bd
am:
	bM = m.Env.PyLong_FromLongLong(m, be+1)
	a = m.M
	s = bM
	goto d
ak:
	bN = m.G27
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, k, r)
	a = m.M
	s = bQ
	goto d
al:
	be = 0 - bd
	goto am
aj:
	bT = m.Env.PyNumber_Add(m, k, r)
	a = m.M
	s = bT
	goto d
ah:
	aD = 0 - aC
	goto ai
s:
	b3 = m.G41
	b4 = m.Env.PyObject_VectorcallDict(m, b3, aE, int32(-2147483646), int32(0))
	a = m.M
	o = b4
	goto I
G:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+85)))
	if bY&8 == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+28))
	aF = bZ
	goto H
q:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		I = a0
		goto e
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	I = a2
	goto e
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	aO = m.G5
	if x == aO {
		X = aO
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = m.G27
	if b9 == ca {
		X = x
		goto m
	}
	aP = 0
	cb = Fn12115(m, b+12)
	a = m.M
	if aP <= cb {
		goto an
	}
	g = 2355
	h = aP
	i = f
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	if D == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	aT = 0
	Y = m.Env.PyObject_VectorcallMethod(m, cf, b, int32(-2147483646), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if Y != 0 {
		goto ap
	}
	g = 2356
	h = aT
	i = f
	goto b
an:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = cc
	goto m
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ab = Y
	goto p
}
