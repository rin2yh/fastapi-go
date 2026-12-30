//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p81"
	"unsafe"
)

func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, ba, c, bb, C, D, L, bc, bd, o, v, be, bf, bg, w, N int32
	var b, O, x, bh, bi, bj, P, Q, E, R, bk, bl, g, S, T, U int32
	var bm, bn, bo, bp, V, W, X, Y, F, Z, bq, br, h, aa, ab, bs int32
	var bt, bu, bv, ac, ad, ae, af, ag, bw, G, ah, bx, by, i, ai, aj int32
	var ak, bz, bA, bB, bC, al, am, an, bD, bE, bF, bG, bH, bI, bJ, l int32
	var bK, ao, bL, ap, bM, bN, e, aq, ar, as, bO, at, bP, au, bQ, bR int32
	var av, bS, aw, ax, n, ay, az, bT, aA, bU, aB, bV, bW, f, aC, aD int32
	var bX, aE, bY, aF, bZ, b0, aG, b1, aH, aI, y, aJ, aK, aL, aM, b2 int32
	var b3, b4, k, H, aN, aO, aP, aQ, aR, I, aS, b5, b6, j, aT, aU int32
	var b7, b8, b9, ca, aV, p, q, aW, aX, aY, aZ, a0, cb, z, cc, a1 int32
	var a2, a3, cd, ce, cf, cg, ch, ci, cj, a4, a5, d, a6, J, a7, s int32
	var r, ck, A, t, B, a8, a9, u int32
	var cl int64
	_, _, _, _ = bg, bj, bH, ch
	K = 0
	ba = m.G0
	c = ba - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = K
	bb = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = cl
	if l3 == K {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + 52771
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x + 95378
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, x+94797, c+32)
	a = m.M
c:
	a9 = m.G1
	Fn481(m, a9+52759, 360, a9+2093)
	a = m.M
	u = 0
f:
	m.G0 = c + 96
	return u
g:
	if 1073741823 < A {
		u = t
		goto f
	}
	a8 = A + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		u = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = t
	goto f
d:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	A = ck
	t = s
	B = r
	goto g
a:
	a6 = m.G1
	Fn481(m, a6+52759, d, a6+2093)
	a = m.M
	J = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if a7 == J {
		u = J
		goto f
	}
	s = J
	r = a7
	goto d
G:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if O < 2 {
		z = E
		goto k
	}
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
H:
	R = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	g = m.Env.PyObject_VectorcallMethod(m, bl, c+88, int32(-2147483646), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	U = 363
	if g == 0 {
		d = U
		goto a
	}
	bm = m.G12
	if g == bm {
		goto m
	}
	bn = m.G11
	if g == bn {
		goto m
	}
	bo = m.G5
	if g != bo {
		goto I
	}
m:
	bp = m.G12
	W = base.B2i32(g == bp)
J:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if W == 0 {
		G = F
		goto K
	}
	if 1073741823 < F {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
L:
	Z = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	h = m.Env.PyObject_VectorcallMethod(m, br, c+88, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if h == 0 {
		d = U
		goto a
	}
	bs = m.G12
	if h == bs {
		goto p
	}
	bt = m.G11
	if h == bt {
		goto p
	}
	bu = m.G5
	if h != bu {
		goto M
	}
p:
	bv = m.G12
	ae = base.B2i32(h == bv)
N:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if ae != 0 {
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	G = bw
K:
	if 1073741823 < G {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
P:
	ah = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	i = m.Env.PyObject_VectorcallMethod(m, by, c+88, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	ak = 365
	if i == 0 {
		d = ak
		goto a
	}
	bz = m.G12
	if i == bz {
		goto s
	}
	bA = m.G11
	if i == bA {
		goto s
	}
	bB = m.G5
	if i != bB {
		goto Q
	}
s:
	bC = m.G12
	aP = base.B2i32(i == bC)
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if aP == 0 {
		z = I
		goto k
	}
	if 1073741823 < I {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
S:
	aS = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	j = m.Env.PyObject_VectorcallMethod(m, b6, c+88, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if j == 0 {
		d = ak
		goto a
	}
	b7 = m.G12
	if j == b7 {
		goto v
	}
	b8 = m.G11
	if j == b8 {
		goto v
	}
	b9 = m.G5
	if j != b9 {
		goto T
	}
v:
	ca = m.G12
	aY = base.B2i32(j == ca)
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if aY != 0 {
		goto V
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	z = cb
k:
	if z <= 1073741823 {
		goto W
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	A = cc
	t = b
	B = b
	goto g
X:
	if o == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
h:
	O = m.Env.PyObject_Size(m, b)
	a = m.M
	if O != -1 {
		goto G
	}
	d = 362
	goto a
i:
	if l2 != 1 {
		goto F
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = w
	b = w
	goto h
j:
	bc = m.G1
	bd = Fn569(m, l3, l1+l2<<2, c+88, c+84, l2, C, bc+52771)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bd < 0 {
		goto X
	}
	if l2 != 0 {
		b = o
		goto h
	}
	if o != 0 {
		b = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v + 52771
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v + 95378
	be = m.G10
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, v+94797, c+64)
	a = m.M
	goto c
E:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < L {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = L + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = D
	goto j
W:
	a5 = z + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	A = a5
	t = b
	B = b
	goto g
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if a2 == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 != 0 {
		goto ab
	}
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	ce = m.G1
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, ce+58379, c)
	a = m.M
	d = 366
	goto a
e:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		d = p
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = p
	goto a
b:
	H = 364
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		d = H
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = H
	goto a
x:
	b2 = m.G1
	b3 = m.G14
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	m.Env.PyErr_SetString(m, b4, b2+45831)
	a = m.M
	k = aM
	goto b
Q:
	aL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aL {
		aP = aL
		goto R
	}
	p = 365
	q = i
	goto e
O:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if am == 0 {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an != 0 {
		goto ad
	}
ac:
	bD = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bD
	bE = m.G1
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, bE+58379, c+16)
	a = m.M
	d = 364
	goto a
y:
	p = 363
	q = ad
	goto e
I:
	V = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if V < 0 {
		ad = g
		goto y
	}
	W = V
	goto J
M:
	ac = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ac {
		ae = ac
		goto N
	}
	ad = h
	goto y
ad:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[6])))
	l = m.T0[an].(func(*base.Module, int32, int32) int32)(m, b, bJ)
	a = m.M
	if l == 0 {
		d = 364
		goto a
	}
	bK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[7])))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ap == 0 {
		goto ae
	}
	bM = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	e = bM
af:
	aq = 364
	if e == 0 {
		p = aq
		q = l
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto z
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	bO = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[8])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bP)+64))
	if au == 0 {
		goto ag
	}
	bQ = m.G1
	bR = m.Env.Py_EnterRecursiveCall(m, bQ+12646)
	a = m.M
	if bR != 0 {
		k = e
		goto b
	}
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, e, at, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if av != 0 {
		n = av
		goto A
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS != 0 {
		k = e
		goto b
	}
	aM = e
	goto x
ae:
	bN = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	e = bN
	goto af
A:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bT = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aB == 0 {
		goto ah
	}
	bV = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, n, aA)
	a = m.M
	f = bV
ai:
	if f == 0 {
		p = aq
		q = n
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bX = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[9])))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bY)+64))
	if aF == 0 {
		goto aj
	}
	bZ = m.G1
	b0 = m.Env.Py_EnterRecursiveCall(m, bZ+12646)
	a = m.M
	if b0 != 0 {
		k = f
		goto b
	}
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, f, aE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		y = aG
		goto D
	}
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		aM = f
		goto x
	}
	k = f
	goto b
ag:
	aw = 0
	ax = m.Env.PyObject_Call(m, e, at, aw)
	a = m.M
	if ax == aw {
		k = e
		goto b
	}
	n = ax
	goto A
ah:
	bW = m.Env.PyObject_GetAttr(m, n, aA)
	a = m.M
	f = bW
	goto ai
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		s = y
		r = b
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		s = y
		r = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = y
	r = b
	goto d
aj:
	aH = 0
	aI = m.Env.PyObject_Call(m, f, aE, aH)
	a = m.M
	if aI == aH {
		k = f
		goto b
	}
	y = aI
	goto D
T:
	aV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aV {
		aY = aV
		goto U
	}
	p = 365
	q = j
	goto e
ab:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[6])))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, b, cj)
	a = m.M
	if a4 != 0 {
		s = a4
		r = b
		goto d
	}
	d = 366
	goto a
}
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, br, b, bs, Q, R, X, bt, bu, l, H, bv, bw, bx, I, Y int32
	var i, by, Z, bz, aa, bA, J, bB, bC, bD, ab, ac, bE, g, ad, bF int32
	var ae, bG, af, bH, bI, c, S, ag, ah, ai, v, aj, bJ, bK, d, ak int32
	var al, am, an, ao, ap, w, aq, bL, bM, e, ar, as, at, au, av, aw int32
	var K, bN, bO, bP, bQ, ax, ay, az, aA, aB, aC, aD, aE, bR, T, bS int32
	var x, aF, aG, bT, bU, bV, aH, aI, aJ, n, aK, f, bW, aL, bX, aM int32
	var bY, bZ, h, b0, aN, b1, aO, b2, b3, j, aP, aQ, aR, aS, s, b4 int32
	var b5, U, V, aT, aU, aV, aW, aX, t, o, aY, b6, p, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, y, u, z, A, q, bc int32
	var bd, be, bf, B, C, D, bg, bh, E, F, L, N, bi, bj, O, bk int32
	var bl, r, bm, bn, k, P, bo, bp, bq, G int32
	var b7 int64
	_, _ = bx, bD
	W = 0
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bs = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == W {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 23904
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 95378
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, J+94797, b)
	a = m.M
a:
	bq = m.G1
	Fn969(m, bq+23885, 271, bq+4316)
	a = m.M
	G = 0
d:
	m.G0 = b + 80
	return G
o:
	if g != 0 {
		goto J
	}
	ad = m.G1
	Fn969(m, ad+23885, 272, ad+4316)
	a = m.M
	k = 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		G = k
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bo {
		G = k
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bp
	if bp != 0 {
		G = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	G = k
	goto d
K:
	bE = m.Env.PyObject_GetAttr(m, i, Z)
	a = m.M
	g = bE
	goto o
L:
	if l == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
f:
	by = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[11])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aa == 0 {
		goto K
	}
	bA = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, i, Z)
	a = m.M
	g = bA
	goto o
m:
	if l2 != 1 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	i = I
	goto f
n:
	bt = m.G1
	bu = Fn1066(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bt+23904)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bu < 0 {
		goto L
	}
	if l2 != 0 {
		i = l
		goto f
	}
	if l != 0 {
		i = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 23904
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 95378
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, H+94797, b+32)
	a = m.M
	goto a
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
J:
	bF = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[12])))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if af == 0 {
		goto O
	}
	bH = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	c = bH
P:
	if c != 0 {
		goto Q
	}
	S = 0
	y = 272
	u = g
	z = S
	A = S
	q = S
g:
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if q == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if A == 0 {
		E = y
		F = z
		goto i
	}
	B = y
	C = z
	D = A
q:
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		E = B
		F = C
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		E = B
		F = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = B
	F = C
i:
	if F == 0 {
		O = E
		goto j
	}
	L = E
	N = F
R:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		O = L
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		O = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = L
j:
	bk = m.G1
	Fn969(m, bk+23885, O, bk+4316)
	a = m.M
	bl = 0
	if c != 0 {
		r = bl
		goto c
	}
	k = bl
	goto e
O:
	bI = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	c = bI
	goto P
c:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		k = r
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		k = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = r
	goto e
r:
	r = 0
	goto c
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
S:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		B = 274
		C = 0
		D = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	aj = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bK, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	n = 274
b:
	aK = m.G1
	Fn969(m, aK+23885, n, aK+4316)
	a = m.M
	goto r
k:
	bW = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[18])))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aM == 0 {
		goto U
	}
	bY = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	h = bY
V:
	if h != 0 {
		goto W
	}
	L = 277
	N = f
	goto R
T:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
X:
	ap = 0
	w = m.Env.PyList_New(m, ap)
	a = m.M
	if w == 0 {
		y = 274
		u = d
		z = ap
		A = 0
		q = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aq = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bM, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	K = 274
	if e == 0 {
		n = K
		goto b
	}
	bN = m.G12
	if e == bN {
		goto y
	}
	bO = m.G11
	if e == bO {
		goto y
	}
	bP = m.G5
	if e != bP {
		goto Y
	}
y:
	bQ = m.G12
	ay = base.B2i32(e == bQ)
Z:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if ay == 0 {
		goto aa
	}
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		r = aB
		goto c
	}
	aD = m.G12
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	r = aD
	goto c
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		n = K
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		n = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = K
	goto b
Y:
	ax = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ax < 0 {
		goto ab
	}
	ay = ax
	goto Z
aa:
	aE = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[16])))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[17])))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bR, T, bS)
	a = m.M
	if x == 0 {
		goto ac
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		f = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	f = x
	goto k
ac:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto A
	}
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aG, bU)
	a = m.M
	if bV != 0 {
		goto ad
	}
	n = 276
	goto b
A:
	aH = Fn972(m, T)
	a = m.M
	if aH != 0 {
		f = aH
		goto k
	}
	n = 276
	goto b
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
U:
	bZ = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	h = bZ
	goto V
W:
	b0 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[19])))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aO == 0 {
		goto ae
	}
	b2 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, h, aN)
	a = m.M
	j = b2
af:
	if j != 0 {
		goto ag
	}
	aP = 0
	y = 277
	u = h
	z = f
	A = aP
	q = aP
	goto g
ae:
	b3 = m.Env.PyObject_GetAttr(m, h, aN)
	a = m.M
	j = b3
	goto af
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aS = 0
	s = m.Env.PySet_New(m, aS)
	a = m.M
	if s == 0 {
		B = 277
		C = f
		D = j
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G21
	if b4 == b5 {
		goto ah
	}
	aX = b + 68
	t = f
	o = aS
	aY = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	b6 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[20])))
	if p == 0 {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ + 1
ak:
	a0 = m.Env.PyObject_Vectorcall(m, t, aX, aY, p)
	a = m.M
	if o == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	if a0 != 0 {
		r = a0
		goto c
	}
	bb = m.G1
	Fn969(m, bb+23885, 276, bb+4316)
	a = m.M
	goto r
ah:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
al:
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aU + 1
am:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	aX = b + 64
	t = U
	o = V
	aY = 2
	goto ai
aj:
	y = 276
	u = s
	z = t
	A = j
	q = o
	goto g
}
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bE, b, bF, Q, R, ae, bG, bH, s, G, bI, bJ, bK, H, af int32
	var t, c, ag, I, bL, bM, bN, ah, ai, aj, bO, bP, ak, al, J, am int32
	var bQ, an, K, e, S, ao, f, d, bR, bS, ap, v, bT, T, aq, U int32
	var ar, as, V, bU, W, X, at, au, bV, bW, bX, av, aw, ax, u, ay int32
	var bY, az, g, h, bZ, b0, Y, aA, b1, L, Z, aB, b2, N, aC, aD int32
	var aE, aF, b3, aG, aH, aI, aJ, aK, aL, b4, b5, b6, B, C, aM, aN int32
	var aO, aP, aQ, j, aR, aS, aT, b7, aa, b8, D, aU, aV, b9, ca, cb int32
	var aW, i, cc, aX, cd, aY, ce, cf, w, aZ, cg, ch, ab, ac, a0, a1 int32
	var a2, a3, E, a4, x, a5, a6, O, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, ci, bg, bh, k, l, n, y, z, A, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, o, p, q, bv, bw, bx, by, bz, bA int32
	var r, P, bB, bC, bD, F int32
	var cj int64
	_, _ = bK, bN
	ad = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bF = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	if l3 == ad {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 40350
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 95378
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+94797, b)
	a = m.M
a:
	bD = m.G1
	Fn969(m, bD+40331, 492, bD+4316)
	a = m.M
	F = 0
d:
	m.G0 = b + 80
	return F
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		F = r
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		F = r
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		F = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = r
	goto d
J:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = m.G30
	if aj == bO {
		goto K
	}
	bP = m.G31
	if aj != bP {
		goto L
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
M:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	e = t
	S = al
N:
	ao = 0
	f = ao
	d = ao
O:
	if S != 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = m.G30
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bR != bS {
		goto Q
	}
	if ap <= v {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bT+v<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if aq < 1073741824 {
		as = aq
		V = T
		goto u
	}
	W = v
	X = T
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W + 1
	j = X
R:
	if f == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	aT = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[16])))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[22])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b7, aa, b8)
	a = m.M
	if D == 0 {
		goto S
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		i = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
	i = D
w:
	cc = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[23])))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aY == 0 {
		goto T
	}
	ce = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, j, aX)
	a = m.M
	w = ce
U:
	aZ = 495
	if w != 0 {
		goto V
	}
	k = 0
	l = i
	n = e
	y = j
	z = d
	A = aZ
c:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if k == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	bo = m.G1
	Fn969(m, bo+40331, A, bo+4316)
	a = m.M
	bt = y
	bu = z
W:
	o = 0
	p = bt
	q = bu
f:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if p == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		r = o
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		r = o
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		r = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = o
	goto b
X:
	if s == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
k:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto J
	}
	ag = m.G1
	Fn969(m, ag+40331, 493, ag+4316)
	a = m.M
	r = 0
	goto b
s:
	if l2 != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	t = H
	goto k
t:
	bG = m.G1
	bH = Fn1066(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bG+40350)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < 0 {
		goto X
	}
	if l2 != 0 {
		t = s
		goto k
	}
	if s != 0 {
		t = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 40350
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 95378
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, G+94797, b+32)
	a = m.M
	goto a
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto t
z:
	bs = m.G1
	Fn969(m, bs+40331, bp, bs+4316)
	a = m.M
	bt = bq
	bu = br
	goto W
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	J = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if J == 0 {
		am = 0
		bp = 494
		bq = am
		br = am
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	if an != 0 {
		e = J
		S = an
		goto N
	}
	K = 0
	k = K
	l = K
	n = J
	y = K
	z = K
	A = 494
	goto c
A:
	bh = 0
	k = bh
	l = bh
	n = e
	y = j
	z = d
	A = bg
	goto c
B:
	bg = 495
	goto A
aa:
	k = 0
	l = bf
	n = e
	y = j
	z = O
	A = 496
	goto c
e:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto C
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto ab
	}
	bp = 497
	bq = f
	br = d
	goto z
P:
	at = m.T0[S].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if at != 0 {
		j = at
		goto R
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto e
	}
	bV = m.G25
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = Fn993(m, au, bW)
	a = m.M
	if bX != 0 {
		goto ac
	}
	av = 0
	k = av
	l = av
	n = e
	y = f
	z = d
	A = 494
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = bU
	X = V
	goto v
Q:
	if ap <= v {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+16+v<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		W = v
		X = U
		goto v
	}
	as = ar
	V = U
	goto u
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ab:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	bY = m.Env.PyDict_Size(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ad:
	g = 0
	h = ay
ae:
	bZ = m.Env.PyDict_Size(m, c)
	a = m.M
	if bY != bZ {
		goto af
	}
	b0 = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if b0 == 0 {
		goto ag
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		L = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = b1
ah:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		N = Z
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = b2
ai:
	if g == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	b3 = m.Env.PyDict_SetItem(m, u, N, L)
	a = m.M
	if b3 == 0 {
		g = L
		h = N
		goto ae
	}
	B = L
	C = N
aj:
	if B == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	aO = 0
	if C == aO {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	k = c
	l = aO
	n = u
	y = f
	z = d
	A = 497
	goto c
af:
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+42663)
	a = m.M
	B = g
	C = h
	goto aj
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if g == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if h == 0 {
		o = u
		p = f
		q = d
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		o = u
		p = f
		q = d
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		o = u
		p = f
		q = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = u
	p = f
	q = d
	goto f
S:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ak
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aV, ca)
	a = m.M
	if cb == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aW = Fn972(m, aa)
	a = m.M
	if aW == 0 {
		goto B
	}
	i = aW
	goto w
T:
	cf = m.Env.PyObject_GetAttr(m, j, aX)
	a = m.M
	w = cf
	goto U
V:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = m.G21
	if cg == ch {
		goto al
	}
	E = i
	a4 = -2147483647
	x = 0
	a5 = b + 68
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	a6 = 0
	O = Fn965(m, E, a5, a4, a6)
	a = m.M
	if x == a6 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if O == 0 {
		bg = aZ
		goto A
	}
	if d == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bf = 0
	ci = m.Env.PyDict_SetItem(m, c, O, j)
	a = m.M
	if bf <= ci {
		f = j
		d = O
		goto O
	}
	goto aa
al:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0 + 1
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
ao:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	E = ab
	a4 = 2
	x = ac
	a5 = b + 64
	goto am
}
func Fn2430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, bi, b, Q, bj, bk, R, bl, bm, bn, i, S, T, bo, D, bp int32
	var t, U, V, bq, br, bs, W, g, X, bt, E, bu, u, Y, Z, bv int32
	var bw, bx, aa, h, q, ab, F, by, bz, v, ac, ad, ae, bA, bB, G int32
	var H, af, ag, ah, ai, aj, w, r, ak, s, al, am, an, ao, ap, aq int32
	var ar, bC, p, as, bD, bE, c, at, au, av, aw, ax, ay, az, aA, aB int32
	var bF, I, bG, bH, bI, bJ, bK, bL, aC, aD, bM, aE, aF, aG, aH, bN int32
	var bO, bP, bQ, aI, bR, bS, y, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, f, b6, J, b7, b8, b9, ca, cb, K, aJ, aK, cc int32
	var cd, ce, cf, cg, ch, L, aL, aM, d, ci, aN, cj, ck, cl, cm, cn int32
	var co, aO, aP, cp, aQ, aR, x, aS, aT, cq, aU, cr, aV, aW, cs, ct int32
	var z, aX, aY, A, B, e, aZ, a0, N, a1, a2, a3, a4, cu, C, a5 int32
	var a6, a7, O, k, l, n, o, a8, a9, ba, bb, bc, bd, be, bf, j int32
	var cv, bg, cw, bh int32
	_, _ = b5, cb
	P = 0
	bi = m.G0
	b = bi - 48
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bj {
	case 0:
		goto H
	case 1:
		goto I
	default:
		bh = P
	}
J:
	m.G0 = b + 48
	return bh
m:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bh = cw
	goto J
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2328(m, l0)
	a = m.M
	goto m
b:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cv == 0 {
		goto d
	}
	bg = m.G1
	Fn2425(m)
	a = m.M
	Fn2318(m, bg+36942, j, bg+1651)
	a = m.M
	goto d
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if k == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		j = o
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		j = o
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		j = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = o
	goto b
o:
	O = 0
	k = O
	l = O
	n = O
	o = 33
	goto c
p:
	a7 = 0
	k = g
	l = a7
	n = a7
	o = 33
	goto c
K:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
e:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
		goto d
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = a4 + 1
	goto d
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if e == 1 {
		goto K
	}
	if e != 0 {
		j = aB
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
f:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = B
	goto a
k:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[27])))
	if aN != cj {
		goto L
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ck == 0 {
		goto M
	}
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+5149)
	a = m.M
	x = -1
r:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		e = x
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT == 0 {
		A = d
		B = x
		goto f
	}
	e = x
	goto a
g:
	if f != 0 {
		goto N
	}
	Fn2431(m, c)
	a = m.M
	e = -1
	goto a
O:
	k = g
	l = s
	n = ar
	o = 32
	goto c
I:
	if l2 != 0 {
		goto e
	}
	j = 32
	goto b
H:
	bk = m.G5
	if l2 == bk {
		goto P
	}
	R = 29
	if l2 == 0 {
		j = R
		goto b
	}
	bl = m.G1
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+56311)
	a = m.M
	j = R
	goto b
P:
	i = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
Q:
	T = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	bp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bo, D, bp)
	a = m.M
	if t == 0 {
		goto R
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		g = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
	g = t
s:
	X = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
	bu = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bt, E, bu)
	a = m.M
	if u == 0 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Y {
		h = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + 1
	h = u
t:
	q = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
T:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	v = m.Env.PyObject_VectorcallMethod(m, bz, b+32, int32(-2147483647), F)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	ae = 33
	if v == 0 {
		k = g
		l = F
		n = h
		o = ae
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bB = m.G21
	if bA == bB {
		goto U
	}
	aj = b + 36
	w = h
	r = 0
	ak = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	s = Fn2344(m, w, aj, ak)
	a = m.M
	if r == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	ar = 0
	if s != 0 {
		goto W
	}
	k = g
	l = 0
	n = ar
	o = ae
	goto c
R:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto X
	}
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, V, br)
	a = m.M
	if bs == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	W = Fn2359(m, D)
	a = m.M
	if W == 0 {
		goto o
	}
	g = W
	goto s
S:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto Y
	}
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, Z, bw)
	a = m.M
	if bx == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aa = Fn2359(m, E)
	a = m.M
	if aa == 0 {
		goto p
	}
	h = aa
	goto t
U:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aj = b + 32
	w = G
	r = H
	ak = 2
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	bC = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[29])))
	if p == 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
ab:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[30])))
	c = m.Env.PyObject_VectorcallMethod(m, bE, b+32, int32(-2147483647), p)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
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
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	aB = 32
	if c == 0 {
		j = aB
		goto b
	}
	bF = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[27])))
	if I != bG {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bH == 0 {
		goto ad
	}
	bI = m.G1
	bJ = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+5149)
	a = m.M
	e = -1
	goto a
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if aG == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		goto C
	}
	bN = m.T0[aH].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	f = bN
	goto g
ad:
	bL = m.G5
	aC = Fn2333(m, c, bL, b+44)
	a = m.M
	if aC != 1 {
		e = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+40))
	if aE == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aF
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 1
	goto a
C:
	bO = m.G44
	if I != bO {
		goto E
	}
	bP = m.Env.PyGen_GetCode(m, c)
	a = m.M
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+25)))
	if bQ&1 == 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		d = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
	d = c
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[31])))
	y = m.Env.PyObject_VectorcallMethod(m, bS, b+32, int32(-2147483647), int32(0))
	a = m.M
	if y != 0 {
		f = y
		goto g
	}
	bT = m.G4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_ExceptionMatches(m, bU)
	a = m.M
	if bV == 0 {
		f = y
		goto g
	}
	bW = m.G1
	bX = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[31])))
	bZ = m.Env.PyObject_HasAttr(m, c, bY)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, bX)
	a = m.M
	if bZ != 0 {
		f = y
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = m.G1
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, b2+43064, b+16)
	a = m.M
	e = -1
	goto a
N:
	b6 = m.Env.PyIter_Check(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b6 != 0 {
		goto af
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = m.G1
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, b8+95107, b)
	a = m.M
	K = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		e = K
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK == 0 {
		A = f
		B = K
		goto f
	}
	e = K
	goto a
af:
	cc = m.G45
	cd = m.G1
	if J == cc {
		goto ag
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[27])))
	if J != ce {
		d = f
		goto k
	}
ag:
	cf = m.G1
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetString(m, ch, cf+56438)
	a = m.M
	L = -1
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		e = L
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM == 0 {
		A = f
		B = L
		goto f
	}
	e = L
	goto a
L:
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	aU = m.T0[cq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	if aU == 0 {
		goto ah
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cr)+40))
	if aV == 0 {
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if aW == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aW
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
M:
	co = m.G5
	aO = Fn2333(m, d, co, b+44)
	a = m.M
	if aO != 1 {
		x = aO
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	if aQ == 0 {
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if aR == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aR
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	x = 1
	goto r
ah:
	cs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ct = Fn2349(m, cs, b+44)
	a = m.M
	if ct != 0 {
		goto aj
	}
	z = 0
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		e = z
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		e = z
		goto a
	}
	A = d
	B = z
	goto f
aj:
	z = -1
	goto ak
}
func Fn2498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bi, b, N, C, D, O, E, P, bj, bk, Q, bl, R, bm, S int32
	var q, bn, F, bo, G, T, H, U, bp, V, bq, W, r, br, bs, bt int32
	var e, bu, X, Y, d, bv, Z, bw, bx, aa, ab, by, ac, bz, ad, bA int32
	var bB, ae, bC, bD, bE, bF, af, ag, ah, ai, f, o, aj, bG, I, J int32
	var K, ak, c, al, bH, bI, g, am, an, bJ, ao, bK, ap, bL, bM, aq int32
	var ar, as, at, au, bN, bO, h, av, aw, bP, ax, bQ, ay, bR, bS, az int32
	var aA, aB, aC, aD, bT, bU, i, aE, aF, bV, aG, bW, aH, bX, bY, aI int32
	var aJ, aK, aL, aM, bZ, b0, j, aN, aO, b1, aP, b2, aQ, b3, b4, aR int32
	var aS, aT, aU, aV, aW, l, s, aX, aY, aZ, t, a0, n, a1, a2, u int32
	var a3, k, v, a4, a5, w, a6, a7, x, a8, a9, ba, y, b5, b6, b7 int32
	var z, bb, bc, A, bd, be, B, bf, bg, bh, p int32
	var b8, b9 int64
	_, _ = bt, b7
	L = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == L {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24961
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, r+94797, b)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	bh = m.G1
	Fn2452(m, bh+72349, 175, bh+1773)
	a = m.M
	p = 0
b:
	m.G0 = b + 96
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, y+94797, b+32)
	a = m.M
	goto e
c:
	bu = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[34])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if Z == 0 {
		goto E
	}
	bw = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, X, Y)
	a = m.M
	aa = bw
F:
	ab = 0
	if ab <= aa {
		goto G
	}
	u = 181
h:
	a3 = m.G1
	Fn2452(m, a3+72349, u, a3+1773)
	a = m.M
	k = ab
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		p = k
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		p = k
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		p = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = k
	goto b
o:
	if l2 != 2 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	bp = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < V {
		goto J
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = V + 1
J:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	e = W
	goto c
p:
	bj = m.G1
	bk = Fn2492(m, l3, l1+l2<<2, b+64, b+80, l2, C, bj+74495)
	a = m.M
	if bk < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		q = Q
		goto K
	}
	bl = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < R {
		goto L
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = R + 1
L:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	q = S
K:
	if 1 < uint32(l2) {
		e = q
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bn == 0 {
		ba = l2
		goto r
	}
	F = l2 + 1
	if F == 2 {
		e = q
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+80+F<<2)))
	if bo == 0 {
		ba = F
		goto r
	}
	e = q
	goto c
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto p
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto q
E:
	bx = m.Env.PyObject_SetAttr(m, d, X, Y)
	a = m.M
	aa = bx
	goto F
G:
	by = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[35])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if ad == 0 {
		goto O
	}
	bA = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, ac, e)
	a = m.M
	ae = bA
P:
	if 0 <= ae {
		goto Q
	}
	u = 182
	goto h
O:
	bB = m.Env.PyObject_SetAttr(m, d, ac, e)
	a = m.M
	ae = bB
	goto P
Q:
	bC = m.G12
	if e == bC {
		goto s
	}
	bD = m.G11
	if e == bD {
		goto s
	}
	bE = m.G5
	if e != bE {
		goto R
	}
s:
	bF = m.G12
	ag = base.B2i32(e == bF)
S:
	if ag == 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		c = e
		goto d
	}
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	I = ai
	J = e
U:
	if 1073741823 < I {
		c = J
		goto d
	}
	K = J
	ak = I + 1
V:
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	c = K
d:
	al = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if g != 0 {
		goto W
	}
	t = 185
l:
	a0 = m.G1
	Fn2452(m, a0+72349, t, a0+1773)
	a = m.M
	n = 0
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		k = n
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		k = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = n
	goto i
R:
	af = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= af {
		ag = af
		goto S
	}
	u = 184
	goto h
T:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		u = 184
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto d
	}
	aj = o + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if o == 1073741823 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		K = f
		ak = aj
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	I = bG
	J = f
	goto U
W:
	bJ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[38])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+76))
	if ap == 0 {
		goto X
	}
	bL = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, ao, g)
	a = m.M
	aq = bL
Y:
	if 0 <= aq {
		goto Z
	}
	l = g
	s = 185
n:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aZ = m.G1
	Fn2452(m, aZ+72349, s, aZ+1773)
	a = m.M
	n = 0
	goto m
X:
	bM = m.Env.PyObject_SetAttr(m, d, ao, g)
	a = m.M
	aq = bM
	goto Y
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
aa:
	au = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if h == 0 {
		t = 186
		goto l
	}
	bP = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[40])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bQ)+76))
	if ay == 0 {
		goto ab
	}
	bR = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, d, ax, h)
	a = m.M
	az = bR
ac:
	if 0 <= az {
		goto ad
	}
	l = h
	s = 186
	goto n
ab:
	bS = m.Env.PyObject_SetAttr(m, d, ax, h)
	a = m.M
	az = bS
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ae:
	aD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if i == 0 {
		t = 187
		goto l
	}
	bV = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[42])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aH == 0 {
		goto af
	}
	bX = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, d, aG, i)
	a = m.M
	aI = bX
ag:
	if 0 <= aI {
		goto ah
	}
	l = i
	s = 187
	goto n
af:
	bY = m.Env.PyObject_SetAttr(m, d, aG, i)
	a = m.M
	aI = bY
	goto ag
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
ai:
	aM = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if j == 0 {
		t = 188
		goto l
	}
	b1 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[44])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aQ == 0 {
		goto aj
	}
	b3 = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, d, aP, j)
	a = m.M
	aR = b3
ak:
	if 0 <= aR {
		goto al
	}
	l = j
	s = 188
	goto n
aj:
	b4 = m.Env.PyObject_SetAttr(m, d, aP, j)
	a = m.M
	aR = b4
	goto ak
al:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		n = aU
		goto m
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	n = aW
	goto m
}
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, I, bs, J, K, U, bt, bu, V, bv, W, bw, X, L, Y int32
	var bx, Z, by, aa, N, ab, bz, ac, bA, ad, O, bB, s, bC, bD, bE int32
	var t, ae, af, P, ag, bF, u, bG, ah, bH, bI, bJ, ai, bK, aj, ak int32
	var d, Q, v, al, c, bL, R, bM, p, am, w, bN, bO, bP, x, an int32
	var ao, y, ap, aq, z, ar, as, at, au, bQ, bR, bS, av, i, bT, bU int32
	var S, T, aw, ax, ay, az, n, g, aA, aB, aC, bV, k, aD, l, aE int32
	var aF, aG, aH, aI, aJ, bW, aK, bX, aL, bY, bZ, aM, aN, aO, b0, b1 int32
	var b2, b3, aP, aQ, aR, aS, aT, b4, aU, b5, aV, b6, b7, j, b8, aW int32
	var b9, aX, ca, cb, h, aY, aZ, q, e, cc, a0, cd, a1, ce, cf, a2 int32
	var a3, a4, cg, a5, ch, a6, ci, cj, a7, a8, a9, ba, A, B, bb, bc int32
	var C, D, bd, be, bf, bg, f, bh, o, E, bi, bj, F, bk, bl, G int32
	var bm, bn, H, bo, bp, r int32
	var bq, ck, cl int64
	_, _ = bE, bP
	br = m.G0
	b = br - 112
	m.G0 = b
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	I = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	ck = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 95378
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, w+94797, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	at = m.G1
	Fn3473(m, at+69898, 361, at+2666)
	a = m.M
	r = 0
d:
	m.G0 = b + 112
	return r
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		r = o
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		r = o
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		r = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = o
	goto d
a:
	bh = m.G1
	Fn3473(m, bh+69898, f, bh+2666)
	a = m.M
	o = 0
	goto i
m:
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = m.G21
	if bT == bU {
		goto H
	}
	n = i
	g = 0
	aA = b + 68
	aB = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	aC = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	k = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	if k == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
K:
	l = m.Env.PyObject_Vectorcall(m, n, aA, aB, k)
	a = m.M
	if g == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if l != 0 {
		goto L
	}
	f = 404
	goto a
M:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, au, bR)
	a = m.M
	if bS != 0 {
		goto N
	}
	f = 404
	goto a
o:
	al = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[48])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[49])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bL, R, bM)
	a = m.M
	if p == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		i = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	i = p
	goto m
q:
	if l2 != 1 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	bF = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(bF)))
	if u < 1073741824 {
		goto P
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
v:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ai {
		goto Q
	}
	bK = m.G12
	*(*int32)(unsafe.Add(a, uint32(bK))) = ai + 1
Q:
	aj = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	ak = m.G5
	d = ak
	Q = ak
	v = aj
	goto o
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
r:
	bt = m.G1
	bu = Fn3578(m, l3, l1+l2<<2, b+64, b+96, l2, J, bt+74495)
	a = m.M
	if bu < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if V != 0 {
		L = V
		goto R
	}
	bv = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < W {
		goto S
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = W + 1
S:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	L = X
R:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y != 0 {
		N = Y
		goto T
	}
	bx = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < Z {
		goto U
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = Z + 1
U:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	N = aa
T:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		O = ab
		goto V
	}
	bz = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ac {
		goto W
	}
	bA = m.G12
	*(*int32)(unsafe.Add(a, uint32(bA))) = ac + 1
W:
	ad = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	O = ad
V:
	if l2 != 0 {
		d = L
		Q = N
		v = O
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB != 0 {
		d = L
		Q = N
		v = O
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, s+94797, b+32)
	a = m.M
	goto e
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto r
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if u == 1073741823 {
		goto v
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = u + 2
	goto v
u:
	av = Fn3476(m, R)
	a = m.M
	if av != 0 {
		i = av
		goto m
	}
	f = 404
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
H:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	n = S
	g = T
	aA = b + 64
	aB = 1
	goto I
x:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	f = bf
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		f = C
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		f = C
		goto a
	}
	bf = C
	bg = D
	goto x
z:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		f = A
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		f = A
		goto a
	}
	bf = A
	bg = B
	goto x
A:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
	e = d
b:
	cc = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[55])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if a1 == 0 {
		goto ab
	}
	ce = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, e)
	a = m.M
	a2 = ce
ac:
	if 0 <= a2 {
		goto ad
	}
	C = 405
	D = e
	goto y
J:
	if g == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	A = 404
	B = n
	goto z
L:
	bW = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[52])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if aL == 0 {
		goto ae
	}
	bY = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = bY
af:
	if 0 <= aM {
		goto ag
	}
	C = 404
	D = l
	goto y
ae:
	bZ = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = bZ
	goto af
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b0 = m.G12
	if d == b0 {
		goto C
	}
	b1 = m.G11
	if d == b1 {
		goto C
	}
	b2 = m.G5
	if d != b2 {
		goto ah
	}
C:
	b3 = m.G12
	aS = base.B2i32(d == b3)
	goto A
ah:
	aP = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto A
	}
	f = 405
	goto a
aa:
	b4 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[53])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aV == 0 {
		goto ai
	}
	b6 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	j = b6
aj:
	if j != 0 {
		goto ak
	}
	f = 405
	goto a
ai:
	b7 = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	j = b7
	goto aj
ak:
	b8 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[54])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aX == 0 {
		goto al
	}
	ca = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, j, aW)
	a = m.M
	h = ca
am:
	if h != 0 {
		goto an
	}
	A = 405
	B = j
	goto z
al:
	cb = m.Env.PyObject_GetAttr(m, j, aW)
	a = m.M
	h = cb
	goto am
an:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	if q == 1073741823 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if q != 0 {
		e = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = h
	goto b
ab:
	cf = m.Env.PyObject_SetAttr(m, c, a0, e)
	a = m.M
	a2 = cf
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	cg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[56])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a6 == 0 {
		goto ao
	}
	ci = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, v)
	a = m.M
	a7 = ci
ap:
	if 0 <= a7 {
		goto aq
	}
	f = 406
	goto a
ao:
	cj = m.Env.PyObject_SetAttr(m, c, a5, v)
	a = m.M
	a7 = cj
	goto ap
aq:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		o = a8
		goto i
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	o = ba
	goto i
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, b, bD, g, bE, ab, bF, bG, bH, bI, ac, L, bJ, ad, bK, bL int32
	var h, ae, af, ag, bM, bN, ah, ai, N, aj, ak, al, am, bO, O, bP int32
	var s, an, ao, bQ, bR, bS, ap, j, bT, bU, P, Q, aq, ar, as, at int32
	var t, au, p, av, bV, d, aw, ax, ay, az, aA, bW, bX, aB, aC, G int32
	var aD, bY, aE, R, aF, aG, u, bZ, b0, b1, b2, aH, aI, aJ, b3, b4 int32
	var b5, H, aK, S, aL, T, aM, aN, v, w, aO, aP, e, aQ, aR, b6 int32
	var U, k, x, b7, b8, aS, aT, aU, aV, aW, y, z, A, b9, ca, cb int32
	var cc, aX, aY, q, aZ, a0, cd, ce, f, a1, a2, cf, B, cg, ch, V int32
	var ci, cj, ck, a3, l, cl, cm, cn, co, cp, W, a4, a5, cq, C, a6 int32
	var a7, cr, a8, X, cs, a9, ct, cu, i, cv, cw, cx, cy, ba, Y, bb int32
	var cz, bc, bd, be, I, bf, Z, cA, cB, D, J, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, cC, bp, bq, cD, cE, cF, br, E, F, bs, bt, bu int32
	var bv, K, bw, bx, n, o, by, bz, c, aa, cG, bA, r, bB int32
	_, _, _ = b2, b5, cF
	bC = m.G0
	b = bC - 48
	m.G0 = b
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bD != 0 {
		bB = 0
		goto F
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = m.G5
	if l2 == bE {
		goto G
	}
	ab = 536
	if l2 == 0 {
		c = ab
		goto a
	}
	bF = m.G1
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+56311)
	a = m.M
	c = ab
a:
	aa = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == aa {
		r = aa
		goto c
	}
	bA = m.G1
	Fn3745(m)
	a = m.M
	Fn3629(m, bA+82336, c, bA+4345)
	a = m.M
	r = aa
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3640(m, l0)
	a = m.M
	bB = r
F:
	m.G0 = b + 48
	return bB
G:
	bI = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[57])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ad == 0 {
		goto H
	}
	bK = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	h = bK
I:
	ae = 537
	if h == 0 {
		c = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
J:
	ag = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ah = m.Env.PyObject_VectorcallMethod(m, bN, b+40, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	N = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		ak = N
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj
K:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if ah == 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[60])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[61])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, O, bP)
	a = m.M
	if s == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		j = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	j = s
j:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G21
	if bT == bU {
		goto M
	}
	t = j
	au = b + 44
	p = 0
	av = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	d = Fn3627(m, t, au, av)
	a = m.M
	if p == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if d != 0 {
		goto O
	}
	c = 538
	goto a
H:
	bL = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	h = bL
	goto I
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ao, bR)
	a = m.M
	if bS != 0 {
		goto P
	}
	c = 538
	goto a
l:
	ap = Fn3636(m, O)
	a = m.M
	if ap != 0 {
		j = ap
		goto j
	}
	c = 538
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
M:
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
R:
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
	t = P
	au = b + 40
	p = Q
	av = 2
	goto N
O:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G31
	if aA == bW {
		goto S
	}
	bX = m.G30
	if aA != bX {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB != 2 {
		u = aB
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		aE = aC
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aD + 1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = bY
U:
	R = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if aF <= 1073741823 {
		T = R
		aM = G
		aN = aF
		goto o
	}
	v = R
	w = G
p:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		y = v
		z = w
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		aU = v
		aV = d
		aW = w
		goto q
	}
	y = v
	z = w
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = m.G12
	if A == b9 {
		goto r
	}
	ca = m.G11
	if A == ca {
		goto r
	}
	cb = m.G5
	if A != cb {
		goto V
	}
r:
	cc = m.G12
	aY = base.B2i32(A == cc)
W:
	if aY == 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
X:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	f = m.Env.PyObject_VectorcallMethod(m, ce, b+40, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if f != 0 {
		goto Y
	}
	c = 539
	goto a
b:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		c = o
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto a
u:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if E == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	K = 538
	if F == 0 {
		c = K
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		c = K
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = K
	goto a
w:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cC = Fn3751(m)
	a = m.M
	if cC != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	bp = m.G1
	if k != 0 {
		goto aa
	}
	bq = 24961
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + bq
	cD = m.G24
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bp+48057, b+32)
	a = m.M
Z:
	br = 0
	if k != 0 {
		E = br
		F = br
		goto u
	}
	c = 538
	goto a
q:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	y = aU
	z = aW
	goto d
T:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ac
	}
	n = d
	o = 538
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
	v = T
	w = aM
	goto p
ad:
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
ae:
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aL {
		v = S
		w = H
		goto p
	}
	T = S
	aM = H
	aN = aL
	goto o
n:
	if u < 3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bZ = m.G1
	b0 = m.G24
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bZ+94881, b)
	a = m.M
	n = d
	o = 538
	goto b
S:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG == 2 {
		goto ad
	}
	u = aG
	goto n
af:
	aH = 538
	if u < 0 {
		n = d
		o = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	aI = m.G1
	if u != 0 {
		goto ag
	}
	aJ = 24961
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b3 = m.G24
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aI+48057, b+16)
	a = m.M
	n = d
	o = aH
	goto b
ag:
	aJ = 95378
	goto ah
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b6)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		bm = 0
		goto w
	}
	x = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		bm = 1
		goto w
	}
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b8 = Fn3750(m, b7)
	a = m.M
	if b8 < 0 {
		E = x
		F = e
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		y = x
		z = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		y = x
		z = k
		goto d
	}
	aU = x
	aV = e
	aW = k
	goto q
V:
	aX = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto W
	}
	c = 539
	goto a
z:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if bc == 0 {
		goto ai
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bf + 1
aj:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[63])))
	D = m.Env.PyObject_VectorcallMethod(m, cB, b+40, int32(-2147483647), Z)
	a = m.M
	Fn3607(m, I)
	a = m.M
	J = 541
	if D == Z {
		c = J
		goto a
	}
	bg = 0
	Fn3660(m, D, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		c = J
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = J
	goto a
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bb {
		r = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb + 1
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = cz
	goto c
s:
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[64])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a9 == 0 {
		goto al
	}
	ct = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, X, a8)
	a = m.M
	i = ct
am:
	if i != 0 {
		goto an
	}
	c = 540
	goto a
Y:
	cf = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[65])))
	cg = m.G5
	if B != cg {
		goto ao
	}
	ch = m.G5
	if f != ch {
		goto e
	}
	C = 0
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if C == 0 {
		goto ak
	}
	goto s
ap:
	cq = m.Env.PyUnicode_Equal(m, f, B)
	a = m.M
	C = base.B2i32(cq == 0)
	goto f
e:
	a3 = 539
	l = m.Env.PyObject_RichCompare(m, f, B, int32(3))
	a = m.M
	if l == 0 {
		n = f
		o = a3
		goto b
	}
	cl = m.G12
	if l == cl {
		goto C
	}
	cm = m.G11
	if l == cm {
		goto C
	}
	cn = m.G5
	if l != cn {
		goto aq
	}
C:
	co = m.G12
	W = base.B2i32(l == co)
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if W < 0 {
		n = f
		o = a3
		goto b
	}
	C = W
	goto f
ao:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G33
	if V == ci {
		goto e
	}
	cj = m.G34
	if V != cj {
		goto as
	}
	if f != B {
		goto e
	}
	C = 0
	goto f
as:
	ck = m.G20
	if V != ck {
		goto e
	}
	if f != B {
		goto ap
	}
	C = 0
	goto f
aq:
	cp = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	W = cp
	goto ar
al:
	cu = m.Env.PyObject_GetAttr(m, X, a8)
	a = m.M
	i = cu
	goto am
an:
	cv = m.G12
	if i == cv {
		goto E
	}
	cw = m.G11
	if i == cw {
		goto E
	}
	cx = m.G5
	if i != cx {
		goto at
	}
E:
	cy = m.G12
	bc = base.B2i32(i == cy)
	goto z
at:
	ba = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ba {
		bc = ba
		goto z
	}
	n = i
	o = 540
	goto b
ai:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		r = bj
		goto c
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	r = bl
	goto c
aa:
	bq = 95378
	goto ab
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, b, bD, g, bE, ab, bF, bG, bH, bI, ac, L, bJ, ad, bK, bL int32
	var h, ae, af, ag, bM, bN, ah, ai, N, aj, ak, al, am, bO, O, bP int32
	var s, an, ao, bQ, bR, bS, ap, j, bT, bU, P, Q, aq, ar, as, at int32
	var t, au, p, av, bV, d, aw, ax, ay, az, aA, bW, bX, aB, aC, G int32
	var aD, bY, aE, R, aF, aG, u, bZ, b0, b1, b2, aH, aI, aJ, b3, b4 int32
	var b5, H, aK, S, aL, T, aM, aN, v, w, aO, aP, e, aQ, aR, b6 int32
	var U, k, x, b7, b8, aS, aT, aU, aV, aW, y, z, A, b9, ca, cb int32
	var cc, aX, aY, q, aZ, a0, cd, ce, f, a1, a2, cf, B, cg, ch, V int32
	var ci, cj, ck, a3, l, cl, cm, cn, co, cp, W, a4, a5, cq, C, a6 int32
	var a7, cr, a8, X, cs, a9, ct, cu, i, cv, cw, cx, cy, ba, Y, bb int32
	var cz, bc, bd, be, I, bf, Z, cA, cB, D, J, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, cC, bp, bq, cD, cE, cF, br, E, F, bs, bt, bu int32
	var bv, K, bw, bx, n, o, by, bz, c, aa, cG, bA, r, bB int32
	_, _, _ = b2, b5, cF
	bC = m.G0
	b = bC - 48
	m.G0 = b
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bD != 0 {
		bB = 0
		goto F
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = m.G5
	if l2 == bE {
		goto G
	}
	ab = 642
	if l2 == 0 {
		c = ab
		goto a
	}
	bF = m.G1
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+56311)
	a = m.M
	c = ab
a:
	aa = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == aa {
		r = aa
		goto c
	}
	bA = m.G1
	Fn3745(m)
	a = m.M
	Fn3629(m, bA+82336, c, bA+4345)
	a = m.M
	r = aa
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3640(m, l0)
	a = m.M
	bB = r
F:
	m.G0 = b + 48
	return bB
G:
	bI = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[57])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ad == 0 {
		goto H
	}
	bK = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	h = bK
I:
	ae = 643
	if h == 0 {
		c = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
J:
	ag = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ah = m.Env.PyObject_VectorcallMethod(m, bN, b+40, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	N = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		ak = N
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj
K:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if ah == 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[60])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[61])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, O, bP)
	a = m.M
	if s == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		j = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	j = s
j:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G21
	if bT == bU {
		goto M
	}
	t = j
	au = b + 44
	p = 0
	av = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	d = Fn3627(m, t, au, av)
	a = m.M
	if p == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if d != 0 {
		goto O
	}
	c = 644
	goto a
H:
	bL = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	h = bL
	goto I
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ao, bR)
	a = m.M
	if bS != 0 {
		goto P
	}
	c = 644
	goto a
l:
	ap = Fn3636(m, O)
	a = m.M
	if ap != 0 {
		j = ap
		goto j
	}
	c = 644
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
M:
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
R:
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
	t = P
	au = b + 40
	p = Q
	av = 2
	goto N
O:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G31
	if aA == bW {
		goto S
	}
	bX = m.G30
	if aA != bX {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB != 2 {
		u = aB
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		aE = aC
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aD + 1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = bY
U:
	R = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if aF <= 1073741823 {
		T = R
		aM = G
		aN = aF
		goto o
	}
	v = R
	w = G
p:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		y = v
		z = w
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		aU = v
		aV = d
		aW = w
		goto q
	}
	y = v
	z = w
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = m.G12
	if A == b9 {
		goto r
	}
	ca = m.G11
	if A == ca {
		goto r
	}
	cb = m.G5
	if A != cb {
		goto V
	}
r:
	cc = m.G12
	aY = base.B2i32(A == cc)
W:
	if aY == 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
X:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	f = m.Env.PyObject_VectorcallMethod(m, ce, b+40, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if f != 0 {
		goto Y
	}
	c = 645
	goto a
b:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		c = o
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto a
u:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if E == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	K = 644
	if F == 0 {
		c = K
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		c = K
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = K
	goto a
w:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cC = Fn3751(m)
	a = m.M
	if cC != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	bp = m.G1
	if k != 0 {
		goto aa
	}
	bq = 24961
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + bq
	cD = m.G24
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bp+48057, b+32)
	a = m.M
Z:
	br = 0
	if k != 0 {
		E = br
		F = br
		goto u
	}
	c = 644
	goto a
q:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	y = aU
	z = aW
	goto d
T:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ac
	}
	n = d
	o = 644
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
	v = T
	w = aM
	goto p
ad:
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
ae:
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aL {
		v = S
		w = H
		goto p
	}
	T = S
	aM = H
	aN = aL
	goto o
n:
	if u < 3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bZ = m.G1
	b0 = m.G24
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bZ+94881, b)
	a = m.M
	n = d
	o = 644
	goto b
S:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG == 2 {
		goto ad
	}
	u = aG
	goto n
af:
	aH = 644
	if u < 0 {
		n = d
		o = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	aI = m.G1
	if u != 0 {
		goto ag
	}
	aJ = 24961
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b3 = m.G24
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aI+48057, b+16)
	a = m.M
	n = d
	o = aH
	goto b
ag:
	aJ = 95378
	goto ah
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b6)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		bm = 0
		goto w
	}
	x = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		bm = 1
		goto w
	}
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b8 = Fn3750(m, b7)
	a = m.M
	if b8 < 0 {
		E = x
		F = e
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		y = x
		z = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		y = x
		z = k
		goto d
	}
	aU = x
	aV = e
	aW = k
	goto q
V:
	aX = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto W
	}
	c = 645
	goto a
z:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if bc == 0 {
		goto ai
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bf + 1
aj:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[63])))
	D = m.Env.PyObject_VectorcallMethod(m, cB, b+40, int32(-2147483647), Z)
	a = m.M
	Fn3607(m, I)
	a = m.M
	J = 647
	if D == Z {
		c = J
		goto a
	}
	bg = 0
	Fn3660(m, D, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		c = J
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = J
	goto a
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bb {
		r = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb + 1
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = cz
	goto c
s:
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[64])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a9 == 0 {
		goto al
	}
	ct = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, X, a8)
	a = m.M
	i = ct
am:
	if i != 0 {
		goto an
	}
	c = 646
	goto a
Y:
	cf = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[65])))
	cg = m.G5
	if B != cg {
		goto ao
	}
	ch = m.G5
	if f != ch {
		goto e
	}
	C = 0
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if C == 0 {
		goto ak
	}
	goto s
ap:
	cq = m.Env.PyUnicode_Equal(m, f, B)
	a = m.M
	C = base.B2i32(cq == 0)
	goto f
e:
	a3 = 645
	l = m.Env.PyObject_RichCompare(m, f, B, int32(3))
	a = m.M
	if l == 0 {
		n = f
		o = a3
		goto b
	}
	cl = m.G12
	if l == cl {
		goto C
	}
	cm = m.G11
	if l == cm {
		goto C
	}
	cn = m.G5
	if l != cn {
		goto aq
	}
C:
	co = m.G12
	W = base.B2i32(l == co)
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if W < 0 {
		n = f
		o = a3
		goto b
	}
	C = W
	goto f
ao:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G33
	if V == ci {
		goto e
	}
	cj = m.G34
	if V != cj {
		goto as
	}
	if f != B {
		goto e
	}
	C = 0
	goto f
as:
	ck = m.G20
	if V != ck {
		goto e
	}
	if f != B {
		goto ap
	}
	C = 0
	goto f
aq:
	cp = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	W = cp
	goto ar
al:
	cu = m.Env.PyObject_GetAttr(m, X, a8)
	a = m.M
	i = cu
	goto am
an:
	cv = m.G12
	if i == cv {
		goto E
	}
	cw = m.G11
	if i == cw {
		goto E
	}
	cx = m.G5
	if i != cx {
		goto at
	}
E:
	cy = m.G12
	bc = base.B2i32(i == cy)
	goto z
at:
	ba = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ba {
		bc = ba
		goto z
	}
	n = i
	o = 646
	goto b
ai:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		r = bj
		goto c
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	r = bl
	goto c
aa:
	bq = 95378
	goto ab
}
func Fn6153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, ah, bL, I, J, ai, K, aj, bM, bN, ak, bO, al, bP, am int32
	var L, bQ, A, bR, bS, bT, B, an, ao, C, ap, N, O, aq, bU, ar int32
	var bV, as, r, g, at, bW, au, bX, av, bY, u, bZ, aw, ax, ay, b0 int32
	var b1, b2, D, az, aA, aB, b3, h, aC, P, b4, aD, b5, aE, b6, b7 int32
	var Q, aF, aG, b8, R, aH, q, aI, aJ, aK, aL, b9, aM, ca, aN, cb int32
	var cc, i, aO, cd, aP, ce, aQ, cf, cg, aR, S, aS, aT, ch, aU, aV int32
	var j, aW, aX, aY, aZ, ci, a0, cj, a1, ck, cl, k, T, cm, a2, cn int32
	var a3, co, cp, U, a4, a5, cq, V, a6, l, a7, a8, a9, ba, cr, cs int32
	var ct, cu, bb, bc, bd, cv, be, cw, bf, cx, cy, n, W, cz, bg, cA int32
	var bh, cB, cC, X, Y, Z, bi, bj, cD, bk, bl, o, bm, bn, bo, bp int32
	var cE, bq, cF, br, cG, cH, p, aa, cI, bs, cJ, bt, cK, cL, ab, bu int32
	var bv, cM, ac, bw, E, bx, by, bz, bA, s, bB, bC, v, w, x, y int32
	var cN, cO, cP, ad, ae, bD, d, e, c, f, bE, cQ, af, ag, F, bF int32
	var t, G, bG, bH, H, bI, bJ, z int32
	var cR int64
	_, _, _ = bT, bZ, b2
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	cR = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	if l3 == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto g
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 55858
	bZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aw = u + 7248
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto K
	}
	ax = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto M
	}
	ay = u + 24961
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, u+94797, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aB = m.G1
	Fn6114(m, aB+55841, 12, aB+3938)
	a = m.M
	z = 0
d:
	m.G0 = b + 80
	return z
o:
	aC = 0
	P = 19
	if h == aC {
		ad = g
		ae = P
		goto i
	}
	b4 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[69])))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+64))
	if aE == 0 {
		goto O
	}
	b6 = m.G1
	b7 = m.Env.Py_EnterRecursiveCall(m, b6+12646)
	a = m.M
	if b7 == 0 {
		goto P
	}
	d = 0
	e = h
	c = g
	f = P
a:
	Fn6102(m, e)
	a = m.M
	Fn6102(m, d)
	a = m.M
	bE = m.G1
	Fn6114(m, bE+55841, f, bE+3938)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	af = cQ
	ag = c
	F = aC
Q:
	if 1073741823 < af {
		t = F
		goto j
	}
	bF = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bF
	if bF != 0 {
		t = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	t = F
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		z = t
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		z = t
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		z = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = t
	goto d
R:
	b3 = m.Env.PyObject_GetAttr(m, g, au)
	a = m.M
	h = b3
	goto o
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
S:
	bW = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[68])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if av == 0 {
		goto R
	}
	bY = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, au)
	a = m.M
	h = bY
	goto o
l:
	switch l2 + -1 {
	case 0:
		N = 0
		goto p
	case 1:
		goto T
	default:
		goto H
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
m:
	bM = m.G1
	bN = Fn6154(m, l3, l1+l2<<2, b+56, b+72, l2, I, bM+55858)
	a = m.M
	if bN < 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak != 0 {
		L = ak
		goto U
	}
	bO = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < al {
		goto V
	}
	bP = m.G12
	*(*int32)(unsafe.Add(a, uint32(bP))) = al + 1
V:
	am = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	L = am
U:
	if l2 != 0 {
		r = L
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bQ != 0 {
		r = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 55858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 95378
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, A+94797, b+32)
	a = m.M
	goto g
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	goto m
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto n
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if N != 0 {
		r = N
		goto e
	}
	bU = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ar {
		goto Z
	}
	bV = m.G12
	*(*int32)(unsafe.Add(a, uint32(bV))) = ar + 1
Z:
	as = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	r = as
	goto e
T:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	N = C
	goto p
I:
	aw = u + 7675
	goto J
K:
	ax = 1
	goto L
M:
	ay = u + 95378
	goto N
i:
	bD = 0
	d = bD
	e = bD
	c = ad
	f = ae
	goto a
b:
	cN = m.G1
	cO = m.G14
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+45831)
	a = m.M
	d = v
	e = w
	c = x
	f = y
	goto a
q:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	b9 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[68])))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aN == 0 {
		goto ab
	}
	cb = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, q, aM)
	a = m.M
	i = cb
ac:
	aO = 20
	if i != 0 {
		goto ad
	}
	aR = 0
ae:
	d = aR
	e = 0
	c = q
	f = aO
	goto a
O:
	R = 0
	aH = m.Env.PyObject_Call(m, h, aD, R)
	a = m.M
	if aH == R {
		d = R
		e = h
		c = g
		f = P
		goto a
	}
	q = aH
	goto q
P:
	Q = 0
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, h, aD, Q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aF != 0 {
		q = aF
		goto q
	}
	aG = 19
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 != 0 {
		d = Q
		e = h
		c = g
		f = aG
		goto a
	}
	v = Q
	w = h
	x = g
	y = aG
	goto b
ab:
	cc = m.Env.PyObject_GetAttr(m, q, aM)
	a = m.M
	i = cc
	goto ac
t:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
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
	ci = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[68])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a1 == 0 {
		goto af
	}
	ck = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, j, a0)
	a = m.M
	k = ck
ag:
	T = 21
	if k == 0 {
		ad = j
		ae = T
		goto i
	}
	cm = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[70])))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if a3 == 0 {
		goto ah
	}
	co = m.G1
	cp = m.Env.Py_EnterRecursiveCall(m, co+12646)
	a = m.M
	if cp == 0 {
		goto ai
	}
	d = 0
	e = k
	c = j
	f = T
	goto a
aj:
	aU = 0
	aV = m.Env.PyObject_Call(m, i, aP, aU)
	a = m.M
	if aV != 0 {
		j = aV
		goto t
	}
	d = i
	e = aU
	c = q
	f = aO
	goto a
ak:
	S = 0
	aS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, i, aP, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aS != 0 {
		j = aS
		goto t
	}
	aT = 20
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		v = i
		w = S
		x = q
		y = aT
		goto b
	}
	d = i
	e = S
	c = q
	f = aT
	goto a
ad:
	cd = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[71])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if aQ == 0 {
		goto aj
	}
	cf = m.G1
	cg = m.Env.Py_EnterRecursiveCall(m, cf+12646)
	a = m.M
	if cg == 0 {
		goto ak
	}
	aR = i
	goto ae
af:
	cl = m.Env.PyObject_GetAttr(m, j, a0)
	a = m.M
	k = cl
	goto ag
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cr = m.G12
	if r == cr {
		goto z
	}
	cs = m.G11
	if r == cs {
		goto z
	}
	ct = m.G5
	if r != ct {
		goto al
	}
z:
	cu = m.G12
	bd = base.B2i32(r == cu)
am:
	if bd == 0 {
		s = l
		goto f
	}
	cv = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[68])))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bf == 0 {
		goto an
	}
	cx = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, l, be)
	a = m.M
	n = cx
ao:
	W = 23
	if n != 0 {
		goto ap
	}
	X = 0
	Y = W
A:
	d = X
	e = 0
	c = l
	f = Y
	goto a
ah:
	V = 0
	a6 = m.Env.PyObject_Call(m, k, a2, V)
	a = m.M
	if a6 == V {
		d = V
		e = k
		c = j
		f = T
		goto a
	}
	l = a6
	goto w
ai:
	U = 0
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, k, a2, U)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a4 != 0 {
		l = a4
		goto w
	}
	a5 = 21
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		v = U
		w = k
		x = j
		y = a5
		goto b
	}
	d = U
	e = k
	c = j
	f = a5
	goto a
f:
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if bB <= 1073741823 {
		goto aq
	}
	t = s
	goto j
B:
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cE = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[68])))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if br == 0 {
		goto ar
	}
	cG = m.T0[br].(func(*base.Module, int32, int32) int32)(m, o, bq)
	a = m.M
	p = cG
as:
	aa = 24
	if p == 0 {
		ad = o
		ae = aa
		goto i
	}
	cI = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[72])))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	if bt == 0 {
		goto at
	}
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+12646)
	a = m.M
	if cL == 0 {
		goto au
	}
	d = 0
	e = p
	c = o
	f = aa
	goto a
av:
	bk = 0
	bl = m.Env.PyObject_Call(m, n, bg, bk)
	a = m.M
	if bl != 0 {
		o = bl
		goto B
	}
	d = n
	e = bk
	c = l
	f = W
	goto a
aw:
	Z = 0
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, n, bg, Z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bi != 0 {
		o = bi
		goto B
	}
	bj = 23
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		v = n
		w = Z
		x = l
		y = bj
		goto b
	}
	d = n
	e = Z
	c = l
	f = bj
	goto a
al:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bb <= bc {
		bd = bc
		goto am
	}
	X = bb
	Y = 22
	goto A
an:
	cy = m.Env.PyObject_GetAttr(m, l, be)
	a = m.M
	n = cy
	goto ao
ap:
	cz = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[73])))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cA)+64))
	if bh == 0 {
		goto av
	}
	cB = m.G1
	cC = m.Env.Py_EnterRecursiveCall(m, cB+12646)
	a = m.M
	if cC == 0 {
		goto aw
	}
	X = n
	Y = W
	goto A
ar:
	cH = m.Env.PyObject_GetAttr(m, o, bq)
	a = m.M
	p = cH
	goto as
E:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		s = E
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		s = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = E
	goto f
at:
	ac = 0
	bw = m.Env.PyObject_Call(m, p, bs, ac)
	a = m.M
	if bw == ac {
		d = ac
		e = p
		c = o
		f = aa
		goto a
	}
	E = bw
	goto E
au:
	ab = 0
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, p, bs, ab)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		E = bu
		goto E
	}
	bv = 24
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		v = ab
		w = p
		x = o
		y = bv
		goto b
	}
	d = ab
	e = p
	c = o
	f = bv
	goto a
aq:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	af = bC
	ag = s
	F = s
	goto Q
}
func Fn6197(m *base.Module) int32 {
	a := m.M
	var D, b, p, c, d, E, F, G, H, I, J, K, L, N, q, f int32
	var O, P, Q, R, S, r, g, T, U, V, W, X, s, h, Y, Z int32
	var aa, ab, ac, t, i, ad, ae, af, ag, ah, u, j, ai, aj, ak, al int32
	var am, v, e, an, ao, ap, aq, ar, as, at, au, w, k, av, aw, ax int32
	var ay, az, x, y, z, n, A, o, B, C, l int32
	D = m.G0
	b = D - 64
	m.G0 = b
	p = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		l = p
		goto b
	}
	d = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	q = Fn6208(m, b+28, b+32, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	r = Fn6208(m, b+24, b+32, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	s = Fn6208(m, b+20, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	t = Fn6208(m, b+16, b+32, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	u = Fn6208(m, b+12, b+32, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97]))) = u
	if u == 0 {
		goto a
	}
	j = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	v = Fn6208(m, b+8, b+32, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	w = Fn6208(m, b+4, b+32, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	x = Fn6208(m, b, b+32, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107]))) = x
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = 0
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	n = 0
	if z == n {
		C = n
		goto c
	}
	l = n
b:
	m.G0 = b + 64
	return l
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = C
	goto b
a:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		l = p
		goto b
	}
	o = -1
	B = A + o
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		l = o
		goto b
	}
	C = o
	goto c
}
func Fn6409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, bQ, b, bR, aa, ab, aw, ac, bS, bT, q, H, bU, bV, bW, I int32
	var ax, f, J, ay, bX, bY, az, e, aA, aB, K, bZ, b0, b1, aC, aD int32
	var aE, b2, b3, aF, aG, L, aH, b4, ad, N, aI, b5, aJ, ae, aK, aL int32
	var v, b6, b7, b8, b9, af, aM, aN, aO, ca, cb, cc, O, aP, P, aQ int32
	var ag, aR, aS, aT, ah, aU, w, x, y, aV, aW, h, aX, aY, cd, ce int32
	var Q, p, aZ, cf, r, cg, z, ch, ci, a0, a1, a2, a3, a4, a5, d int32
	var c, g, a6, a7, cj, ck, cl, cm, a8, a9, cn, co, ba, bb, cp, cq int32
	var n, bc, bd, ai, cr, cs, ct, cu, be, bf, bg, bh, A, cv, cw, bi int32
	var bj, bk, bl, cx, cy, R, bm, bn, o, bo, S, aj, ak, bp, bq, cz int32
	var cA, cB, cC, cD, B, br, bs, bt, bu, bv, C, D, E, bw, bx, by int32
	var bz, bA, al, bB, bC, bD, T, am, an, ao, ap, U, V, W, X, Y int32
	var bE, bF, aq, ar, as, at, au, i, j, k, l, bG, s, t, F, u int32
	var bH, bI, bJ, bK, bL, bM, Z, bN, bO, bP, G int32
	var cE int64
	_, _, _, _, _ = bW, b1, b9, cc, cD
	av = 0
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	bR = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cE
	if l3 == av {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 61196
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 95378
	bZ = m.G10
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, K+94797, b+48)
	a = m.M
b:
	bP = m.G1
	Fn6298(m, bP+61184, 187, bP+1266)
	a = m.M
	G = 0
c:
	m.G0 = b + 112
	return G
e:
	if s == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if u == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		G = t
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		G = t
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		G = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = t
	goto c
a:
	bG = m.G1
	Fn6298(m, bG+61184, l, bG+1266)
	a = m.M
	s = i
	t = 0
	F = j
	u = k
	goto e
h:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	i = aq
	j = as
	k = at
	l = au
	goto a
s:
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		i = U
		j = W
		k = X
		l = Y
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		i = U
		j = W
		k = X
		l = Y
		goto a
	}
	aq = U
	ar = V
	as = W
	at = X
	au = Y
	goto h
i:
	U = ao
	V = e
	W = f
	X = 0
	Y = ap
	goto s
j:
	i = am
	j = f
	k = 0
	l = an
	goto a
N:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G31
	if aE == b2 {
		goto O
	}
	b3 = m.G30
	if aE != b3 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != 3 {
		v = aF
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aH {
		ad = aG
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aH + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = b4
Q:
	N = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		aJ = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aI + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = b5
R:
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aK <= 1073741823 {
		aS = N
		aT = L
		ah = ae
		aU = aK
		goto u
	}
	w = N
	x = L
	y = ae
v:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		d = w
		c = x
		g = y
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW == 0 {
		a2 = w
		a3 = e
		a4 = x
		a5 = y
		goto w
	}
	d = w
	c = x
	g = y
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cj = m.G12
	if d == cj {
		goto y
	}
	ck = m.G11
	if d == ck {
		goto y
	}
	cl = m.G5
	if d != cl {
		goto S
	}
y:
	cm = m.G12
	a9 = base.B2i32(d == cm)
T:
	if a9 != 0 {
		goto U
	}
	o = c
k:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if bo <= 1073741823 {
		goto V
	}
	s = d
	t = o
	F = o
	u = g
	goto e
W:
	if q == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
l:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	if J == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 2
z:
	ay = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	az = 0
	e = m.Env.PyObject_VectorcallMethod(m, bY, b+104, int32(-2147483646), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if e != 0 {
		goto N
	}
	am = az
	an = 189
	goto j
p:
	if l2 != 1 {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	f = I
	goto l
q:
	ac = 0
	bS = m.G1
	bT = Fn6398(m, l3, l1+l2<<2, b+104, ac, b+100, l2, aa, bS+61196, ac)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bT < ac {
		goto W
	}
	if l2 != 0 {
		f = q
		goto l
	}
	if q != 0 {
		f = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 61196
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 95378
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, H+94797, b+80)
	a = m.M
	goto b
L:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto q
B:
	if C == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if E == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	bA = 189
	al = 0
	if D == al {
		am = al
		an = bA
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		am = al
		an = bA
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	bD = 189
	T = 0
	if bC != 0 {
		i = T
		j = f
		k = T
		l = bD
		goto a
	}
	aq = T
	ar = D
	as = f
	at = T
	au = bD
	goto h
C:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	C = br
	D = bt
	E = bs
	goto B
o:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cz = Fn6302(m)
	a = m.M
	if cz != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	cA = m.G1
	cB = m.G24
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+48057, b+32)
	a = m.M
Z:
	B = 0
	if p == B {
		C = S
		D = B
		E = B
		goto B
	}
	br = S
	bs = B
	bt = B
	goto C
w:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	d = a2
	c = a4
	g = a5
	goto d
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ce)+112))
	p = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if p != 0 {
		goto ab
	}
	aZ = 0
	S = aZ
	aj = cd + 24961
	ak = aZ
	goto o
G:
	ao = 0
	ap = 189
	goto i
P:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aa
	}
	goto G
u:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
	w = aS
	x = aT
	y = ah
	goto v
ac:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aP + 1
ad:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ + 1
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= aR {
		w = P
		x = O
		y = ag
		goto v
	}
	aS = P
	aT = O
	ah = ag
	aU = aR
	goto u
t:
	if v < 4 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	b6 = m.G1
	b7 = m.G24
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, b6+94881, b)
	a = m.M
	goto G
O:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 3 {
		goto ac
	}
	v = aL
	goto t
af:
	af = 0
	aM = 189
	if v < af {
		ao = af
		ap = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aN = m.G1
	if v == 1 {
		goto ag
	}
	aO = 24961
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN + aO
	ca = m.G24
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aN+48057, b+16)
	a = m.M
	ao = af
	ap = aM
	goto i
ag:
	aO = 95378
	goto ah
ab:
	cf = m.G1
	r = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if r == 0 {
		S = 0
		aj = cf + 95378
		ak = 1
		goto o
	}
	cg = m.G1
	z = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		S = r
		aj = cg + 24961
		ak = 2
		goto o
	}
	ch = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ci = Fn6396(m, ch, 3)
	a = m.M
	if ci < 0 {
		br = r
		bs = z
		bt = h
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		d = r
		c = p
		g = z
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		d = r
		c = p
		g = z
		goto d
	}
	a2 = r
	a3 = h
	a4 = p
	a5 = z
	goto w
S:
	a8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a8 {
		a9 = a8
		goto T
	}
	i = d
	j = c
	k = g
	l = 190
	goto a
U:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[111])))
	if co == 0 {
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
ai:
	bb = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	n = m.Env.PyObject_VectorcallMethod(m, cq, b+104, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	ai = 191
	if n == 0 {
		i = d
		j = c
		k = g
		l = ai
		goto a
	}
	cr = m.G12
	if n == cr {
		goto J
	}
	cs = m.G11
	if n == cs {
		goto J
	}
	ct = m.G5
	if n != ct {
		goto aj
	}
J:
	cu = m.G12
	bf = base.B2i32(n == cu)
ak:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if bf != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	A = m.Env.PyTuple_FromArray(m, b+104, int32(1))
	a = m.M
	if A == 0 {
		i = d
		j = c
		k = g
		l = ai
		goto a
	}
	cv = m.G51
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	bi = 0
	Fn6335(m, cw, A, bi, bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		i = d
		j = c
		k = g
		l = ai
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	bl = 191
	if bk == 0 {
		aq = d
		ar = A
		as = c
		at = g
		au = bl
		goto h
	}
	i = d
	j = c
	k = g
	l = bl
	goto a
H:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[112])))
	R = m.Env.PyNumber_InPlaceAdd(m, c, cy)
	a = m.M
	if R != 0 {
		goto al
	}
	i = d
	j = c
	k = g
	l = 192
	goto a
aj:
	be = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= be {
		bf = be
		goto ak
	}
	U = d
	V = n
	W = c
	X = g
	Y = 191
	goto s
al:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		o = R
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		o = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = R
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = bo + 1
	s = d
	t = o
	F = o
	u = g
	goto e
}
func Fn6959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ar, bC, G, as, W, at, X, au, bD, bE, Y, av, Z, aw int32
	var H, bF, bG, bH, bI, bJ, ax, aa, ab, ay, bK, az, aA, ac, t, u int32
	var bL, bM, bN, bO, aB, ad, c, aC, bP, bQ, aD, j, aE, aF, bR, bS int32
	var aG, aH, aI, aJ, aK, k, bT, ae, l, bU, aL, af, aM, ag, aN, bV int32
	var n, d, e, aO, bW, bX, o, aP, aQ, bY, aR, aS, aT, aU, aV, aW int32
	var y, bZ, p, h, b0, aX, b1, b2, b3, b4, b5, ah, aY, ai, aZ, b6 int32
	var a0, aj, a1, b7, b8, ak, b9, I, a2, J, a3, a4, ca, al, a5, cb int32
	var cc, z, a6, K, a7, a8, a9, ba, bb, bc, bd, L, be, bf, bg, bh int32
	var A, B, C, bi, bj, bk, g, bl, cd, ce, bm, bn, bo, cf, v, w int32
	var x, cg, am, N, an, ao, ch, O, ap, P, Q, aq, bp, q, r, s int32
	var bq, br, i, f, R, bs, bt, S, bu, bv, D, T, ci, cj, ck, U int32
	var bw, bx, V, by, bz, bA, E, F int32
	var cl int64
	_, _ = bH, ck
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ar = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	cl = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto u
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto v
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 60324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 24961
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, H+94797, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < by {
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bz
	if bz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	bA = m.G1
	Fn6886(m, bA+60294, 172, bA+3352)
	a = m.M
	E = 0
	F = b
f:
	m.G0 = F + 80
	return E
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 60324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 24961
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+94797, b+32)
	a = m.M
	goto d
F:
	D = t + 2
	goto b
G:
	D = t + 3
	goto b
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aD = 0
	j = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	bR = m.G1
	if j != 0 {
		goto I
	}
	v = 178
	w = aD
	x = bR + 3352
c:
	cg = m.G1
	Fn6886(m, cg+60294, v, x)
	a = m.M
	am = 0
	N = j
	an = w
	ao = b
J:
	if N == 0 {
		q = am
		r = an
		s = ao
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	O = am
	ap = N
	P = an
	Q = ao
	aq = ch
K:
	if 1073741823 < aq {
		q = O
		r = P
		s = Q
		goto l
	}
	bp = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bp
	if bp != 0 {
		q = O
		r = P
		s = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	q = O
	r = P
	s = Q
l:
	if r == 0 {
		i = q
		f = s
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		i = q
		f = s
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		i = q
		f = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = q
	f = s
h:
	R = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if R == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if S == 0 {
		E = i
		F = f
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		E = i
		F = f
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bv
	if bv != 0 {
		E = i
		F = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	E = i
	F = f
	goto f
x:
	ax = (2 - l2) & 3
	if ax == 0 {
		ac = l2
		goto L
	}
	aa = l2
	ab = b + 56 + l2<<2
	ay = ax
M:
	bK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bK == 0 {
		D = aa
		goto b
	}
	az = aa + 1
	aA = ay + -1
	if aA != 0 {
		aa = az
		ab = ab + 4
		ay = aA
		goto M
	}
	ac = az
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	t = ac
	u = b + 56 + ac<<2
N:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if bL == 0 {
		D = t
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bM != 0 {
		goto O
	}
	D = t + 1
	goto b
C:
	bI = m.G1
	bJ = Fn6942(m, l3, as, b+64, b+56, l2, G, bI+60324)
	a = m.M
	if bJ < 0 {
		goto d
	}
	goto x
u:
	if l2 != 2 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto g
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bD = m.G1
	bE = Fn6942(m, l3, as, b+64, b+56, l2, G, bD+60324)
	a = m.M
	if bE < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto v
O:
	bN = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bN == 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bO == 0 {
		goto G
	}
	aB = t + 4
	if aB != 2 {
		t = aB
		u = u + 16
		goto N
	}
	goto g
I:
	bS = m.G5
	if j != bS {
		goto T
	}
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		i = aG
		f = b
		goto h
	}
	aI = m.G5
	aJ = aH + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	O = aI
	ap = j
	P = 0
	Q = b
	aq = aJ
	goto K
T:
	if j != 0 {
		goto U
	}
	aK = 178
V:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(k)+92))
	ae = bT
W:
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	if l == 0 {
		goto X
	}
	bU = m.G5
	if l != bU {
		goto Y
	}
X:
	aL = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aL != 0 {
		ae = aL
		goto W
	}
	af = 0
	n = af
	d = af
	e = af
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, bX, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bY = m.G1
	if o == 0 {
		goto ab
	}
	if d == 0 {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e == 0 {
		g = o
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		g = o
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		g = o
		goto a
	}
	bk = o
ac:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = bk
a:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bl + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bm = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483644), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	cf = m.G1
	if bm != 0 {
		am = bm
		N = j
		an = g
		ao = b
		goto J
	}
	v = 185
	w = g
	x = cf + 3352
	goto c
U:
	aK = 0
	goto V
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
af:
	bV = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = l
	d = ag
	e = bV
	goto Z
ab:
	y = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bZ = m.G3
	if y == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if p != h {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	J = y
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	ca = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[120])))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a5 {
		z = al
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a5 + 1
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[120])))
	z = cc
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+92))
	K = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = n
	if K == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto r
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		g = z
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		g = z
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc == 0 {
		bk = z
		goto ac
	}
	g = z
	goto a
i:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = n
	if L == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto s
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto t
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if o != 0 {
		goto aj
	}
	A = 182
ak:
	if o != 0 {
		goto al
	}
	B = bY + 3352
am:
	C = 0
	if e == C {
		v = A
		w = C
		x = B
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		v = A
		w = C
		x = B
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		v = A
		w = C
		x = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = A
	w = C
	x = B
	goto c
ag:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	if aX&67108864 == 0 {
		goto an
	}
	b1 = Fn6901(m, p, h)
	a = m.M
	ak = b1
A:
	if ak == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	I = b9
B:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = a2
	if I == a2 {
		goto p
	}
	J = I
	goto ah
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if -1 < b3 {
		goto j
	}
	if -1 < aX {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if b4&1073741824 == 0 {
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if b5&64 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if ah == 0 {
		goto ao
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if aY < 1 {
		goto i
	}
	ai = ah + 16
	aZ = aY
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b6 == h {
		I = y
		goto B
	}
	a0 = aZ + -1
	if a0 == 0 {
		goto i
	}
	ai = ai + 4
	aZ = a0
	goto ap
j:
	b8 = m.Env.PyErr_GivenExceptionMatches(m, p, h)
	a = m.M
	ak = b8
	goto A
ao:
	aj = p
aq:
	if aj == 0 {
		goto ar
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if a1 != h {
		aj = a1
		goto aq
	}
	I = y
	goto B
ar:
	b7 = m.G18
	ak = base.B2i32(h == b7)
	goto A
aj:
	A = aK
	goto ak
al:
	B = 0
	goto am
}
func Fn7242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, ah, bu, x, ai, N, aj, O, ak, P, bv, bw, Q, al, R int32
	var am, y, bx, by, bz, S, bA, bB, an, T, U, ao, bC, ap, aq, V int32
	var q, r, bD, bE, bF, bG, ar, as, c, s, bH, W, i, bI, at, X int32
	var au, Y, av, bJ, Z, d, e, aw, bK, f, ax, bL, bM, j, ay, az int32
	var aA, aB, aC, k, z, aD, aE, aF, t, aG, aH, aI, A, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, bN, bO, bP, bQ, bR, aS, B, aT, aU, aV int32
	var aW, bS, C, l, g, bT, aX, bU, bV, bW, bX, bY, aa, aY, ab, aZ int32
	var bZ, a0, ac, a1, b0, b1, ad, a2, ae, D, b2, b3, u, af, a3, a4 int32
	var h, a5, E, a6, a7, a8, a9, ba, bb, F, bc, bd, G, be, bf, H int32
	var bg, bh, bi, ag, bj, n, o, bk, bl, p, I, bm, bn, v, J, b4 int32
	var b5, b6, K, bo, bp, L, bq, br, bs, w int32
	var b7 int64
	_, _, _ = bz, bR, b6
	bt = m.G0
	b = bt - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ah = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	b7 = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	if l3 == 0 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto w
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto x
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 79931
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 24961
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+94797, b+16)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	bs = m.G1
	Fn7008(m, bs+79660, 324, bs+4278)
	a = m.M
	w = 0
f:
	m.G0 = b + 112
	return w
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 79931
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 24961
	b4 = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, J+94797, b+48)
	a = m.M
	goto d
H:
	v = q + 2
	goto b
I:
	v = q + 3
	goto b
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	W = bH
J:
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	if i == 0 {
		goto K
	}
	bI = m.G5
	if i != bI {
		goto L
	}
K:
	at = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if at != 0 {
		W = at
		goto J
	}
	X = 0
	Z = X
	d = X
	e = X
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bK = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	if f == 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
P:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[124])))
	j = m.Env.PyObject_VectorcallMethod(m, bM, b+72, int32(-2147483647), f)
	a = m.M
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
	if j != 0 {
		goto Q
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
h:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bS = m.G25
	C = 329
	if aW == aV {
		h = C
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bS)))
	if l == g {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(bT)+84))
	if aX&67108864 == 0 {
		goto R
	}
	bU = Fn7244(m, l, g)
	a = m.M
	ad = bU
A:
	if ad == 0 {
		h = C
		goto a
	}
m:
	a2 = m.G1
	Fn7008(m, a2+79660, 329, a2+4278)
	a = m.M
	Fn7209(m, s, b+108, b+100, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	D = 331
	b2 = m.G46
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	u = Fn7000(m, b3, b+76, -2147483647, ae)
	a = m.M
	if u == ae {
		h = D
		goto a
	}
	af = 0
	Fn7042(m, u, af, af, af)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		h = D
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		h = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = D
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Z
	if E == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	bi = m.G1
	Fn7008(m, bi+79660, h, bi+4278)
	a = m.M
	ag = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bj == ag {
		p = ag
		goto t
	}
	n = ag
	o = bj
i:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		p = n
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		p = n
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		w = p
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		w = p
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		w = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = p
	goto f
B:
	an = (2 - l2) & 3
	if an == 0 {
		V = l2
		goto S
	}
	T = l2
	U = b + 88 + l2<<2
	ao = an
T:
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if bC == 0 {
		v = T
		goto b
	}
	ap = T + 1
	aq = ao + -1
	if aq != 0 {
		T = ap
		U = U + 4
		ao = aq
		goto T
	}
	V = ap
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = V
	r = b + 88 + V<<2
U:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if bD == 0 {
		v = q
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bE != 0 {
		goto V
	}
	v = q + 1
	goto b
E:
	S = 0
	bA = m.G1
	bB = Fn7196(m, l3, ai, b+72, S, b+88, l2, x, bA+79931, S)
	a = m.M
	if bB < S {
		goto d
	}
	goto B
w:
	if l2 != 2 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	goto g
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	P = 0
	bv = m.G1
	bw = Fn7196(m, l3, ai, b+72, P, b+88, l2, x, bv+79931, P)
	a = m.M
	if bw < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto B
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto x
V:
	bF = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bF == 0 {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bG == 0 {
		goto I
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto U
	}
	goto g
L:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
ab:
	bJ = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	Z = i
	d = Y
	e = bJ
	goto M
j:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == aS {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto j
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	bO = m.G1
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, bO+32630, b)
	a = m.M
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto j
Q:
	k = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto ad
	}
	if 1073741823 < z {
		goto C
	}
	aD = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if aF == 0 {
		goto ac
	}
	t = m.T0[aF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if t != 0 {
		goto ae
	}
	Fn7243(m)
	a = m.M
	goto c
ad:
	if 1073741823 < z {
		goto c
	}
	aP = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = Z
	if A == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if e == 0 {
		n = t
		o = c
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		n = t
		o = c
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		n = t
		o = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = t
	o = c
	goto i
R:
	bV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto k
	}
	if -1 < aX {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if bX&1073741824 == 0 {
		goto k
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bY&64 == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if aa == 0 {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if aY < 1 {
		h = C
		goto a
	}
	ab = aa + 16
	aZ = aY
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bZ == g {
		goto m
	}
	a0 = aZ + -1
	if a0 == 0 {
		h = C
		goto a
	}
	ab = ab + 4
	aZ = a0
	goto ag
k:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, l, g)
	a = m.M
	ad = b1
	goto A
af:
	ac = l
ah:
	if ac == 0 {
		goto ai
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if a1 != g {
		ac = a1
		goto ah
	}
	goto m
ai:
	b0 = m.G18
	ad = base.B2i32(g == b0)
	goto A
}
func Fn7258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, aq, bM, D, ar, U, as, V, at, W, bN, bO, X, au, Y int32
	var av, E, bP, bQ, bR, Z, bS, bT, aw, aa, ab, ax, bU, ay, az, ac int32
	var k, l, bV, bW, bX, bY, aA, n, aB, o, aC, bZ, b0, c, aD, aE int32
	var aF, aG, b1, b2, aH, aI, F, aJ, b3, ad, G, aK, b4, aL, ae, aM int32
	var aN, q, b5, b6, b7, b8, aO, aP, b9, ca, cb, H, aQ, I, aR, af int32
	var aS, aT, aU, ag, aV, r, s, t, aW, aX, d, aY, aZ, cc, cd, J int32
	var i, a0, ce, p, cf, u, cg, ch, a1, a2, a3, a4, a5, a6, h, f int32
	var e, ci, a7, cj, a8, ck, cl, a9, ba, bb, bc, cm, bd, cn, be, co int32
	var cp, bf, bg, bh, bi, bj, bk, bl, K, ah, ai, bm, bn, cq, cr, cs int32
	var ct, cu, v, aj, w, ak, al, bo, bp, x, am, an, bq, br, ao, L int32
	var N, O, bs, bt, y, j, bu, bv, bw, ap, z, A, bx, by, bz, bA int32
	var bB, g, P, bC, bD, Q, bE, bF, B, R, cv, cw, cx, S, bG, bH int32
	var T, bI, bJ, bK, C int32
	var cy int64
	_, _, _, _, _ = bR, b8, cb, cu, cx
	bL = m.G0
	b = bL - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	cy = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto p
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto q
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 24961
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, E+94797, b+48)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bK = m.G1
	Fn7008(m, bK+73170, 392, bK+4278)
	a = m.M
	C = 0
e:
	m.G0 = b + 128
	return C
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R + 24961
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, R+94797, b+80)
	a = m.M
	goto c
J:
	B = k + 2
	goto a
K:
	B = k + 3
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
L:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	c = m.Env.PyObject_VectorcallMethod(m, b0, b+104, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if c != 0 {
		goto M
	}
	aF = m.G1
	Fn7008(m, aF+73170, 393, aF+4278)
	a = m.M
	g = 0
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		C = g
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		C = g
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		C = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = g
	goto e
s:
	aw = (2 - l2) & 3
	if aw == 0 {
		ac = l2
		goto N
	}
	aa = l2
	ab = b + 120 + l2<<2
	ax = aw
O:
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bU == 0 {
		B = aa
		goto a
	}
	ay = aa + 1
	az = ax + -1
	if az != 0 {
		aa = ay
		ab = ab + 4
		ax = az
		goto O
	}
	ac = ay
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = ac
	l = b + 120 + ac<<2
P:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if bV == 0 {
		B = k
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bW != 0 {
		goto Q
	}
	B = k + 1
	goto a
G:
	Z = 0
	bS = m.G1
	bT = Fn7196(m, l3, ar, b+104, Z, b+120, l2, D, bS+74495, Z)
	a = m.M
	if bT < Z {
		goto c
	}
	goto s
p:
	if l2 != 2 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	goto f
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = 0
	bN = m.G1
	bO = Fn7196(m, l3, ar, b+104, W, b+120, l2, D, bN+74495, W)
	a = m.M
	if bO < W {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto q
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bX == 0 {
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bY == 0 {
		goto K
	}
	aA = k + 4
	if aA != 2 {
		k = aA
		l = l + 16
		goto P
	}
	goto f
M:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G31
	if aG == b1 {
		goto V
	}
	b2 = m.G30
	if aG != b2 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 3 {
		q = aH
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		ad = aI
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = b3
X:
	G = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		aL = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = b4
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aM <= 1073741823 {
		aT = G
		aU = F
		ag = ae
		aV = aM
		goto u
	}
	r = G
	s = F
	t = ae
v:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		h = r
		f = s
		e = t
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX == 0 {
		a3 = r
		a4 = s
		a5 = c
		a6 = t
		goto w
	}
	h = r
	f = s
	e = t
g:
	ci = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[129])))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if a8 == 0 {
		goto Z
	}
	ck = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, o, a7, f)
	a = m.M
	a9 = ck
aa:
	ba = 0
	if a9 < ba {
		aj = h
		w = f
		ak = e
		al = ba
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cm = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[130])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if be == 0 {
		goto ab
	}
	co = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, o, bd, e)
	a = m.M
	bf = co
ac:
	bg = 0
	if bf < bg {
		L = h
		N = bg
		O = e
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		z = h
		A = bj
		goto A
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	z = h
	A = bl
A:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		g = A
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		g = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = A
	goto b
h:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bB = m.G1
	Fn7008(m, bB+73170, 393, bB+4278)
	a = m.M
	g = 0
	goto b
i:
	if j == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	bw = m.G1
	Fn7008(m, bw+73170, 393, bw+4278)
	a = m.M
	ap = 0
	if y == ap {
		g = ap
		goto b
	}
	z = y
	A = ap
	goto A
y:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		y = L
		j = N
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		y = L
		j = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	y = L
	j = N
	goto i
C:
	if x == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ao = 0
	if an == ao {
		y = ao
		j = am
		goto i
	}
	L = ao
	N = am
	O = an
	goto y
l:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	x = aj
	am = al
	an = ak
	goto C
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cq = Fn7204(m)
	a = m.M
	if cq != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	cr = m.G1
	cs = m.G24
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, cr+48057, b+32)
	a = m.M
ad:
	v = 0
	if i == v {
		x = K
		am = v
		an = v
		goto C
	}
	aj = K
	w = i
	ak = v
	al = v
	goto l
w:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	h = a3
	f = a4
	e = a6
	goto g
W:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	i = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if i != 0 {
		goto ae
	}
	a0 = 0
	K = a0
	ah = cc + 24961
	ai = a0
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
	r = aT
	s = aU
	t = ag
	goto v
af:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
ag:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
ah:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= aS {
		r = I
		s = H
		t = af
		goto v
	}
	aT = I
	aU = H
	ag = af
	aV = aS
	goto u
t:
	if q < 4 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	b5 = m.G1
	b6 = m.G24
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, b5+94881, b)
	a = m.M
	goto h
V:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN == 3 {
		goto af
	}
	q = aN
	goto t
ai:
	if q < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aO = m.G1
	if q == 1 {
		goto aj
	}
	aP = 24961
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + aP
	b9 = m.G24
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aO+48057, b+16)
	a = m.M
	goto h
aj:
	aP = 95378
	goto ak
ae:
	ce = m.G1
	p = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if p == 0 {
		K = 0
		ah = ce + 95378
		ai = 1
		goto o
	}
	cf = m.G1
	u = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if u == 0 {
		K = p
		ah = cf + 24961
		ai = 2
		goto o
	}
	cg = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ch = Fn7203(m, cg, 3)
	a = m.M
	if ch < 0 {
		aj = p
		w = i
		ak = u
		al = d
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		h = p
		f = i
		e = u
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		h = p
		f = i
		e = u
		goto g
	}
	a3 = p
	a4 = i
	a5 = d
	a6 = u
	goto w
Z:
	cl = m.Env.PyObject_SetAttr(m, o, a7, f)
	a = m.M
	a9 = cl
	goto aa
ab:
	cp = m.Env.PyObject_SetAttr(m, o, bd, e)
	a = m.M
	bf = cp
	goto ac
}
func Fn7304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, af, bw, C, ag, R, ah, S, ai, T, bx, by, U, aj, V int32
	var ak, D, bz, bA, bB, W, bC, bD, al, X, Y, am, bE, an, ao, Z int32
	var o, p, bF, bG, bH, bI, ap, bJ, bK, q, r, bL, g, aq, bM, aa int32
	var bN, u, ar, as, bO, bP, bQ, at, au, d, bR, av, bS, aw, bT, bU int32
	var s, bV, bW, ab, ac, ax, ay, az, aA, t, v, aB, aC, aD, c, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, bX, bY, aM, e, aN, aO, ad, w, bZ int32
	var b0, b1, b2, h, b3, b4, E, i, aP, aQ, aR, aS, b5, aT, ae, b6 int32
	var aU, j, aV, x, y, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, F, z, G, bd, be, H, I, J, bf, bg int32
	var k, l, bh, bi, f, bj, K, bk, bl, n, L, bm, bn, N, bo, bp int32
	var A, O, b7, b8, b9, P, bq, br, Q, bs, bt, bu, B int32
	var ca int64
	_, _ = bB, b9
	bv = m.G0
	b = bv - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	ca = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto m
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto n
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 41249
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24961
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+94797, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bu = m.G1
	Fn7008(m, bu+41217, 732, bu+4278)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 41249
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 24961
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, O+94797, b+32)
	a = m.M
	goto c
H:
	A = o + 2
	goto b
I:
	A = o + 3
	goto b
f:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[133])))
	g = Fn6993(m, bL, r, r, r, r)
	a = m.M
	if g == r {
		goto J
	}
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[134])))
	aa = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[135])))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bM, aa, bN)
	a = m.M
	if u == 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		d = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
	d = u
o:
	bR = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[136])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aw == 0 {
		goto L
	}
	bT = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, av)
	a = m.M
	s = bT
M:
	if s != 0 {
		goto N
	}
	H = 0
	I = d
	J = 736
O:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		k = H
		l = J
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		k = H
		l = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = H
	l = J
h:
	if k == 0 {
		f = l
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		f = l
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = l
a:
	bj = m.G1
	Fn7008(m, bj+41217, f, bj+4278)
	a = m.M
	K = 0
P:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		n = K
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		n = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = K
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		B = n
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		B = n
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		B = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = n
	goto e
p:
	al = (2 - l2) & 3
	if al == 0 {
		Z = l2
		goto Q
	}
	X = l2
	Y = b + 56 + l2<<2
	am = al
R:
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bE == 0 {
		A = X
		goto b
	}
	an = X + 1
	ao = am + -1
	if ao != 0 {
		X = an
		Y = Y + 4
		am = ao
		goto R
	}
	Z = an
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
S:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if bF == 0 {
		A = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bG != 0 {
		goto T
	}
	A = o + 1
	goto b
E:
	W = 0
	bC = m.G1
	bD = Fn7196(m, l3, ag, b+64, W, b+56, l2, C, bC+41249, W)
	a = m.M
	if bD < W {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto f
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = 0
	bx = m.G1
	by = Fn7196(m, l3, ag, b+64, T, b+56, l2, C, bx+41249, T)
	a = m.M
	if by < T {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
T:
	bH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bH == 0 {
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bI == 0 {
		goto I
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto S
	}
	goto f
J:
	au = m.G1
	Fn7008(m, au+41217, 734, au+4278)
	a = m.M
	n = r
	goto i
K:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto q
	}
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ != 0 {
		goto Y
	}
	f = 736
	goto a
q:
	at = Fn7015(m, aa)
	a = m.M
	if at != 0 {
		d = at
		goto o
	}
	f = 736
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
L:
	bU = m.Env.PyObject_GetAttr(m, g, av)
	a = m.M
	s = bU
	goto M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G21
	if bV == bW {
		goto Z
	}
	t = 0
	v = d
	aB = b + 68
	aC = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aD = 0
	c = Fn7000(m, v, aB, aC, aD)
	a = m.M
	if t == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	aK = 736
	if c == 0 {
		f = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aM = 0
	e = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if e != 0 {
		goto ac
	}
	F = aM
	z = c
	G = 737
u:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if e == 0 {
		k = F
		l = G
		goto h
	}
	H = F
	I = e
	J = G
	goto O
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
ae:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	t = ac
	v = ab
	aB = b + 64
	aC = 2
	goto aa
ac:
	ad = 0
	w = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	h = Fn6999(m, w+745984, ad, bZ, ad, b0, b1, b2)
	a = m.M
	if h == 0 {
		F = ad
		z = c
		G = 738
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G21
	if b3 != b4 {
		goto af
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	b5 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[141])))
	if aT == 0 {
		goto ai
	}
	j = aT
	aV = b + 64
	x = E
	y = i
	aW = 2
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
ak:
	aY = m.Env.PyObject_Vectorcall(m, x, aV, aW, j)
	a = m.M
	if y == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if aY == 0 {
		f = aK
		goto a
	}
	K = aY
	goto P
C:
	F = h
	z = bb
	G = bc
	goto u
al:
	bb = c
	bc = 736
	goto C
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bb = E
	bc = 736
	goto C
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	b6 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[141])))
	if aU == ae {
		goto al
	}
	j = aU
	aV = b + 68
	x = c
	y = ae
	aW = -2147483647
	goto aj
}
func Fn7698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, bo, b, e, U, V, h, W, X, bp, L, N, Y, Z, aa, bq int32
	var br, i, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, D, al, E, bs int32
	var bt, bu, x, am, y, bv, O, bw, z, an, ao, bx, by, bz, ap, f int32
	var bA, aq, bB, ar, bC, bD, d, F, as, bE, bF, bG, P, Q, at, au int32
	var av, aw, ax, v, A, ay, bH, B, az, aA, aB, aC, G, aD, bI, bJ int32
	var bK, aE, bL, j, bM, bN, R, S, aF, aG, aH, aI, C, aJ, w, aK int32
	var c, aL, aM, aN, aO, H, aP, bO, bP, bQ, bR, aQ, bS, aR, bT, bU int32
	var l, bV, aS, aT, g, bW, aU, T, bX, bY, aV, bZ, b0, b1, b2, aW int32
	var I, aX, aY, aZ, a0, a1, b3, b4, b5, a2, a3, a4, n, o, a5, a6 int32
	var p, q, a7, r, s, a8, a9, ba, bb, t, J, bc, bd, be, bf, bg int32
	var bh, bi, K, b6, b7, b8, bj, bk, bl, bm, bn, u int32
	var b9 int64
	_, _, _, _, _ = bu, bK, bQ, b5, b8
	k = 0
	bo = m.G0
	b = bo - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == k {
		u = k
		goto b
	}
	U = 1
	if U < l2 {
		goto C
	}
	V = U
D:
	h = m.Env.PyTuple_FromArray(m, l1+4, V+-1)
	a = m.M
	if h != 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		u = k
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X == 0 {
		bi = k
		goto l
	}
	u = k
b:
	m.G0 = b + 128
	return u
a:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bn = m.G1
	Fn7631(m, bn+36392, 77, bn+1963)
	a = m.M
	u = k
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 36435
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 95378
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, K+94797, b+80)
	a = m.M
	goto a
l:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = bi
	goto b
E:
	bp = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	if l3 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto p
	}
	if l2 == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
F:
	Z = 1
	if l2 < Z {
		goto H
	}
	aa = Z
I:
	bq = m.G1
	br = Fn7692(m, l3, l1+l2<<2, b+112, e, b+108, aa, L, bq+36435, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br < 0 {
		goto J
	}
	if 0 < l2 {
		x = i
		goto g
	}
	ab = (1 - l2) & 7
	if ab == 0 {
		ag = l2
		goto K
	}
	ac = l2
	ad = ab
L:
	if i == 0 {
		goto o
	}
	ae = ac + 1
	af = ad + -1
	if af != 0 {
		ac = ae
		ad = af
		goto L
	}
	ag = ae
K:
	if uint32(l2+6) < 7 {
		x = i
		goto g
	}
	ah = ag + -1
M:
	if i == 0 {
		goto o
	}
	ai = ah + 8
	if ai != 0 {
		ah = ai
		goto M
	}
	x = i
g:
	am = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[143])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[144])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if z == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		f = z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
	f = z
q:
	bA = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[145])))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ar == 0 {
		goto O
	}
	bC = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	d = bC
P:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto Q
	}
	if 1073741823 < F {
		goto r
	}
	as = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bE == 0 {
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G21
	if bF == bG {
		goto S
	}
	ax = -2147483646
	v = 0
	A = d
	ay = b + 116
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	B = Fn7630(m, A, ay, ax)
	a = m.M
	if v == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if B == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if G != 0 {
		goto U
	}
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 35966
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aD+55760, b+48)
	a = m.M
V:
	p = 80
	q = 0
d:
	a7 = m.G1
	Fn7631(m, a7+36392, p, a7+1963)
	a = m.M
	r = q
	s = 0
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if r == 0 {
		t = s
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		t = s
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		t = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = s
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		u = t
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		u = t
		goto b
	}
	bi = t
	goto l
C:
	V = l2
	goto D
p:
	if l2 < 1 {
		goto W
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	x = D
	goto g
H:
	aa = l2
	goto I
J:
	if i == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 36435
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 95378
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, E+94797, b)
	a = m.M
	goto a
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		p = n
		q = c
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		p = n
		q = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
	q = c
	goto d
v:
	t = 0
	goto f
R:
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 62014
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, a1+55760, b+32)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	a4 = m.G1
	Fn7631(m, a4+36392, 79, a4+1963)
	a = m.M
	goto v
c:
	a0 = m.G1
	Fn7631(m, a0+36392, 79, a0+1963)
	a = m.M
	goto v
N:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto Y
	}
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ao, by)
	a = m.M
	if bz == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ap = Fn7638(m, O)
	a = m.M
	if ap == 0 {
		goto c
	}
	f = ap
	goto q
O:
	bD = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	d = bD
	goto P
Q:
	if 1073741823 < F {
		goto c
	}
	aZ = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
S:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
Z:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ax = 3
	v = Q
	A = P
	ay = b + 112
	goto T
ab:
	H = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if H != 0 {
		goto ac
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP + 62014
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aP+55760, b+64)
	a = m.M
	p = 81
	q = c
	goto d
U:
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		j = G
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = bL
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = m.G21
	if bM == bN {
		goto ae
	}
	C = j
	aJ = b + 116
	w = 0
	aK = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	c = Fn7630(m, C, aJ, aK)
	a = m.M
	if w == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if c != 0 {
		goto ab
	}
	goto V
ae:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	C = R
	aJ = b + 112
	w = S
	aK = 2
	goto af
ac:
	bR = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[146])))
	bS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aR == 0 {
		goto ai
	}
	bT = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, H, aQ)
	a = m.M
	l = bT
aj:
	if l != 0 {
		goto ak
	}
	p = 81
	q = c
	goto d
ai:
	bU = m.Env.PyObject_GetAttr(m, H, aQ)
	a = m.M
	l = bU
	goto aj
ak:
	bV = m.Env.PyObject_SetAttr(m, x, l, c)
	a = m.M
	if bV == -1 {
		n = 81
		o = l
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		p = 82
		q = c
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bW)+64))
	if aU == 0 {
		goto al
	}
	T = 82
	bX = m.G1
	bY = m.Env.Py_EnterRecursiveCall(m, bX+12646)
	a = m.M
	if bY != 0 {
		n = T
		o = g
		goto e
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, h, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		I = aV
		goto B
	}
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ != 0 {
		n = T
		o = g
		goto e
	}
	b0 = m.G1
	b1 = m.G14
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.Env.PyErr_SetString(m, b2, b0+45831)
	a = m.M
	n = T
	o = g
	goto e
B:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		r = c
		s = I
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		r = c
		s = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = c
	s = I
	goto i
al:
	aW = m.Env.PyObject_Call(m, c, h, g)
	a = m.M
	if aW != 0 {
		I = aW
		goto B
	}
	n = 82
	o = g
	goto e
}
func Fn9000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, by, b, bz, L, N, af, bA, bB, w, O, ag, P, ah, q, bC int32
	var ai, aj, bD, bE, bF, ak, al, Q, am, D, R, E, an, bG, S, bH int32
	var x, ao, ap, bI, bJ, bK, aq, j, bL, ar, bM, as, bN, bO, k, at int32
	var au, bP, av, bQ, aw, bR, bS, f, ax, ay, bT, bU, bV, bW, az, aA int32
	var aB, aC, aD, T, bX, bY, g, aE, aF, bZ, U, b0, y, aG, aH, b1 int32
	var b2, b3, aI, r, V, b4, b5, b6, F, aJ, aK, aL, aM, aN, aO, e int32
	var aP, b7, W, b8, z, aQ, aR, b9, ca, cb, aS, l, cc, aT, cd, aU int32
	var ce, cf, i, aV, aW, aX, cg, aY, ch, aZ, ci, cj, h, G, a0, ck int32
	var cl, cm, cn, a1, a2, a3, a4, a5, a6, co, X, a7, cp, cq, a8, cr int32
	var Y, cs, A, a9, ba, ct, cu, cv, bb, n, cw, cx, Z, aa, bc, bd int32
	var be, bf, bg, B, s, bh, bi, bj, bk, bl, bm, bn, H, I, J, bo int32
	var bp, t, u, v, bq, br, ab, ac, ad, c, d, bs, o, p, bt, bu int32
	var K, bv, bw, bx, C int32
	var cy int64
	_ = bF
	ae = 0
	by = m.G0
	b = by - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	bz = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	if l3 == ae {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L <= -1 {
		goto b
	}
	if L == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 50732
	bC = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	if -1 < l2 {
		goto K
	}
	ai = q + 7675
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if -1 < l2 {
		goto M
	}
	aj = q + 24961
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, q+94797, b)
	a = m.M
b:
	bx = m.G1
	Fn8838(m, bx+50725, 639, bx+3178)
	a = m.M
	C = 0
c:
	m.G0 = b + 48
	return C
l:
	an = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[148])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[149])))
	bH = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bG, S, bH)
	a = m.M
	if x == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		j = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	j = x
m:
	bL = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[150])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if as == 0 {
		goto P
	}
	bN = m.T0[as].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	k = bN
Q:
	if k != 0 {
		goto R
	}
	t = 0
	u = j
	v = 641
e:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		c = t
		d = v
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		c = t
		d = v
		goto a
	}
	ab = t
	ac = u
	ad = v
n:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	c = ab
	d = ad
a:
	bs = m.G1
	Fn8838(m, bs+50725, d, bs+3178)
	a = m.M
	o = c
	p = 0
f:
	if o == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		C = p
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		C = p
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		C = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = p
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
	E = D
	goto d
S:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= am {
		E = Q
		goto d
	}
	D = Q
	R = am
	goto h
T:
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto U
	case 1:
		goto S
	default:
		goto J
	}
k:
	bA = m.G1
	bB = Fn8934(m, l3, l1+l2<<2, b+32, b+28, l2, L, bA+50732)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bB < 0 {
		goto T
	}
	if w != 0 {
		goto l
	}
	O = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if ag < 1073741824 {
		D = O
		R = ag
		goto h
	}
	E = O
	goto d
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	goto k
U:
	P = m.G12
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if ah < 1073741824 {
		D = P
		R = ah
		goto h
	}
	E = P
	goto d
K:
	ai = q + 7248
	goto L
M:
	aj = q + 95378
	goto N
o:
	c = 0
	d = 641
	goto a
O:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto W
	}
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ap, bJ)
	a = m.M
	if bK == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aq = Fn8858(m, S)
	a = m.M
	if aq == 0 {
		goto o
	}
	j = aq
	goto m
P:
	bO = m.Env.PyObject_GetAttr(m, j, ar)
	a = m.M
	k = bO
	goto Q
R:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	bP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[151])))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aw == 0 {
		goto X
	}
	bR = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	f = bR
Y:
	if f != 0 {
		goto Z
	}
	H = 0
	I = k
	J = 641
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		c = H
		d = J
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp == 0 {
		ab = H
		ac = I
		ad = J
		goto n
	}
	c = H
	d = J
	goto a
X:
	bS = m.Env.PyObject_GetAttr(m, k, av)
	a = m.M
	f = bS
	goto Y
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bT = m.G12
	if f == bT {
		goto r
	}
	bU = m.G11
	if f == bU {
		goto r
	}
	bV = m.G5
	if f != bV {
		goto ab
	}
r:
	bW = m.G12
	aB = base.B2i32(f == bW)
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if aB != 0 {
		goto ad
	}
	e = 0
ae:
	aP = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[148])))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[149])))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, W, b8)
	a = m.M
	if z == 0 {
		goto af
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		l = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	l = z
t:
	cc = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[150])))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aU == 0 {
		goto ag
	}
	ce = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	i = ce
ah:
	aV = 646
	if i != 0 {
		goto ai
	}
	t = e
	u = l
	v = aV
	goto e
ab:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if az <= aA {
		aB = aA
		goto ac
	}
	t = az
	u = f
	v = 641
	goto e
u:
	H = g
	I = g
	J = 645
	goto aa
ad:
	T = 0
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[152])))
	g = Fn8831(m, bY, T, T)
	a = m.M
	if g == 0 {
		c = T
		d = 642
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
aj:
	aF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[148])))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[153])))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, U, b0)
	a = m.M
	if y == 0 {
		goto ak
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		r = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aG + 1
	r = y
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	V = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	F = m.Env.PyObject_VectorcallMethod(m, b6, b+32, int32(-2147483644), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if F != 0 {
		goto al
	}
	c = g
	d = 643
	goto a
ak:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto am
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aH, b2)
	a = m.M
	if b3 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aI = Fn8858(m, U)
	a = m.M
	if aI == 0 {
		goto u
	}
	r = aI
	goto v
al:
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	e = g
	goto ae
af:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto z
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aR, ca)
	a = m.M
	if cb != 0 {
		goto an
	}
	c = e
	d = 646
	goto a
z:
	aS = Fn8858(m, W)
	a = m.M
	if aS != 0 {
		l = aS
		goto t
	}
	c = e
	d = 646
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ag:
	cf = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	i = cf
	goto ah
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cg = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[157])))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aZ == 0 {
		goto ao
	}
	ci = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, i, aY)
	a = m.M
	h = ci
ap:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == 0 {
		goto aq
	}
	if 1073741823 < G {
		goto B
	}
	a0 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	ck = m.G12
	if h == ck {
		goto C
	}
	cl = m.G11
	if h == cl {
		goto C
	}
	cm = m.G5
	if h != cm {
		goto ar
	}
C:
	cn = m.G12
	a4 = base.B2i32(h == cn)
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if a4 == 0 {
		goto at
	}
	co = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[158])))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		o = e
		p = X
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[158])))
	o = e
	p = cq
	goto f
ao:
	cj = m.Env.PyObject_GetAttr(m, i, aY)
	a = m.M
	h = cj
	goto ap
aq:
	if G <= 1073741823 {
		goto au
	}
	c = e
	d = 646
	goto a
ar:
	a1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a1 {
		a4 = a1
		goto as
	}
	t = e
	u = h
	v = aV
	goto e
au:
	a2 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	a3 = 646
	if a2 != 0 {
		c = e
		d = a3
		goto a
	}
	ab = e
	ac = i
	ad = a3
	goto n
at:
	a8 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[148])))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[159])))
	cs = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cr, Y, cs)
	a = m.M
	if A == 0 {
		goto av
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		n = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 + 1
	n = A
E:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = m.G21
	if cw == cx {
		goto aw
	}
	bg = b + 36
	B = n
	s = 0
	bh = -2147483648
ax:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	bj = Fn8842(m, B, bg, bh)
	a = m.M
	if s == bi {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if bj != 0 {
		o = e
		p = bj
		goto f
	}
	c = e
	d = 648
	goto a
av:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto G
	}
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, ba, cu)
	a = m.M
	if cv != 0 {
		goto ay
	}
	c = e
	d = 648
	goto a
G:
	bb = Fn8858(m, Y)
	a = m.M
	if bb != 0 {
		n = bb
		goto E
	}
	c = e
	d = 648
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
az:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bd {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bd + 1
aA:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bg = b + 32
	B = Z
	s = aa
	bh = 1
	goto ax
}
func Fn10023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, bz, b, H, I, J, aa, K, ab, L, ac, N, ad, O, ae, bA int32
	var af, bB, ag, bC, ah, bD, ai, o, aj, bE, ak, bF, al, p, am, bG int32
	var an, bH, ao, q, bI, P, bJ, Q, r, ap, aq, s, ar, as, at, t int32
	var au, R, S, T, U, av, V, aw, bK, ax, bL, ay, W, bM, az, bN int32
	var aA, X, bO, aB, bP, aC, l, bQ, aD, aE, bR, bS, bT, g, h, i int32
	var e, bU, bV, bW, c, aF, aG, aH, aI, u, Y, bX, bY, bZ, aJ, aK int32
	var b0, b1, d, aL, aM, aN, aO, aP, b2, b3, v, aQ, Z, aR, aS, aT int32
	var aU, aV, b4, aW, b5, aX, b6, b7, aY, b8, aZ, b9, a0, ca, cb, a1 int32
	var cc, a2, cd, a3, ce, cf, a4, cg, a5, ch, a6, ci, cj, a7, a8, a9 int32
	var ba, f, bb, j, w, bc, bd, x, be, bf, y, bg, bh, z, bi, bj int32
	var A, bk, bl, bm, B, ck, cl, cm, C, bn, bo, D, bp, bq, E, br int32
	var bs, F, bt, bu, G, bv, bw, bx, n int32
	var by, cn, co, cp int64
	_, _, _ = bQ, bT, cm
	k = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	H = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == k {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	bQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	aD = l + 7248
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 2 {
		goto G
	}
	aE = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, l+94797, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bx = m.G1
	Fn9972(m, bx+71793, 146, bx+3962)
	a = m.M
	n = 0
d:
	m.G0 = b + 128
	return n
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 24961
	ck = m.G10
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, B+94797, b+32)
	a = m.M
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto I
	}
	bU = m.G1
	bV = m.G6
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.Env.PyErr_SetString(m, bW, bU+45664)
	a = m.M
	f = 153
a:
	bb = m.G1
	Fn9972(m, bb+71793, f, bb+3962)
	a = m.M
	j = 0
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		n = j
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		n = j
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		n = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = j
	goto d
o:
	Q = 0
	switch l2 + -2 {
	case 0:
		R = Q
		S = k
		T = Q
		goto w
	case 1:
		as = k
		at = Q
		goto x
	case 2:
		aq = k
		goto y
	case 3:
		goto J
	default:
		goto D
	}
p:
	bA = m.G1
	af = 0
	bB = Fn10018(m, l3, l1+l2<<2, b+64, b+96, l2, I, bA+74495, af)
	a = m.M
	if bB < af {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != 0 {
		o = ag
		goto K
	}
	bC = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ah {
		goto L
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ah + 1
L:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	o = ai
K:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		p = aj
		goto M
	}
	bE = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ak {
		goto N
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		q = am
		goto O
	}
	bG = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < an {
		goto P
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = an + 1
P:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	q = ao
O:
	if 1 < uint32(l2) {
		g = p
		h = q
		i = o
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bI == 0 {
		bm = l2
		goto u
	}
	P = l2 + 1
	if P == 2 {
		g = p
		h = q
		i = o
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bJ == 0 {
		bm = P
		goto u
	}
	g = p
	h = q
	i = o
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto t
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if T != 0 {
		W = T
		goto X
	}
	bK = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ax {
		goto Y
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ax + 1
Y:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	W = ay
X:
	if R != 0 {
		X = R
		goto Z
	}
	bM = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < az {
		goto aa
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = az + 1
aa:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	X = aA
Z:
	if S != 0 {
		g = X
		h = S
		i = W
		goto b
	}
	bO = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aB {
		goto ab
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aB + 1
ab:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	g = X
	h = aC
	i = W
	goto b
x:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	R = at
	S = as
	T = t
	goto w
y:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	as = aq
	at = s
	goto x
J:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aq = r
	goto y
E:
	aD = l + 7675
	goto F
G:
	aE = 2
	goto H
I:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
af:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aH = b + 68
	aI = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[163])))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[164])))
	if Y != bX {
		goto ag
	}
	aJ = 24
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(u+aJ)))
	if aK == 0 {
		goto z
	}
	b0 = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, aH, -2147483646, 0)
	a = m.M
	d = b0
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aN = 153
	if d == 0 {
		f = aN
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
aj:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	v = m.Env.PyObject_VectorcallMethod(m, b3, b+64, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto n
	}
	Z = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		aS = Z
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR
ak:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if v == 0 {
		f = aN
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	b4 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[166])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+76))
	if aX == 0 {
		goto al
	}
	b6 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, aG)
	a = m.M
	aY = b6
am:
	if 0 <= aY {
		goto an
	}
	f = 154
	goto a
z:
	b1 = m.Env.PyObject_VectorcallDict(m, u, aH, int32(-2147483646), int32(0))
	a = m.M
	d = b1
	goto ai
ag:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if bY&8 == 0 {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	aJ = bZ
	goto ah
al:
	b7 = m.Env.PyObject_SetAttr(m, c, aW, aG)
	a = m.M
	aY = b7
	goto am
an:
	b8 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[167])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if a0 == 0 {
		goto ao
	}
	ca = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, i)
	a = m.M
	a1 = ca
ap:
	if 0 <= a1 {
		goto aq
	}
	f = 155
	goto a
ao:
	cb = m.Env.PyObject_SetAttr(m, c, aZ, i)
	a = m.M
	a1 = cb
	goto ap
aq:
	cc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[168])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if a3 == 0 {
		goto ar
	}
	ce = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, g)
	a = m.M
	a4 = ce
as:
	if 0 <= a4 {
		goto at
	}
	f = 156
	goto a
ar:
	cf = m.Env.PyObject_SetAttr(m, c, a2, g)
	a = m.M
	a4 = cf
	goto as
at:
	cg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[169])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a6 == 0 {
		goto au
	}
	ci = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, h)
	a = m.M
	a7 = ci
av:
	if 0 <= a7 {
		goto aw
	}
	f = 157
	goto a
au:
	cj = m.Env.PyObject_SetAttr(m, c, a5, h)
	a = m.M
	a7 = cj
	goto av
aw:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		j = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	j = ba
	goto v
}
func Fn10171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, bG, b, N, O, P, ak, Q, al, R, am, S, an, T, ao, bH int32
	var ap, bI, aq, bJ, o, ar, U, as, bK, at, bL, au, V, av, bM, aw int32
	var bN, ax, W, ay, bO, az, bP, aA, X, bQ, p, bR, bS, bT, q, aB int32
	var aC, g, r, aD, aE, s, aF, aG, aH, t, aI, aJ, aK, aL, u, aM int32
	var Y, Z, aa, ab, ac, aN, bU, v, aO, ad, bV, aP, bW, aQ, ae, bX int32
	var aR, bY, aS, af, bZ, aT, b0, aU, w, x, e, y, b1, aV, b2, aW int32
	var b3, ag, b4, j, aX, h, b5, aY, aZ, a0, b6, b7, b8, z, a1, a2 int32
	var A, a3, a4, B, a5, a6, C, a7, a8, a9, ba, b9, ca, cb, cc, cd int32
	var bb, d, ce, cf, ah, ai, bc, bd, be, bf, k, i, bg, bh, aj, D int32
	var bi, bj, bk, bl, cg, ch, bm, ci, bn, cj, c, bo, ck, cl, bp, bq int32
	var br, E, F, bs, l, G, bt, bu, H, bv, bw, I, bx, by, J, bz int32
	var bA, K, bB, bC, L, bD, bE, n int32
	var bF, cm, cn, co int64
	_, _, _ = bT, b5, b8
	f = 0
	bG = m.G0
	b = bG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	N = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == f {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
		goto u
	case 4:
		goto v
	case 5:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 35679
	b5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aY = h + 7248
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	if l2 < 1 {
		goto K
	}
	aZ = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	if l2 < 1 {
		goto M
	}
	a0 = h + 24961
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, h+94797, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a9 = m.G1
	Fn10076(m, a9+35647, 983, a9+4010)
	a = m.M
	n = 0
b:
	m.G0 = b + 128
	return n
w:
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto x
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		n = l
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		n = l
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = l
	goto b
c:
	bs = m.G1
	Fn10076(m, bs+35647, E, bs+4010)
	a = m.M
	l = 0
	G = F
	goto w
d:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bp = m.Env.PyObject_VectorcallMethod(m, cl, b+64, int32(-2147483643), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto y
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if bp == 0 {
		goto P
	}
	l = bp
	G = c
	goto w
o:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G21
	if ce == cf {
		goto Q
	}
	k = d
	i = 0
	bg = b + 68
	bh = -2147483648
R:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	D = Fn10068(m, k, bg, bh, aj)
	a = m.M
	if i == aj {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cg = m.G5
	if D != 0 {
		goto S
	}
	E = 998
	F = cg
	goto c
T:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto A
	}
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.G5
	cc = m.Env.PyErr_GivenExceptionMatches(m, ba, ca)
	a = m.M
	if cc != 0 {
		goto U
	}
	E = 998
	F = cb
	goto c
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aV + 1
V:
	b2 = m.G5
	if e != b2 {
		c = e
		goto d
	}
	aW = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[175])))
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[176])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ag, b4)
	a = m.M
	if j == 0 {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
	d = j
	goto o
q:
	g = 0
	switch l2 + -1 {
	case 0:
		Y = g
		Z = f
		aa = g
		ab = g
		goto B
	case 1:
		aJ = f
		aK = g
		aL = g
		goto C
	case 2:
		aG = f
		aH = g
		goto D
	case 3:
		aE = f
		goto E
	case 4:
		goto W
	default:
		goto H
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
r:
	bH = m.G1
	ap = 0
	bI = Fn10125(m, l3, l1+l2<<2, b+64, b+96, l2, O, bH+35679, ap)
	a = m.M
	if bI < ap {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq != 0 {
		U = aq
		goto X
	}
	bJ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[173])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	U = o
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		V = as
		goto Z
	}
	bK = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < at {
		goto aa
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	V = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av != 0 {
		W = av
		goto ab
	}
	bM = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < aw {
		goto ac
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	W = ax
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay != 0 {
		X = ay
		goto ad
	}
	bO = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < az {
		goto ae
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = az + 1
ae:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	X = aA
ad:
	if l2 != 0 {
		w = U
		x = X
		e = V
		y = W
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bQ != 0 {
		w = U
		x = X
		e = V
		y = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 35679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, p+94797, b+32)
	a = m.M
	goto f
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto r
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto u
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto v
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if Y != 0 {
		ad = Y
		goto al
	}
	bU = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[173])))
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aO + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	ad = v
al:
	if aa != 0 {
		ae = aa
		goto an
	}
	bV = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aP {
		goto ao
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aP + 1
ao:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	ae = aQ
an:
	if ab != 0 {
		af = ab
		goto ap
	}
	bX = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aR {
		goto aq
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aR + 1
aq:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	af = aS
ap:
	if Z != 0 {
		w = ad
		x = Z
		e = ae
		y = af
		goto e
	}
	bZ = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aT {
		goto ar
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aT + 1
ar:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	w = ad
	x = aU
	e = ae
	y = af
	goto e
C:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	Y = u
	Z = aJ
	aa = aL
	ab = aK
	goto B
D:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aI + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aJ = aG
	aK = aH
	aL = t
	goto C
E:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aG = aE
	aH = s
	goto D
W:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aE = r
	goto E
I:
	aY = h + 7675
	goto J
K:
	aZ = 1
	goto L
M:
	a0 = h + 95378
	goto N
A:
	cd = m.G5
	bb = Fn10078(m, ag)
	a = m.M
	if bb != 0 {
		d = bb
		goto o
	}
	E = 998
	F = cd
	goto c
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bc {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bc + 1
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
ax:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	k = ah
	i = ai
	bg = b + 64
	bh = 1
	goto R
S:
	ch = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < bm {
		c = D
		goto d
	}
	ci = m.G5
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = bn
	if bn != 0 {
		c = D
		goto d
	}
	cj = m.G5
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	c = D
	goto d
P:
	E = 999
	F = c
	goto c
}
func Fn10298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ab, bC, L, N, ac, O, ad, bD, bE, p, bF, ae, bG, af int32
	var D, ag, bH, ah, bI, E, ai, P, s, aj, bJ, ak, bK, al, Q, bL int32
	var am, bM, t, bN, an, ao, bO, bP, bQ, ap, aq, F, ar, as, at, G int32
	var au, R, S, av, bR, T, bS, u, aw, ax, bT, bU, bV, ay, c, az int32
	var bW, U, bX, v, aA, aB, bY, bZ, b0, aC, e, b1, b2, V, W, aD int32
	var aE, aF, aG, w, q, aH, aI, aJ, d, aK, aL, aM, aN, H, aO, b3 int32
	var X, b4, x, aP, aQ, b5, b6, b7, aR, f, b8, b9, Y, Z, aS, aT int32
	var aU, aV, aW, y, r, aX, aY, j, aZ, a0, a1, a2, ca, cb, I, l int32
	var a3, a4, a5, a6, cc, a7, aa, cd, a8, n, z, A, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, k, g, h int32
	var i, bq, br, bs, bt, bu, bv, o, bw, B, J, bx, by, K, bz, bA int32
	var C int32
	var ce int64
	_, _ = bN, bQ
	bB = m.G0
	b = bB - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	ab = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	ce = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	if l3 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L <= -1 {
		goto b
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 571
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24961
	bN = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto L
	}
	an = t + 7248
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 0 {
		goto N
	}
	ao = 2
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, t+94797, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	at = m.G1
	Fn10200(m, at+528, 90, at+1213)
	a = m.M
	C = 0
d:
	m.G0 = b + 48
	return C
g:
	av = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[179])))
	T = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[180])))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bR, T, bS)
	a = m.M
	if u == 0 {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		c = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
	c = u
p:
	az = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[179])))
	U = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[181])))
	bX = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bW, U, bX)
	a = m.M
	if v == 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		e = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
	e = v
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G21
	if b1 == b2 {
		goto R
	}
	w = e
	q = 0
	aH = b + 36
	aI = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aJ = 0
	d = Fn10190(m, w, aH, aI, aJ)
	a = m.M
	if q == aJ {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	H = 0
	if d == H {
		bp = H
		goto s
	}
	aO = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[179])))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[182])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b3, X, b4)
	a = m.M
	if x == 0 {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		f = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
	f = x
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = m.G21
	if b8 == b9 {
		goto U
	}
	aW = b + 36
	y = f
	r = 0
	aX = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	aY = 0
	j = Fn10190(m, y, aW, aX, aY)
	a = m.M
	if r == aY {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if j != 0 {
		goto W
	}
	k = c
	g = 0
	h = d
	i = 98
c:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if h == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		o = i
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		o = i
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		o = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = i
a:
	bw = m.G1
	Fn10200(m, bw+528, o, bw+1213)
	a = m.M
	B = 0
X:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		C = B
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		C = B
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = B
	goto d
e:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	R = G
	S = au
	goto g
Y:
	if p == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	switch l2 {
	case 0:
		goto Z
	case 1:
		P = 0
		goto w
	case 2:
		goto aa
	default:
		goto K
	}
n:
	bD = m.G1
	bE = Fn10285(m, l3, l1+l2<<2, b+32, b+24, l2, L, bD+571)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bE < 0 {
		goto Y
	}
	if p != 0 {
		D = p
		goto ab
	}
	bF = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ae {
		goto ac
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = ae + 1
ac:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	D = af
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag != 0 {
		R = D
		S = ag
		goto g
	}
	bH = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ah {
		G = D
		goto e
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = ah + 1
	G = D
	goto e
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	goto n
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	goto o
x:
	bL = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < am {
		G = Q
		goto e
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = am + 1
	G = Q
	goto e
Z:
	bJ = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ak {
		goto af
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ak + 1
af:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	Q = al
	goto x
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if P != 0 {
		R = s
		S = P
		goto g
	}
	Q = s
	goto x
aa:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	P = E
	goto w
L:
	an = t + 7675
	goto M
N:
	ao = 0
	goto O
P:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto y
	}
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, ax, bU)
	a = m.M
	if bV != 0 {
		goto ai
	}
	o = 96
	goto a
y:
	ay = Fn10203(m, T)
	a = m.M
	if ay != 0 {
		c = ay
		goto p
	}
	o = 96
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
s:
	k = c
	g = bp
	h = 0
	i = 97
	goto c
z:
	bp = 0
	goto s
Q:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto aj
	}
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aB, bZ)
	a = m.M
	if b0 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aC = Fn10203(m, U)
	a = m.M
	if aC == 0 {
		goto z
	}
	e = aC
	goto q
R:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
al:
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
	w = V
	q = W
	aH = b + 32
	aI = 2
	goto S
T:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto B
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aQ, b6)
	a = m.M
	if b7 != 0 {
		goto am
	}
	k = c
	g = H
	h = d
	i = 98
	goto c
B:
	aR = Fn10203(m, X)
	a = m.M
	if aR != 0 {
		f = aR
		goto t
	}
	k = c
	g = H
	h = d
	i = 98
	goto c
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
U:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS + 1
an:
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
ao:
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
	aW = b + 32
	y = Y
	r = Z
	aX = 2
	goto V
W:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G21
	if ca != cb {
		goto ap
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a4 + 1
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	cc = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[183])))
	if a7 == 0 {
		goto as
	}
	n = a7
	z = I
	A = l
	a9 = b + 32
	ba = 1
at:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb + 1
au:
	bc = m.Env.PyObject_Vectorcall(m, z, a9, ba, n)
	a = m.M
	if A == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	if bc != 0 {
		B = bc
		goto X
	}
	o = 96
	goto a
av:
	k = c
	g = j
	h = d
	i = 96
	goto c
as:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	k = I
	g = j
	h = d
	i = 96
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	cd = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[183])))
	if a8 == aa {
		goto av
	}
	n = a8
	z = c
	A = aa
	a9 = b + 36
	ba = -2147483648
	goto at
}
func Fn10555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, S, bK, ar, T, U, as, V, at, W, au, X, av, bL, bM int32
	var aw, bN, ax, bO, ay, u, az, v, aA, w, bP, Y, bQ, Z, x, aB int32
	var aC, y, aD, aa, ab, ac, aE, ad, aF, bR, aG, bS, aH, ae, z, aI int32
	var l, bT, aJ, aK, bU, bV, bW, g, n, bX, af, aL, bY, aM, bZ, aN int32
	var b0, b1, c, aO, b2, b3, aP, aQ, aR, o, b4, aS, b5, ag, A, B int32
	var C, aT, D, d, p, e, h, i, b6, b7, aU, b8, ah, aV, ai, aW int32
	var aX, aj, ak, aY, aZ, b9, ca, cb, a0, a1, a2, f, E, a3, a4, a5 int32
	var cc, j, a6, cd, ce, F, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var G, al, am, k, q, an, bh, bi, bj, bk, ao, ap, aq, bl, H, r int32
	var s, bm, bn, bo, bp, I, bq, br, J, bs, bt, K, bu, bv, L, bw int32
	var bx, by, N, cf, cg, ch, O, bz, bA, P, bB, bC, Q, bD, bE, R int32
	var bF, bG, bH, t int32
	var bI, ci, cj int64
	_, _, _ = bT, bW, ch
	bJ = m.G0
	b = bJ - 112
	m.G0 = b
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	S = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	ci = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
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
		goto u
	case 4:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 13199
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	bT = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	aJ = l + 7248
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 2 {
		goto O
	}
	aK = 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, l+94797, b)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bH = m.G1
	Fn10504(m, bH+13048, 25, bH+3078)
	a = m.M
	t = 0
c:
	m.G0 = b + 112
	return t
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 13199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 24961
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, N+94797, b+32)
	a = m.M
	goto e
a:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
Q:
	bY = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[187])))
	bZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aN == 0 {
		goto R
	}
	b0 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, af, aM)
	a = m.M
	c = b0
S:
	if c != 0 {
		goto T
	}
	ao = g
	ap = 0
	aq = 38
w:
	bl = m.G1
	Fn10504(m, bl+13048, aq, bl+3078)
	a = m.M
	H = ao
	r = ap
	s = 0
U:
	if r == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		t = s
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		t = s
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = s
	goto c
q:
	Z = 0
	switch l2 + -2 {
	case 0:
		aa = Z
		ab = Z
		goto y
	case 1:
		aC = Z
		goto z
	case 2:
		goto V
	default:
		goto L
	}
r:
	bL = m.G1
	bM = Fn10550(m, l3, l1+l2<<2, b+64, b+96, l2, T, bL+13199)
	a = m.M
	if bM < 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw != 0 {
		u = aw
		goto W
	}
	bN = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ax {
		goto X
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = ax + 1
X:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	u = ay
W:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az != 0 {
		w = az
		goto Y
	}
	v = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	w = v
Y:
	if 1 < uint32(l2) {
		g = u
		n = w
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bP == 0 {
		by = l2
		goto v
	}
	Y = l2 + 1
	if Y == 2 {
		g = u
		n = w
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bQ == 0 {
		by = Y
		goto v
	}
	g = u
	n = w
	goto a
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto u
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	if aa != 0 {
		ae = aa
		goto ag
	}
	bR = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aG {
		goto ah
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aG + 1
ah:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	ae = aH
ag:
	if ab != 0 {
		g = ae
		n = ab
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aI + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	g = ae
	n = z
	goto a
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	aa = y
	ab = aC
	goto y
V:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aC = x
	goto z
M:
	aJ = l + 7675
	goto N
O:
	aK = 2
	goto P
R:
	b1 = m.Env.PyObject_GetAttr(m, af, aM)
	a = m.M
	c = b1
	goto S
T:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G30
	if aO == b2 {
		goto al
	}
	b3 = m.G31
	if aO != b3 {
		goto am
	}
al:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto an
	}
	D = 0
	d = c
	p = 0
m:
	e = g
	h = 0
	i = D
n:
	if p != 0 {
		goto ao
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = m.G30
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b6 != b7 {
		goto ap
	}
	if aU <= i {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b8+i<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aV < 1073741824 {
		aX = aV
		aj = ah
		goto A
	}
	ak = ah
B:
	f = ak
	E = i + 1
aq:
	if h == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a5 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	cc = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[188])))
	if j != 0 {
		goto as
	}
	bb = f
at:
	al = e
	am = f
	k = bb
	q = d
	an = 39
C:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if k == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ao = al
	ap = am
	aq = an
	goto w
E:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bg = 38
	G = 0
	if o == G {
		ao = g
		ap = G
		aq = bg
		goto w
	}
	al = g
	am = G
	k = G
	q = o
	an = bg
	goto C
G:
	if 1073741823 < ag {
		D = A
		d = B
		p = C
		goto m
	}
	aT = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		D = A
		d = B
		p = C
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = A
	d = B
	p = C
	goto m
am:
	o = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if o == 0 {
		goto E
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	if aS == 0 {
		goto E
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = b5
	A = -1
	B = o
	C = aS
	goto G
an:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = 0
	ag = aQ
	A = aR
	B = c
	C = aR
	goto G
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto H
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
au:
	H = e
	r = h
	s = e
	goto U
ao:
	aY = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aY != 0 {
		f = aY
		E = i
		goto aq
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto d
	}
	b9 = m.G25
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn10556(m, aZ, ca)
	a = m.M
	if cb != 0 {
		goto av
	}
	al = e
	am = h
	k = 0
	q = d
	an = 38
	goto C
A:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX + 1
	ak = aj
	goto B
ap:
	if aU <= i {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aW {
		ak = ai
		goto B
	}
	aX = aW
	aj = ai
	goto A
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		e = F
		h = f
		i = E
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		e = F
		h = f
		i = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = F
	h = f
	i = E
	goto n
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a6 + 1
ax:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[189])))
	F = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483645), j)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if F != 0 {
		goto aw
	}
	bb = 0
	goto at
}
func Fn10794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bq, b, A, o, B, ab, C, ac, D, ad, E, ae, F, af, br int32
	var bs, G, ag, H, I, J, ah, ai, aj, K, L, bt, ak, al, bu, bv int32
	var N, am, O, an, bw, ao, bx, by, bz, bA, ap, bB, bC, bD, bE, aq int32
	var bF, bG, bH, bI, ar, bJ, bK, as, P, Q, at, bL, au, av, R, d int32
	var e, bM, bN, bO, bP, aw, f, S, ax, ay, T, az, aA, aB, U, aC int32
	var aD, aE, aF, V, aG, W, aH, bQ, aI, bR, bS, bT, aJ, bU, bV, bW int32
	var aK, bX, bY, h, bZ, aL, aM, b0, b1, b2, aN, b3, X, b4, i, aO int32
	var aP, b5, b6, b7, aQ, c, b8, b9, Y, Z, aR, aS, aT, aU, j, g int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, k, p, a4, a5, q, a6, a7 int32
	var r, a8, a9, s, ba, bb, t, bc, bd, l, u, ca, cb, cc, v, be int32
	var bf, w, bg, bh, x, bi, bj, y, bk, bl, z, bm, bn, bo, n int32
	var bp, cd, ce, cf int64
	_, _, _ = bZ, b2, cc
	aa = 0
	bq = m.G0
	b = bq - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	A = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	if l3 == aa {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 39257
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	bZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	aL = h + 7248
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 2 {
		goto G
	}
	aM = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, h+94797, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	bo = m.G1
	Fn10677(m, bo+39141, 227, bo+4210)
	a = m.M
	n = 0
e:
	m.G0 = b + 128
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 39257
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, u+94797, b+32)
	a = m.M
	goto c
I:
	l = e + 2
	goto a
J:
	l = e + 3
	goto a
b:
	aN = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[193])))
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[194])))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, b3, X, b4)
	a = m.M
	if i == 0 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		c = i
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aO + 1
	c = i
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G21
	if b8 == b9 {
		goto L
	}
	j = c
	g = 0
	aV = b + 68
	aW = -2147483648
M:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aY = Fn10663(m, j, aV, aW)
	a = m.M
	if g == aX {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if aY != 0 {
		k = aY
		goto N
	}
w:
	a3 = m.G1
	Fn10677(m, a3+39141, 236, a3+4210)
	a = m.M
	k = 0
N:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		n = k
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		n = k
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = k
	goto e
o:
	f = 1
	switch l2 + -2 {
	case 0:
		aD = f
		aE = f
		aF = f
		goto x
	case 1:
		aA = f
		aB = f
		goto y
	case 2:
		ay = f
		goto z
	case 3:
		goto O
	default:
		goto D
	}
p:
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+87)))
	if bs&4 == 0 {
		goto P
	}
	G = l2 << 2
	ag = l1 + G
	H = b + 64 + G
	I = 0
Q:
	J = I << 2
	ah = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if ai == 0 {
		goto R
	}
	aj = ai
	K = H + 4
	L = b + 96 + G
S:
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bt == ah {
		goto T
	}
	ak = 4
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if al != 0 {
		aj = al
		K = K + ak
		L = L + ak
		goto S
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bu = m.G1
	bv = Fn10780(m, ah, b+64, H, b+124, bu+39257)
	a = m.M
	switch bv + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto U
	}
A:
	ao = I + 1
	if ao != o {
		I = ao
		goto Q
	}
V:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bz != 0 {
		goto W
	}
	bA = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ap {
		goto X
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ap + 1
X:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
W:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD != 0 {
		goto Y
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bH != 0 {
		goto aa
	}
	bI = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ar {
		goto ab
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar + 1
ab:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
aa:
	if 1 < l2 {
		goto b
	}
	as = (2 - l2) & 3
	if as == 0 {
		R = l2
		goto ac
	}
	P = b + 96 + l2<<2
	Q = l2
	at = as
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if bL == 0 {
		l = Q
		goto a
	}
	au = Q + 1
	av = at + -1
	if av != 0 {
		P = P + 4
		Q = au
		at = av
		goto ad
	}
	R = au
ac:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 96 + R<<2
	e = R
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM == 0 {
		l = e
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bN != 0 {
		goto af
	}
	l = e + 1
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto p
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto q
s:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	goto r
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto s
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	goto t
P:
	bx = m.G1
	by = Fn10782(m, l3, b+64, b+96, l2, o, bx+39257, 1)
	a = m.M
	if by < 0 {
		goto c
	}
	goto V
U:
	O = *(*int32)(unsafe.Add(a, uint32(ag+J)))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
al:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bw<<2))) = O
	goto A
T:
	N = *(*int32)(unsafe.Add(a, uint32(ag+J)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
am:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto A
af:
	bO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bP == 0 {
		goto J
	}
	aw = e + 4
	if aw != 2 {
		d = d + 16
		e = aw
		goto ae
	}
	goto b
x:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	if aE == 0 {
		goto ap
	}
	bQ = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aI {
		goto aq
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aI + 1
aq:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
ap:
	if aD == 0 {
		goto ar
	}
	bT = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aJ {
		goto as
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aJ + 1
as:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
ar:
	if aF == 0 {
		goto b
	}
	bW = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aK {
		goto at
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aK + 1
at:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	goto b
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	aD = aA
	aE = 0
	aF = aB
	goto x
z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	aA = 0
	aB = ay
	goto y
O:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	ay = 0
	goto z
E:
	aL = h + 7675
	goto F
G:
	aM = 2
	goto H
K:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ax
	}
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aP, b6)
	a = m.M
	if b7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aQ = Fn10680(m, X)
	a = m.M
	if aQ == 0 {
		goto w
	}
	c = aQ
	goto u
L:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + 1
az:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	j = Y
	g = Z
	aV = b + 64
	aW = 1
	goto M
}
func Fn11153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bu, b, bv, T, U, ak, bw, bx, k, G, by, bz, bA, H, al int32
	var w, I, x, c, J, bB, bC, bD, am, an, ao, bE, ap, bF, aq, bG int32
	var bH, d, K, bI, ar, bJ, bK, bL, as, bM, bN, at, bO, au, av, aw int32
	var ax, l, ay, V, az, bP, bQ, W, X, aA, aB, bR, L, N, y, Y int32
	var Z, aC, s, aD, aE, aF, aG, O, g, h, bS, e, aH, aI, aJ, f int32
	var aK, aL, aa, bT, aM, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var z, aN, aO, aP, aQ, aR, aS, b5, b6, aT, ab, aU, aV, n, ac, b7 int32
	var aW, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, A, o, ad, cj int32
	var ck, cl, aX, cm, cn, aY, aZ, a0, a1, a2, p, a3, a4, a5, a6, co int32
	var ae, cp, cq, a7, a8, q, B, C, a9, ba, D, bb, bc, bd, t, u int32
	var be, bf, E, bg, bh, r, i, v, P, bi, bj, Q, bk, bl, bm, bn int32
	var bo, af, bp, ag, cr, R, ah, ai, bq, j, S, br, bs, bt, F int32
	var cs int64
	_, _, _ = bA, bD, bL
	aj = 0
	bu = m.G0
	b = bu - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	bv = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	if l3 == aj {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto a
	}
	if T == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 95378
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, J+94797, b+16)
	a = m.M
a:
	bt = m.G1
	Fn11033(m, bt+77753, 280, bt+2830)
	a = m.M
	F = 0
d:
	m.G0 = b + 112
	return F
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		F = j
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		F = j
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		F = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = j
	goto d
s:
	if 1073741823 < ah {
		j = R
		goto c
	}
	bq = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bq
	if bq != 0 {
		j = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	j = R
	goto c
t:
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	R = bp
	ah = cr
	ai = ag
	goto s
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	bo = m.G1
	Fn11033(m, bo+77753, v, bo+2830)
	a = m.M
	af = 0
	if r == af {
		j = af
		goto c
	}
	bp = af
	ag = r
	goto t
L:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	bE = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[196])))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aq == ao {
		goto M
	}
	bG = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, w, ap)
	a = m.M
	d = bG
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	K = 0
	if d == K {
		V = K
		goto u
	}
	bI = m.G5
	if d != bI {
		goto O
	}
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 18391
	bJ = m.G4
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, ar+95018, b)
	a = m.M
	V = K
u:
	t = 0
	u = V
v:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	E = 0
	if t == E {
		r = E
		i = u
		v = x
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		r = E
		i = u
		v = x
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		r = E
		i = u
		v = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	r = E
	i = u
	v = x
	goto b
P:
	if k == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	x = 281
	c = m.Env.PyList_New(m, I)
	a = m.M
	if c != 0 {
		goto L
	}
	r = 0
	i = I
	v = x
	goto b
q:
	if l2 != 1 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	w = H
	goto j
r:
	bw = m.G1
	bx = Fn11118(m, l3, l1+l2<<2, b+80, b+76, l2, T, bw+77959)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bx < 0 {
		goto P
	}
	if l2 != 0 {
		w = k
		goto j
	}
	if k != 0 {
		w = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 95378
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, G+94797, b+48)
	a = m.M
	goto a
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto r
M:
	bH = m.Env.PyObject_GetAttr(m, w, ap)
	a = m.M
	d = bH
	goto N
x:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	g = O
	h = O
z:
	bS = Fn11154(m, s, aD, b+108, b+100, b+104, aE)
	a = m.M
	switch bS + 1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if g == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if h == aJ {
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
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = m.G20
	if aa != bT {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	n = e
W:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b7 = m.G20
	if ac != b7 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	o = f
Z:
	ad = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	aX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	cm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aZ = 25
	a0 = 31
	a1 = 2
	a2 = 7
	p = Fn11023(m, b+80, 5, cm+cn+14, aY<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(aY)>>(uint(a1)%32))&a2|(aX<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(aX)>>(uint(a1)%32))&a2))
	a = m.M
	if p != 0 {
		goto aa
	}
	q = e
	B = f
	C = 0
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	D = B
	bb = C
ab:
	if D == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	t = s
	u = bb
	goto v
B:
	s = l
	aD = 0
	aE = ax
	goto x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	aC = 0
	if y == aC {
		t = aC
		u = K
		goto v
	}
	s = y
	aD = Y
	aE = Z
	goto x
f:
	y = L
	Y = N
	Z = 0
	goto n
ac:
	bR = m.Env.PyObject_GetIter(m, d)
	a = m.M
	L = bR
	N = 0
	goto f
ad:
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bP = m.G31
	if az == bP {
		goto B
	}
	bQ = m.G30
	if az == bQ {
		goto B
	}
	W = m.Env.PyObject_GetIter(m, l)
	a = m.M
	X = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		L = W
		N = X
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		L = W
		N = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	L = W
	N = X
	goto f
O:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G9
	bN = m.G1
	if as == bM {
		goto ae
	}
	at = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[200])))
	bO = m.G32
	if as != bO {
		goto af
	}
ae:
	au = m.Env.PyDict_Size(m, d)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av <= 1073741823 {
		goto ag
	}
	y = d
	Y = au
	Z = 1
	goto n
af:
	if at == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ax = 0
	l = m.Env.PyObject_VectorcallMethod(m, at, b+80, int32(-2147483647), ax)
	a = m.M
	if l != 0 {
		goto ad
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	V = ay
	goto u
ag:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av + aw
	y = d
	Y = au
	Z = aw
	goto n
C:
	q = e
	B = f
	C = p
	goto e
ah:
	aV = m.Env.PyObject_Str(m, c)
	a = m.M
	if aV != 0 {
		bp = aV
		ag = c
		goto t
	}
	r = c
	i = 0
	v = 282
	goto b
ai:
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	R = c
	ah = aU
	ai = c
	goto s
S:
	ab = 0
	if g == ab {
		D = h
		bb = ab
		goto ab
	}
	q = g
	B = h
	C = ab
	goto e
T:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto D
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if g == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G20
	if b5 != b6 {
		goto ah
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT <= 1073741823 {
		goto ai
	}
	j = c
	goto c
U:
	bU = m.G34
	if aa != bU {
		goto aj
	}
	bV = m.G34
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+44))
	bX = m.T0[bW].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	z = bX
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	if z != 0 {
		n = z
		goto W
	}
	q = e
	B = f
	C = 0
	goto e
aj:
	bY = m.G33
	if aa == bY {
		bZ = m.G33
		b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
		b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		z = b1
		goto E
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[201])))
	b4 = m.Env.PyObject_Format(m, e, b3)
	a = m.M
	z = b4
	goto E
X:
	b8 = m.G34
	if ac != b8 {
		goto ak
	}
	b9 = m.G34
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = cb
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	if A != 0 {
		o = A
		goto Z
	}
	q = e
	B = f
	C = 0
	goto e
ak:
	cc = m.G33
	if ac == cc {
		cd = m.G33
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		A = cf
		goto F
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[201])))
	ci = m.Env.PyObject_Format(m, f, ch)
	a = m.M
	A = ci
	goto F
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(co <= ae) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae + 1
		cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(cp+ae<<2))) = p
		g = e
		h = f
		goto z
	}
	cq = m.Env.PyList_Append(m, c, p)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto I
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	if cq == 0 {
		g = e
		h = f
		goto z
	}
	goto C
	goto C
}
func Fn11972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bv, d, U, V, i, W, bw, c, X, e, Y, Z, C, aa, bx int32
	var ab, ac, s, by, D, bz, bA, bB, ad, bC, ae, af, ag, ah, ai, aj int32
	var ak, b, bD, bE, bF, N, bG, bH, E, bI, bJ, t, al, am, an, l int32
	var ao, bK, ap, bL, aq, bM, bN, ar, as, at, au, av, bO, bP, aw, ax int32
	var ay, u, bQ, bR, bS, bT, v, bU, az, bV, aA, bW, bX, aB, n, aC int32
	var o, aD, aE, bY, aF, bZ, aG, b0, b1, aH, aI, aJ, aK, b2, O, b3 int32
	var w, aL, aM, b4, b5, b6, aN, j, b7, aO, b8, aP, b9, ca, p, aQ int32
	var aR, F, P, cb, cc, cd, aS, aT, ce, cf, h, aU, aV, aW, aX, cg int32
	var ch, aY, aZ, a0, ci, G, Q, a1, H, x, cj, ck, cl, cm, y, cn int32
	var a2, co, a3, cp, cq, a4, R, a5, a6, a7, S, a8, a9, I, J, ba int32
	var bb, bc, bd, be, z, A, bf, bg, K, L, bh, bi, k, bj, f, g int32
	var bk, bl, q, r, bm, bn, bo, bp, bq, br, bs, bt, B int32
	var bu int64
	_, _ = by, bB
	T = 0
	bv = m.G0
	d = bv - 32
	m.G0 = d
	U = 2
	if U < l2 {
		goto D
	}
	V = U
E:
	i = m.Env.PyTuple_FromArray(m, l1+8, V+-2)
	a = m.M
	if i == 0 {
		B = T
		goto c
	}
	if l3 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto h
	}
	if W == 0 {
		goto g
	}
	bw = m.G1
	Fn11973(m, bw+74495, l3)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad < 1073741824 {
		goto F
	}
i:
	ak = m.G1
	Fn11778(m, ak+71044, 250, ak+2537)
	a = m.M
	B = T
c:
	m.G0 = d + 32
	return B
D:
	V = l2
	goto E
d:
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto l
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bs {
		B = r
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		B = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	B = r
	goto c
m:
	q = bl
	r = 0
	goto d
a:
	bk = m.G1
	Fn11778(m, bk+71044, g, bk+2537)
	a = m.M
	bl = f
	goto m
n:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bD != 0 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if bF&16 != 0 {
		goto H
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bH
	E = 253
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	t = Fn11805(m, bJ, d+24, -2147483647, N)
	a = m.M
	if t == N {
		f = b
		g = E
		goto a
	}
	al = 0
	Fn11813(m, t, al, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		f = b
		g = E
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		f = b
		g = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = b
	g = E
	goto a
F:
	aj = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
o:
	bC = *(*int32)(unsafe.Add(a, uint32(C)+152))
	ae = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if ae != 0 {
		b = ae
		goto n
	}
	af = 250
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		f = ag
		g = af
		goto a
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	f = ai
	g = af
	goto a
g:
	if l2 < 2 {
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
J:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
K:
	Z = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[202])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[203])))
	if aa < 1 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bx != 16 {
		goto o
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[203]))) = ac
	s = *(*int32)(unsafe.Add(a, uint32(ab+935412+ac<<2)+1460))
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(s))) = bu
	by = m.Env.PyObject_Init(m, s, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	b = s
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 74495
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D + 7675
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D + 24961
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+94797, d)
	a = m.M
	goto h
b:
	bj = m.G1
	Fn11778(m, bj+71044, k, bj+2537)
	a = m.M
	bl = b
	goto m
p:
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		k = L
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		k = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = L
	goto b
e:
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		q = b
		r = z
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		q = b
		r = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = b
	r = z
	goto d
q:
	be = m.G1
	Fn11778(m, be+71044, bc, be+2537)
	a = m.M
	z = 0
	A = bd
	goto e
r:
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		k = J
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		k = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = J
	goto b
L:
	S = 263
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		k = S
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		k = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = S
	goto b
s:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		z = a5
		A = R
		goto e
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	z = a7
	A = R
	goto e
G:
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n != 0 {
		goto M
	}
	f = b
	g = 262
	goto a
H:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		f = b
		g = 254
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
N:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	bK = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[204])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bL)+76))
	if aq == 0 {
		goto O
	}
	bM = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, l)
	a = m.M
	ar = bM
P:
	if 0 <= ar {
		goto Q
	}
	K = l
	L = 254
	goto p
O:
	bN = m.Env.PyObject_SetAttr(m, c, ap, l)
	a = m.M
	ar = bN
	goto P
Q:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
R:
	av = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aw = m.Env.PyObject_VectorcallMethod(m, bP, d+20, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aw == 0 {
		f = b
		g = 255
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	u = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[214])))
	v = Fn11770(m, u+814572, bQ, b, bR, bS, bT)
	a = m.M
	if v == 0 {
		f = b
		g = 256
		goto a
	}
	bU = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[215])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if aA == 0 {
		goto S
	}
	bW = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, c, az, v)
	a = m.M
	aB = bW
T:
	if 0 <= aB {
		R = v
		goto s
	}
	bc = 260
	bd = v
	goto q
S:
	bX = m.Env.PyObject_SetAttr(m, c, az, v)
	a = m.M
	aB = bX
	goto T
M:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
U:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	o = m.Env.PyNumber_Add(m, n, i)
	a = m.M
	if o == 0 {
		K = n
		L = 262
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[204])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aG == 0 {
		goto V
	}
	b0 = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, o)
	a = m.M
	aH = b0
W:
	if 0 <= aH {
		goto X
	}
	I = o
	J = 262
	goto r
V:
	b1 = m.Env.PyObject_SetAttr(m, c, aF, o)
	a = m.M
	aH = b1
	goto W
X:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aK = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[205])))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[206])))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b2, O, b3)
	a = m.M
	if w == 0 {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		j = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	j = w
x:
	b7 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[204])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aP == 0 {
		goto Z
	}
	b9 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	p = b9
aa:
	if p == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	aQ = d + 24
	aR = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[207])))
	P = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[208])))
	if P != cb {
		goto ab
	}
	aS = 24
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(F+aS)))
	if aT == 0 {
		goto y
	}
	ce = m.T0[aT].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, aQ, -2147483646, 0)
	a = m.M
	h = ce
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if h != 0 {
		goto ae
	}
	f = b
	g = 263
	goto a
Y:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto B
	}
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aM, b5)
	a = m.M
	if b6 != 0 {
		goto af
	}
	f = b
	g = 263
	goto a
B:
	aN = Fn11785(m, O)
	a = m.M
	if aN != 0 {
		j = aN
		goto x
	}
	f = b
	g = 263
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
Z:
	ca = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	p = ca
	goto aa
y:
	cf = m.Env.PyObject_VectorcallDict(m, F, aQ, int32(-2147483646), int32(0))
	a = m.M
	h = cf
	goto ad
ab:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(P)+85)))
	if cc&8 == 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aS = cd
	goto ac
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ch = m.G31
	if cg != ch {
		goto ag
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY <= 1073741823 {
		goto ah
	}
	H = h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	x = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205])))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	y = Fn11770(m, x+814588, cj, b, ck, cl, cm)
	a = m.M
	if y != 0 {
		goto ai
	}
	f = b
	g = 264
	goto a
C:
	if 1073741823 < Q {
		H = G
		goto f
	}
	a1 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		H = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = G
	goto f
ag:
	a0 = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if a0 != 0 {
		goto aj
	}
	I = h
	J = 263
	goto r
ah:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	G = h
	Q = aZ
	goto C
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	G = a0
	Q = ci
	goto C
ai:
	cn = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[215])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(co)+76))
	if a3 == 0 {
		goto ak
	}
	cp = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, y)
	a = m.M
	a4 = cp
al:
	if 0 <= a4 {
		R = y
		goto s
	}
	bc = 266
	bd = y
	goto q
ak:
	cq = m.Env.PyObject_SetAttr(m, c, a2, y)
	a = m.M
	a4 = cq
	goto al
}
