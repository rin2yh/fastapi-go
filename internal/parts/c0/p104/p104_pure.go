//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p103"
	"unsafe"
)

func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, Q, aS, s, R, B, S, C, T, D, aT, aU, E, U, F int32
	var V, t, aV, aW, aX, G, aY, aZ, W, H, I, X, a0, Y, Z, J int32
	var j, k, a1, a2, a3, a4, aa, ab, ac, e, a5, K, a6, n, ad, ae int32
	var a7, a8, a9, af, c, ba, ag, bb, ah, bc, bd, l, be, bf, o, p int32
	var ai, aj, L, N, ak, al, f, g, u, v, d, am, an, ao, ap, aq int32
	var ar, O, bg, bh, bi, bj, as, at, au, av, bk, P, aw, bl, bm, ax int32
	var bn, bo, ay, az, aA, aB, aC, aD, aE, aF, aG, h, aH, i, w, aI int32
	var aJ, x, aK, aL, q, y, bp, bq, br, z, aM, aN, A, aO, aP, aQ int32
	var r int32
	var bs int64
	_, _ = aX, br
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49396
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn389(m, aQ+49377, 1835, aQ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 49396
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+124823, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, K, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		c = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
	c = n
o:
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto C
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	l = bc
D:
	if l == 0 {
		goto E
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G43
	if be == bf {
		goto F
	}
	f = 0
	g = c
	u = b + 68
	v = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	d = Fn400(m, g, u, v)
	a = m.M
	if f == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	O = 1837
	if d == 0 {
		h = O
		goto a
	}
	bg = m.G31
	if d == bg {
		goto r
	}
	bh = m.G30
	if d == bh {
		goto r
	}
	bi = m.G5
	if d != bi {
		goto G
	}
r:
	bj = m.G31
	at = base.B2i32(d == bj)
H:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if at == 0 {
		goto I
	}
	bk = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		i = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[5])))
	i = bm
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = i
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		r = i
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = i
	goto e
t:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	X = W
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		q = H
		goto b
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto K
	}
	J = Y
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = J
	k = b + 56 + J<<2
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto M
	}
	q = j + 1
	goto b
w:
	G = 0
	aY = m.G1
	aZ = Fn526(m, l3, R, b+64, G, b+56, l2, s, aY+49396, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto t
m:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = 0
	aT = m.G1
	aU = Fn526(m, l3, R, b+64, D, b+56, l2, s, aT+49396, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto n
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	aa = j + 4
	if aa != 2 {
		j = aa
		k = k + 16
		goto L
	}
	goto f
a:
	aH = m.G1
	Fn389(m, aH+49377, h, aH+2451)
	a = m.M
	i = 0
	goto j
l:
	h = 1837
	goto a
B:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto R
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	af = Fn411(m, K)
	a = m.M
	if af == 0 {
		goto l
	}
	c = af
	goto o
C:
	bd = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	l = bd
	goto D
u:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto l
E:
	aD = 1837
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		h = aD
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		h = aD
		goto a
	}
	aG = c
	goto u
F:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
S:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
T:
	L = 3
	N = b + 64
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		f = p
		g = o
		u = N
		v = L
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		f = p
		g = o
		u = N
		v = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
	g = o
	u = N
	v = L
	goto h
U:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		h = O
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC == 0 {
		aG = d
		goto u
	}
	h = O
	goto a
G:
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < 0 {
		goto U
	}
	at = as
	goto H
I:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		i = ay
		goto j
	}
	h = 1840
	goto a
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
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
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 72345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn389(m, aQ+72295, 4404, aQ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 72345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+124823, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4414
a:
	aF = m.G1
	Fn389(m, aF+72295, i, aF+2451)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, Q, b+64, H, b+56, l2, s, aY+72345, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn526(m, l3, Q, b+64, E, b+56, l2, s, aT+72345, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4414
	goto a
r:
	ae = Fn411(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4414
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4414
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4415
	goto a
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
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
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 71565
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn389(m, aQ+71517, 4582, aQ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 71565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+124823, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4601
a:
	aF = m.G1
	Fn389(m, aF+71517, i, aF+2451)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, Q, b+64, H, b+56, l2, s, aY+71565, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn526(m, l3, Q, b+64, E, b+56, l2, s, aT+71565, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4601
	goto a
r:
	ae = Fn411(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4601
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4601
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4602
	goto a
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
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
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 71505
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn389(m, aQ+71455, 4604, aQ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 71505
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+124823, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4616
a:
	aF = m.G1
	Fn389(m, aF+71455, i, aF+2451)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, Q, b+64, H, b+56, l2, s, aY+71505, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn526(m, l3, Q, b+64, E, b+56, l2, s, aT+71505, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4616
	goto a
r:
	ae = Fn411(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4616
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4616
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4617
	goto a
}
func Fn840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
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
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 52893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn389(m, aQ+52848, 4619, aQ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 52893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+124823, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4632
a:
	aF = m.G1
	Fn389(m, aF+52848, i, aF+2451)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, Q, b+64, H, b+56, l2, s, aY+52893, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn526(m, l3, Q, b+64, E, b+56, l2, s, aT+52893, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4632
	goto a
r:
	ae = Fn411(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4632
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4632
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4633
	goto a
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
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
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 52812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn389(m, aQ+52766, 4658, aQ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 52812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+124823, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4670
a:
	aF = m.G1
	Fn389(m, aF+52766, i, aF+2451)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, Q, b+64, H, b+56, l2, s, aY+52812, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn526(m, l3, Q, b+64, E, b+56, l2, s, aT+52812, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4670
	goto a
r:
	ae = Fn411(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4670
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4670
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4671
	goto a
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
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
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 90235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn389(m, aQ+90187, 4673, aQ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 90235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+124823, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4687
a:
	aF = m.G1
	Fn389(m, aF+90187, i, aF+2451)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, Q, b+64, H, b+56, l2, s, aY+90235, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn526(m, l3, Q, b+64, E, b+56, l2, s, aT+90235, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4687
	goto a
r:
	ae = Fn411(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4687
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4687
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4688
	goto a
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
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
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 52758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn389(m, aQ+52712, 4690, aQ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 52758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+124823, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4703
a:
	aF = m.G1
	Fn389(m, aF+52712, i, aF+2451)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, Q, b+64, H, b+56, l2, s, aY+52758, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn526(m, l3, Q, b+64, E, b+56, l2, s, aT+52758, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4703
	goto a
r:
	ae = Fn411(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4703
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4703
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4704
	goto a
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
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
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 47672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn389(m, aQ+47626, 4728, aQ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 47672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+124823, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4742
a:
	aF = m.G1
	Fn389(m, aF+47626, i, aF+2451)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, Q, b+64, H, b+56, l2, s, aY+47672, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn526(m, l3, Q, b+64, E, b+56, l2, s, aT+47672, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4742
	goto a
r:
	ae = Fn411(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4742
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4742
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4743
	goto a
}
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, P, aU, s, Q, G, R, H, S, aV, aW, I, T, J, U int32
	var t, aX, aY, aZ, a0, a1, V, K, L, W, a2, X, Y, N, g, h int32
	var a3, a4, a5, a6, Z, aa, u, O, v, ab, a7, ac, ad, k, a8, a9 int32
	var ae, af, ag, ah, ai, c, aj, w, ak, d, al, x, am, ba, an, ao int32
	var f, bb, bc, ap, aq, ar, as, e, at, au, bd, l, be, bf, bg, bh int32
	var bi, n, av, aw, bj, bk, ax, ay, az, aA, aB, o, y, aC, aD, aE int32
	var aF, aG, i, j, aH, z, p, aI, aJ, A, aK, aL, B, aM, aN, q int32
	var C, bl, bm, bn, D, aO, aP, E, aQ, aR, aS, r int32
	var bo, F int64
	_, _, _, _ = aZ, a8, bb, bn
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bo = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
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
	Q = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 50958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+124823, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	aS = m.G1
	Fn938(m, aS+50938, 93, aS+789)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 50958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+124823, b+32)
	a = m.M
	goto c
x:
	q = g + 2
	goto a
y:
	q = g + 3
	goto a
f:
	aa = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	if ab < 1 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if a7 != 12 {
		goto l
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22]))) = ad
	k = *(*int32)(unsafe.Add(a, uint32(ac+923540+ad<<2)+1072))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	a8 = m.Env.PyObject_Init(m, k, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	c = k
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		d = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		d = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ak + 1
	d = w
m:
	al = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[23])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	if am < 1 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ba != 32 {
		goto n
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[24]))) = ao
	f = *(*int32)(unsafe.Add(a, uint32(an+923540+ao<<2)+1108))
	F = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	bb = m.Env.PyObject_Init(m, f, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	e = f
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
C:
	bd = m.G2
	l = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	n = Fn1080(m, be, bd+429, bf, e, bg, bh, bi)
	a = m.M
	if n == 0 {
		o = e
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ax = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if ax != 0 {
		z = c
		p = ax
		goto D
	}
	i = c
	j = 94
b:
	aH = m.G1
	Fn938(m, aH+50938, j, aH+789)
	a = m.M
	z = i
	p = 0
D:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		r = p
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		r = p
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	r = p
	goto e
s:
	V = (2 - l2) & 3
	if V == 0 {
		N = l2
		goto E
	}
	K = l2
	L = b + 72 + l2<<2
	W = V
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 == 0 {
		q = K
		goto a
	}
	X = K + 1
	Y = W + -1
	if Y != 0 {
		K = X
		L = L + 4
		W = Y
		goto F
	}
	N = X
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = N
	h = b + 72 + N<<2
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3 == 0 {
		q = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a4 != 0 {
		goto H
	}
	q = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn1071(m, l3, Q, b+56, b+72, l2, s, a0+50958)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto s
j:
	if l2 != 2 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	aV = m.G1
	aW = Fn1071(m, l3, Q, b+56, b+72, l2, s, aV+50958)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a6 == 0 {
		goto y
	}
	Z = g + 4
	if Z != 2 {
		g = Z
		h = h + 16
		goto G
	}
	goto f
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ae = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ae != 0 {
		c = ae
		goto z
	}
	af = 93
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		j = af
		goto b
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	j = af
	goto b
h:
	y = 94
	aC = m.G1
	Fn938(m, aC+33315, y, aC+789)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		i = c
		j = y
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		i = c
		j = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	j = y
	goto b
n:
	bc = *(*int32)(unsafe.Add(a, uint32(x)+152))
	ap = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if ap != 0 {
		e = ap
		goto A
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		o = aq
		goto h
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	o = as
	goto h
}
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, R, aW, w, S, F, T, G, U, aX, aY, H, V, I, W int32
	var x, aZ, a0, a1, a2, a3, X, J, K, Y, a4, Z, aa, L, n, o int32
	var a5, a6, a7, a8, ab, a9, ac, ad, c, ba, ae, bb, bc, g, af, ag int32
	var ah, bd, y, ai, be, aj, bf, ak, bg, bh, d, al, bi, N, bj, t int32
	var am, an, bk, bl, bm, ao, p, ap, aq, z, O, bn, bo, bp, ar, as int32
	var bq, br, h, at, au, P, av, q, aw, ax, A, ay, az, aA, aB, aC int32
	var aD, i, r, j, k, aE, aF, aG, aH, aI, aJ, s, aK, Q, aL, e int32
	var f, aM, aN, l, B, aO, aP, u, C, bs, bt, bu, D, aQ, aR, E int32
	var aS, aT, aU, v int32
	var bv int64
	_, _ = a1, bu
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	bv = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto l
	}
	S = l1 + l2<<2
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 112386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 30796
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, x+124823, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aU = m.G1
	Fn938(m, aU+112209, 117, aU+789)
	a = m.M
	v = 0
f:
	m.G0 = b + 80
	return v
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 112386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30796
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, C+124823, b+32)
	a = m.M
	goto d
z:
	u = n + 2
	goto a
A:
	u = n + 3
	goto a
g:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[30])))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ae == 0 {
		goto B
	}
	bb = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	g = bb
C:
	if g != 0 {
		goto D
	}
	s = 118
b:
	aK = m.G1
	Fn938(m, aK+112209, s, aK+789)
	a = m.M
	Q = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL == Q {
		l = Q
		goto i
	}
	e = aL
	f = Q
c:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		l = f
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		l = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = f
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		v = l
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		v = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		v = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = l
	goto f
n:
	X = (2 - l2) & 3
	if X == 0 {
		L = l2
		goto E
	}
	J = l2
	K = b + 56 + l2<<2
	Y = X
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		u = J
		goto a
	}
	Z = J + 1
	aa = Y + -1
	if aa != 0 {
		J = Z
		K = K + 4
		Y = aa
		goto F
	}
	L = Z
E:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = L
	o = b + 56 + L<<2
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a5 == 0 {
		u = n
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a6 != 0 {
		goto H
	}
	u = n + 1
	goto a
w:
	a2 = m.G1
	a3 = Fn1071(m, l3, S, b+64, b+56, l2, w, a2+112386)
	a = m.M
	if a3 < 0 {
		goto d
	}
	goto n
l:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto g
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	aX = m.G1
	aY = Fn1071(m, l3, S, b+64, b+56, l2, w, aX+112386)
	a = m.M
	if aY < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto n
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto m
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a7 == 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if a8 == 0 {
		goto A
	}
	ab = n + 4
	if ab != 2 {
		n = ab
		o = o + 16
		goto G
	}
	goto g
B:
	bc = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	g = bc
	goto C
D:
	af = m.Env.PyObject_IsInstance(m, ad, g)
	a = m.M
	if af != -1 {
		goto M
	}
	aC = g
	aD = 118
N:
	i = 0
	r = aC
	j = 0
	k = aD
j:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if j == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		s = k
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		s = k
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		s = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = k
	goto b
M:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if af != 0 {
		goto O
	}
	bd = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[31])))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		e = c
		f = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
	e = c
	f = y
	goto c
O:
	be = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[32])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ak == 0 {
		goto P
	}
	bg = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	d = bg
Q:
	if d != 0 {
		goto R
	}
	s = 120
	goto b
P:
	bh = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	d = bh
	goto Q
R:
	al = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[33])))
	N = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[34])))
	bj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bi, N, bj)
	a = m.M
	if t == 0 {
		goto S
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		p = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = am + 1
	p = t
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = b + 68
	aq = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[35])))
	O = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[36])))
	if O != bn {
		goto T
	}
	ar = 24
U:
	as = *(*int32)(unsafe.Add(a, uint32(z+ar)))
	if as == 0 {
		goto r
	}
	bq = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, ap, -2147483646, 0)
	a = m.M
	h = bq
V:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	P = 120
	av = 0
	if h != 0 {
		goto W
	}
	i = 0
	r = d
	j = av
	k = P
	goto j
t:
	aC = d
	aD = 120
	goto N
S:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto X
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, an, bl)
	a = m.M
	if bm == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	ao = Fn945(m, N)
	a = m.M
	if ao == 0 {
		goto t
	}
	p = ao
	goto q
r:
	br = m.Env.PyObject_VectorcallDict(m, z, ap, int32(-2147483646), int32(0))
	a = m.M
	h = br
	goto V
T:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bo&8 == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O)+28))
	ar = bp
	goto U
W:
	q = m.Env.PySet_New(m, h)
	a = m.M
	if q == 0 {
		i = 0
		r = d
		j = h
		k = P
		goto j
	}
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
	A = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	if A == 0 {
		i = q
		r = d
		j = av
		k = P
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		e = c
		f = A
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		e = c
		f = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = c
	f = A
	goto c
}
func Fn2951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, L, aS, u, N, C, O, D, P, aT, aU, E, Q, F, R int32
	var v, aV, aW, aX, aY, aZ, S, G, H, T, a0, U, V, I, n, o int32
	var a1, a2, a3, a4, W, h, J, X, a5, c, a6, a7, Y, Z, a8, a9 int32
	var i, aa, d, ab, ac, ba, ad, bb, ae, bc, bd, e, be, bf, w, j int32
	var af, ag, ah, ai, bg, aj, K, bh, ak, k, p, q, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, f, g, l, aB int32
	var aC, aD, aE, aF, aG, aH, r, x, aI, aJ, y, aK, aL, s, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, t int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto l
	}
	N = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 96015
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+124823, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aQ = m.G1
	Fn2382(m, aQ+95990, 417, aQ+2328)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 96015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+124823, b+32)
	a = m.M
	goto b
z:
	s = n + 2
	goto a
A:
	s = n + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		c = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a5
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a7 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[39])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Z == 0 {
		goto C
	}
	a8 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, h, Y)
	a = m.M
	i = a8
D:
	if i != 0 {
		goto E
	}
	aa = 0
	f = aa
	g = aa
	l = c
f:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if f == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	aH = m.G1
	Fn2382(m, aH+95990, 418, aH+2328)
	a = m.M
	r = 0
F:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = r
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		t = r
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		t = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = r
	goto d
o:
	S = (2 - l2) & 3
	if S == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 56 + l2<<2
	T = S
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0 == 0 {
		s = G
		goto a
	}
	U = G + 1
	V = T + -1
	if V != 0 {
		G = U
		H = H + 4
		T = V
		goto H
	}
	I = U
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	n = I
	o = b + 56 + I<<2
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a1 == 0 {
		s = n
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a2 != 0 {
		goto J
	}
	s = n + 1
	goto a
w:
	aY = m.G1
	aZ = Fn2878(m, l3, N, b+64, b+56, l2, u, aY+96015)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aT = m.G1
	aU = Fn2878(m, l3, N, b+64, b+56, l2, u, aT+96015)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if a4 == 0 {
		goto A
	}
	W = n + 4
	if W != 2 {
		n = W
		o = o + 16
		goto I
	}
	goto e
C:
	a9 = m.Env.PyObject_GetAttr(m, h, Y)
	a = m.M
	i = a9
	goto D
E:
	d = m.Env.PyNumber_TrueDivide(m, i, a6)
	a = m.M
	if d == 0 {
		f = 0
		g = i
		l = c
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ba = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[40])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ae == 0 {
		goto O
	}
	bc = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	e = bc
P:
	if e != 0 {
		goto Q
	}
	f = d
	g = 0
	l = c
	goto f
O:
	bd = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	e = bd
	goto P
Q:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G43
	if be != bf {
		goto R
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
S:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ag + 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[41])))
	if aj == 0 {
		goto U
	}
	k = aj
	p = w
	q = j
	al = b + 64
	am = 2
V:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
W:
	ao = m.Env.PyObject_Vectorcall(m, p, al, am, k)
	a = m.M
	if q == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if ao == 0 {
		goto g
	}
	r = ao
	goto F
U:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	f = d
	g = e
	l = w
	goto f
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	bh = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[41])))
	if ak == K {
		f = d
		g = e
		l = c
		goto f
	}
	k = ak
	p = c
	q = K
	al = b + 68
	am = -2147483647
	goto V
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, a3, b, N, a4, a5, O, a6, a7, a8, P, a9, F, ba, w, Q int32
	var R, bb, bc, bd, S, T, i, be, U, bf, V, bg, bh, c, x, W int32
	var X, Y, Z, aa, bi, G, bj, y, ab, ac, bk, bl, bm, ad, j, bn int32
	var ae, bo, af, bp, bq, k, ag, ah, br, ai, bs, aj, bt, bu, d, ak int32
	var al, bv, am, H, bw, an, bx, by, e, bz, ao, I, bA, ap, bB, bC int32
	var g, aq, bD, bE, J, K, ar, as, at, au, l, av, h, aw, bF, bG int32
	var s, ax, z, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, E, aO, aP, aQ, aR, o, p, n, q, r, aS, aT, aU int32
	var A, B, C, D, aV, aW, t, u, v, aX, aY, aZ, a0, f, bH, a1 int32
	var bI, a2 int32
	L = 0
	a3 = m.G0
	b = a3 - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		a2 = L
	}
A:
	m.G0 = b + 32
	return a2
i:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = bI
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto i
a:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bH == 0 {
		goto c
	}
	Fn2890(m, 0)
	a = m.M
	a1 = m.G1
	Fn2382(m, a1+10168, f, a1+2328)
	a = m.M
	goto c
d:
	be = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[44])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if V == 0 {
		goto B
	}
	bg = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	c = bg
C:
	x = 725
	W = 0
	if c != 0 {
		goto D
	}
	X = 0
	o = X
	p = X
	n = i
	q = x
	r = W
b:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if o == 0 {
		t = p
		u = q
		v = r
		goto e
	}
	A = o
	B = p
	C = q
	D = r
k:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		t = B
		u = C
		v = D
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		t = B
		u = C
		v = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = B
	u = C
	v = D
e:
	if v == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	if t == 0 {
		f = u
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		f = u
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = u
	goto a
z:
	if l2 != 0 {
		goto E
	}
	f = 725
	goto a
y:
	a5 = m.G5
	if l2 == a5 {
		goto F
	}
	O = 724
	if l2 == 0 {
		f = O
		goto a
	}
	a6 = m.G1
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+79133)
	a = m.M
	f = O
	goto a
F:
	P = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	F = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, a9, F, ba)
	a = m.M
	if w == 0 {
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		i = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
	i = w
	goto d
G:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto l
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, R, bc)
	a = m.M
	if bd != 0 {
		goto H
	}
	f = 725
	goto a
l:
	S = Fn2385(m, F)
	a = m.M
	if S != 0 {
		i = S
		goto d
	}
	f = 725
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
E:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
B:
	bh = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	c = bh
	goto C
m:
	aU = 0
	A = c
	B = aU
	C = 726
	D = aU
	goto k
D:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aa = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[42])))
	G = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[45])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bi, G, bj)
	a = m.M
	if y == 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		j = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
	j = y
o:
	bn = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[46])))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if af == 0 {
		goto K
	}
	bp = m.T0[af].(func(*base.Module, int32, int32) int32)(m, j, ae)
	a = m.M
	k = bp
L:
	if k != 0 {
		goto M
	}
	o = c
	p = 0
	n = j
	q = 726
	r = W
	goto b
J:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto N
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ac, bl)
	a = m.M
	if bm == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ad = Fn2385(m, G)
	a = m.M
	if ad == 0 {
		goto m
	}
	j = ad
	goto o
K:
	bq = m.Env.PyObject_GetAttr(m, j, ae)
	a = m.M
	k = bq
	goto L
M:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	br = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[47])))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aj == 0 {
		goto O
	}
	bt = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, k, ai)
	a = m.M
	d = bt
P:
	if d != 0 {
		goto Q
	}
	A = c
	B = 0
	C = 726
	D = k
	goto k
O:
	bu = m.Env.PyObject_GetAttr(m, k, ai)
	a = m.M
	d = bu
	goto P
Q:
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
	bv = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[39])))
	H = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if an == 0 {
		goto R
	}
	bx = m.T0[an].(func(*base.Module, int32, int32) int32)(m, H, am)
	a = m.M
	e = bx
S:
	if e != 0 {
		goto T
	}
	aq = 0
U:
	o = c
	p = 0
	n = d
	q = 726
	r = aq
	goto b
R:
	by = m.Env.PyObject_GetAttr(m, H, am)
	a = m.M
	e = by
	goto S
V:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G43
	if bD == bE {
		goto W
	}
	l = c
	av = b | 4
	h = 0
	aw = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	bF = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	bG = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[48])))
	if s == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
Z:
	z = m.Env.PyObject_Vectorcall(m, l, av, aw, s)
	a = m.M
	if h == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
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
	aK = 725
	if z == 0 {
		f = aK
		goto a
	}
	aL = Fn2889(m, l0, z, b+28)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if aL == 1 {
		goto aa
	}
	if aL != 0 {
		f = aK
		goto a
	}
	goto c
T:
	bz = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[40])))
	I = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ap == 0 {
		goto ab
	}
	bB = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, I, ao)
	a = m.M
	g = bB
ac:
	if g != 0 {
		goto V
	}
	aq = e
	goto U
ab:
	bC = m.Env.PyObject_GetAttr(m, I, ao)
	a = m.M
	g = bC
	goto ac
W:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar + 1
ad:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
ae:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = J
	av = b
	h = K
	aw = 3
	goto X
Y:
	if h == 0 {
		o = l
		p = g
		n = d
		q = x
		r = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		o = l
		p = g
		n = d
		q = x
		r = e
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		o = l
		p = g
		n = d
		q = x
		r = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = l
	p = g
	n = d
	q = x
	r = e
	goto b
aa:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
}
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aW, b, G, H, i, aX, A, B, I, J, K, aY, aZ, j, L int32
	var N, O, P, Q, R, S, T, t, U, h, C, V, a0, c, a1, W int32
	var X, a2, u, a3, a4, a5, Y, Z, a6, k, aa, a7, ab, a8, ac, a9 int32
	var ba, d, ad, ae, bb, af, bc, bd, D, ag, be, bf, bg, bh, E, ah int32
	var l, ai, aj, bi, ak, bj, al, bk, bl, n, bm, bn, v, o, am, an int32
	var ao, ap, bo, aq, F, bp, ar, p, q, r, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, e, f, g, aI, aJ, aK int32
	var aL, aM, aN, aO, w, x, aP, aQ, aR, aS, y, bq, br, bs, aT, aU int32
	var aV, s int32
	var bt int64
	_, _ = a5, bs
	z = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	G = 1
	if G < l2 {
		goto v
	}
	H = G
w:
	i = m.Env.PyTuple_FromArray(m, l1+4, H+-1)
	a = m.M
	if i == 0 {
		s = z
		goto c
	}
	aX = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	if l2 == 0 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
x:
	J = 1
	if l2 < J {
		goto z
	}
	K = J
A:
	aY = m.G1
	aZ = Fn2878(m, l3, l1+l2<<2, b+64, b+60, K, A, aY+47461)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ < 0 {
		goto B
	}
	if 0 < l2 {
		h = j
		goto e
	}
	L = (1 - l2) & 7
	if L == 0 {
		R = l2
		goto C
	}
	N = l2
	O = L
D:
	if j == 0 {
		goto j
	}
	P = N + 1
	Q = O + -1
	if Q != 0 {
		N = P
		O = Q
		goto D
	}
	R = P
C:
	if uint32(l2+6) < 7 {
		h = j
		goto e
	}
	S = R + -1
E:
	if j == 0 {
		goto j
	}
	T = S + 8
	if T != 0 {
		S = T
		goto E
	}
	h = j
e:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		c = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a0
F:
	a1 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[39])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if X == 0 {
		goto G
	}
	a2 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, h, W)
	a = m.M
	k = a2
H:
	if k != 0 {
		goto I
	}
	aa = 0
	e = aa
	f = aa
	g = c
a:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if f == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if e == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	aO = m.G1
	Fn2382(m, aO+47436, 870, aO+2328)
	a = m.M
	w = 0
J:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		s = w
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		s = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = w
c:
	m.G0 = b + 80
	return s
v:
	H = l2
	goto w
b:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aV = m.G1
	Fn2382(m, aV+47436, 869, aV+2328)
	a = m.M
	s = z
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 47461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125401
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, y+124823, b+32)
	a = m.M
	goto b
G:
	a6 = m.Env.PyObject_GetAttr(m, h, W)
	a = m.M
	k = a6
	goto H
B:
	if j == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 47461
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125401
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+124823, b)
	a = m.M
	goto b
i:
	if l2 < 1 {
		goto K
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	h = t
	goto e
z:
	K = l2
	goto A
I:
	a7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[50])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ac == 0 {
		goto M
	}
	a9 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, k, ab)
	a = m.M
	d = a9
N:
	if d != 0 {
		goto O
	}
	e = 0
	f = k
	g = c
	goto a
M:
	ba = m.Env.PyObject_GetAttr(m, k, ab)
	a = m.M
	d = ba
	goto N
O:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	if af == 0 {
		goto P
	}
	bc = m.G1
	bd = m.Env.Py_EnterRecursiveCall(m, bc+19531)
	a = m.M
	if bd == 0 {
		goto Q
	}
	e = d
	f = 0
	g = c
	goto a
n:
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
	bi = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[40])))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if al == 0 {
		goto R
	}
	bk = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	n = bk
S:
	if n != 0 {
		goto T
	}
	e = 0
	f = l
	g = c
	goto a
P:
	E = 0
	ah = m.Env.PyObject_Call(m, d, i, E)
	a = m.M
	if ah == E {
		e = d
		f = E
		g = c
		goto a
	}
	l = ah
	goto n
Q:
	D = 0
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, d, i, D)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ag != 0 {
		l = ag
		goto n
	}
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be != 0 {
		e = d
		f = D
		g = c
		goto a
	}
	bf = m.G1
	bg = m.G12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.Env.PyErr_SetString(m, bh, bf+56327)
	a = m.M
	e = d
	f = D
	g = c
	goto a
R:
	bl = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	n = bl
	goto S
T:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G43
	if bm != bn {
		goto U
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
W:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bo = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[41])))
	if aq == 0 {
		goto X
	}
	p = aq
	q = o
	r = v
	as = b + 64
	at = 2
Y:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
Z:
	av = m.Env.PyObject_Vectorcall(m, r, as, at, p)
	a = m.M
	if q == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if av == 0 {
		goto d
	}
	w = av
	goto J
aa:
	e = n
	f = l
	g = c
	goto a
X:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	e = n
	f = l
	g = v
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bp = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[41])))
	if ar == F {
		goto aa
	}
	p = ar
	q = F
	r = c
	as = b + 68
	at = -2147483647
	goto Y
}
func Fn3071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, a0, c, n, a1, a2, P, a3, a4, a5, Q, a6, D, a7, u, R int32
	var S, a8, a9, ba, T, U, k, bb, V, B, W, bc, X, E, bd, Y int32
	var be, bf, F, G, Z, aa, ab, bg, H, bh, v, ac, ad, bi, bj, bk int32
	var ae, I, af, h, bl, ag, bm, ah, bn, bo, d, w, ai, aj, ak, bp int32
	var al, J, bq, am, br, bs, i, bt, an, bu, ao, bv, bw, e, ap, aq int32
	var bx, ar, K, by, as, bz, bA, f, bB, bC, L, N, at, au, av, aw int32
	var j, ax, g, ay, bD, bE, bF, o, az, x, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, C, aO, aP, aQ, aR, p, l, q int32
	var r, aS, aT, y, z, A, aU, aV, s, t, aW, aX, b, bG, aY, bH int32
	var aZ int32
	O = 0
	a0 = m.G0
	c = a0 - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		aZ = O
	}
z:
	m.G0 = c + 32
	return aZ
j:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aZ = bH
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto j
a:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bG == 0 {
		goto c
	}
	Fn2890(m, 0)
	a = m.M
	aY = m.G1
	Fn2382(m, aY+80994, b, aY+2328)
	a = m.M
	goto c
e:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	V = m.Env.PyObject_IsInstance(m, bb, k)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == -1 {
		goto A
	}
	if 1073741823 < B {
		goto k
	}
	W = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if V == 0 {
		goto d
	}
	bc = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[39])))
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if Y == 0 {
		goto B
	}
	be = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, E, X)
	a = m.M
	F = be
C:
	if F != 0 {
		goto D
	}
	b = 937
	goto a
y:
	if l2 != 0 {
		goto E
	}
	b = 939
	goto a
x:
	a2 = m.G5
	if l2 == a2 {
		goto F
	}
	P = 935
	if l2 == 0 {
		b = P
		goto a
	}
	a3 = m.G1
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+79133)
	a = m.M
	b = P
	goto a
F:
	Q = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[42])))
	D = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[51])))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, a6, D, a7)
	a = m.M
	if u == 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		k = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
	k = u
	goto e
G:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto l
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, S, a9)
	a = m.M
	if ba != 0 {
		goto H
	}
	b = 936
	goto a
l:
	T = Fn2385(m, D)
	a = m.M
	if T != 0 {
		k = T
		goto e
	}
	b = 936
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
E:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	goto c
f:
	bl = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[44])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ah == 0 {
		goto J
	}
	bn = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, h, ag)
	a = m.M
	d = bn
K:
	w = 939
	if d != 0 {
		goto L
	}
	ai = 0
	p = ai
	l = h
	q = w
	r = ai
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if p == 0 {
		s = q
		t = r
		goto g
	}
	y = p
	z = q
	A = r
n:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		s = z
		t = A
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		s = z
		t = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = z
	t = A
g:
	if t == 0 {
		b = s
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		b = s
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		b = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = s
	goto a
A:
	I = 936
	if 1073741823 < B {
		b = I
		goto a
	}
	af = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		b = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = I
	goto a
d:
	ab = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	H = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bg, H, bh)
	a = m.M
	if v == 0 {
		goto M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		h = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
	h = v
	goto f
B:
	bf = m.Env.PyObject_GetAttr(m, E, X)
	a = m.M
	F = bf
	goto C
D:
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
M:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto o
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ad, bj)
	a = m.M
	if bk != 0 {
		goto N
	}
	b = 939
	goto a
o:
	ae = Fn2385(m, H)
	a = m.M
	if ae != 0 {
		h = ae
		goto f
	}
	b = 939
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
J:
	bo = m.Env.PyObject_GetAttr(m, h, ag)
	a = m.M
	d = bo
	goto K
L:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[39])))
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if am == 0 {
		goto O
	}
	br = m.T0[am].(func(*base.Module, int32, int32) int32)(m, J, al)
	a = m.M
	i = br
P:
	if i != 0 {
		goto Q
	}
	y = d
	z = 940
	A = 0
	goto n
O:
	bs = m.Env.PyObject_GetAttr(m, J, al)
	a = m.M
	i = bs
	goto P
Q:
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[52])))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ao == 0 {
		goto R
	}
	bv = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, i, an)
	a = m.M
	e = bv
S:
	if e != 0 {
		goto T
	}
	p = d
	l = i
	q = 940
	r = 0
	goto b
R:
	bw = m.Env.PyObject_GetAttr(m, i, an)
	a = m.M
	e = bw
	goto S
T:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bx = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[40])))
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	as = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if as == 0 {
		goto U
	}
	bz = m.T0[as].(func(*base.Module, int32, int32) int32)(m, K, ar)
	a = m.M
	f = bz
V:
	if f != 0 {
		goto W
	}
	y = d
	z = 943
	A = e
	goto n
U:
	bA = m.Env.PyObject_GetAttr(m, K, ar)
	a = m.M
	f = bA
	goto V
W:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = m.G43
	if bB == bC {
		goto X
	}
	j = d
	ax = c | 4
	g = 0
	ay = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bD
	bE = m.G31
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bF = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[48])))
	if o == 0 {
		goto Z
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = az + 1
aa:
	x = m.Env.PyObject_Vectorcall(m, j, ax, ay, o)
	a = m.M
	if g == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aK = 939
	if x == 0 {
		b = aK
		goto a
	}
	aL = Fn2889(m, l0, x, c+28)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if aL == 1 {
		goto ab
	}
	if aL != 0 {
		b = aK
		goto a
	}
	goto c
X:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
ad:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	j = L
	ax = c
	g = N
	ay = 3
	goto Y
Z:
	if g == 0 {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		p = j
		l = f
		q = w
		r = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	p = j
	l = f
	q = w
	r = e
	goto b
ab:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
}
func Fn3702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, aV, b, w, aW, aX, I, aY, aZ, a0, J, a1, x, a2, k, K int32
	var L, a3, a4, a5, N, O, P, d, Q, a6, y, a7, l, R, S, a8 int32
	var a9, ba, T, f, bb, U, bc, V, bd, be, h, W, X, bf, bg, z int32
	var A, Y, Z, aa, ab, n, i, ac, ad, o, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, bh, t, ao, ap, B, aq, bi, C, bj, p, ar, as int32
	var bk, bl, bm, at, g, bn, bo, D, E, au, av, aw, ax, q, ay, j int32
	var az, aA, e, aB, aC, aD, aE, F, aF, bp, bq, br, bs, r, aG, G int32
	var aH, aI, aJ, aK, aL, aM, u, aN, aO, s, aP, aQ, v, aR, aS, c int32
	var bt, aT, bu, aU int32
	var bv int64
	H = 0
	aV = m.G0
	b = aV - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aW {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
		aU = H
	}
C:
	m.G0 = b + 32
	return aU
c:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = bu
	goto C
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3462(m, l0)
	a = m.M
	goto c
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto b
	}
	aT = m.G1
	Fn3657(m)
	a = m.M
	Fn3449(m, aT+17205, c, aT+1025)
	a = m.M
	goto b
k:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	v = 609
	if s == 0 {
		c = v
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		c = v
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = v
	goto a
m:
	s = 0
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = B
	aq = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[53])))
	C = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[57])))
	bj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bi, C, bj)
	a = m.M
	if p == 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		g = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	g = p
n:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bo = m.G43
	if bn == bo {
		goto E
	}
	q = g
	ay = b + 4
	j = 0
	az = -2147483648
F:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	e = Fn3439(m, q, ay, az)
	a = m.M
	if j == aA {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	F = 611
	if e == 0 {
		c = F
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
G:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	r = m.Env.PyObject_VectorcallMethod(m, bs, b, int32(-2147483645), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto f
	}
	G = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		aI = G
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH
H:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if r == 0 {
		c = F
		goto a
	}
	aK = Fn3668(m, l0, r, b+28)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if aK == 1 {
		goto I
	}
	if aK != 0 {
		c = F
		goto a
	}
	goto b
g:
	Q = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[53])))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[55])))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a6, y, a7)
	a = m.M
	if l == 0 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		f = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	f = l
q:
	bb = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[56])))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if V == 0 {
		goto K
	}
	bd = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	h = bd
L:
	if h == 0 {
		s = f
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto r
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G43
	if bf == bg {
		goto M
	}
	n = d
	i = 0
	ac = b | 4
	ad = -2147483645
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	bv = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bv, int64(32))
	o = Fn3439(m, n, ac, ad)
	a = m.M
	if i == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ak = 608
	if o == 0 {
		c = ak
		goto a
	}
	al = Fn3668(m, l0, o, b+28)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if al == 1 {
		goto O
	}
	if al != 0 {
		c = ak
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	B = bh
	goto d
B:
	if l2 != 0 {
		goto P
	}
	c = 611
	goto a
A:
	if l2 != 0 {
		goto Q
	}
	c = 608
	goto a
z:
	aX = m.G5
	if l2 == aX {
		goto R
	}
	I = 586
	if l2 == 0 {
		c = I
		goto a
	}
	aY = m.G1
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.Env.PyErr_SetString(m, a0, aY+79133)
	a = m.M
	c = I
	goto a
R:
	J = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[53])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[54])))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a1, x, a2)
	a = m.M
	if k == 0 {
		goto S
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	d = k
	goto g
S:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto v
	}
	a3 = m.G11
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, L, a4)
	a = m.M
	if a5 != 0 {
		goto T
	}
	c = 608
	goto a
v:
	N = Fn3452(m, x)
	a = m.M
	if N != 0 {
		d = N
		goto g
	}
	c = 608
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		B = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
	B = l2
	goto d
P:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto b
J:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto V
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, S, a9)
	a = m.M
	if ba == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	T = Fn3452(m, y)
	a = m.M
	if T == 0 {
		goto m
	}
	f = T
	goto q
K:
	be = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	h = be
	goto L
M:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
W:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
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
	n = z
	i = A
	ac = b
	ad = 4
	goto N
O:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
D:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto x
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, as, bl)
	a = m.M
	if bm != 0 {
		goto Y
	}
	c = 611
	goto a
x:
	at = Fn3452(m, C)
	a = m.M
	if at != 0 {
		g = at
		goto n
	}
	c = 611
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
E:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
Z:
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	q = D
	ay = b
	j = E
	az = 1
	goto F
I:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
}
func Fn4289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aZ, b, a0, I, J, T, a1, a2, l, v, a3, a4, a5, w, U int32
	var c, V, x, a6, a7, y, W, X, z, a8, a9, ba, Y, Z, aa, ab int32
	var bb, ac, bc, ad, bd, be, d, ae, bf, bg, af, ag, ah, p, bh, ai int32
	var bi, A, K, B, C, aj, D, e, q, i, f, bj, bk, ak, bl, L int32
	var al, N, am, O, an, P, ao, ap, bm, bn, bo, aq, ar, bp, as, bq int32
	var at, br, bs, g, au, av, aw, bt, bu, E, ax, Q, ay, az, aA, aB int32
	var aC, aD, aE, aF, F, h, aG, aH, aI, aJ, bv, bw, G, aK, aL, aM int32
	var aN, aO, aP, R, aQ, r, s, t, aR, aS, j, k, aT, n, o, aU int32
	var aV, H, aW, aX, aY, u int32
	var bx int64
	_, _ = a5, ba
	S = 0
	aZ = m.G0
	b = aZ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	a0 = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	if l3 == S {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 56208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 125401
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, z+124823, b)
	a = m.M
b:
	aY = m.G1
	Fn4009(m, aY+56169, 333, aY+2358)
	a = m.M
	u = 0
c:
	m.G0 = b + 64
	return u
e:
	if n == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		u = o
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		u = o
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		u = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	u = o
	goto c
a:
	aT = m.G1
	Fn4009(m, aT+56169, j, aT+2358)
	a = m.M
	n = k
	o = 0
	goto e
A:
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[60])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ad == 0 {
		goto B
	}
	bd = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	d = bd
C:
	if d != 0 {
		goto D
	}
	j = 336
	k = x
	goto a
E:
	if l == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
F:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483647), x)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if y != 0 {
		goto A
	}
	j = 335
	k = x
	goto a
l:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto g
m:
	a1 = m.G1
	a2 = Fn4222(m, l3, l1+l2<<2, b+56, b+52, l2, I, a1+56208)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a2 < 0 {
		goto E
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 56208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125401
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, v+124823, b+32)
	a = m.M
	goto b
y:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto m
B:
	be = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	d = be
	goto C
D:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G20
	if ae == bf {
		goto I
	}
	bg = m.G21
	if ae != bg {
		goto J
	}
I:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto K
	}
	D = 0
	e = d
	q = 0
h:
	i = D
	f = 0
i:
	if q != 0 {
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = m.G20
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj != bk {
		goto M
	}
	if ak <= i {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bl+i<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al < 1073741824 {
		O = L
		an = al
		goto p
	}
	P = L
q:
	F = i + 1
	h = P
N:
	if f == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
O:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	G = m.Env.PyObject_VectorcallMethod(m, bw, b+56, int32(-2147483647), aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if G != 0 {
		goto P
	}
	r = 337
	s = h
	t = e
s:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		j = r
		k = s
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		j = r
		k = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = r
	k = s
	goto a
t:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	R = 0
	aQ = 336
	if p == R {
		j = aQ
		k = R
		goto a
	}
	r = aQ
	s = R
	t = p
	goto s
v:
	if 1073741823 < K {
		D = A
		e = B
		q = C
		goto h
	}
	aj = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		D = A
		e = B
		q = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = A
	e = B
	q = C
	goto h
J:
	p = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if p == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bh)+112))
	if ai == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	A = -1
	K = bi
	B = p
	C = ai
	goto v
K:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	ah = 0
	A = ah
	K = ag
	B = d
	C = ah
	goto v
d:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bp = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[60])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if at == 0 {
		goto Q
	}
	br = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	g = br
R:
	au = 339
	if g == 0 {
		j = au
		k = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = av + 1
S:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	E = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto k
	}
	Q = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		az = Q
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto k
	}
	az = ay
T:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if E == 0 {
		j = au
		k = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		n = f
		o = aD
		goto e
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	n = f
	o = aF
	goto e
L:
	ao = m.T0[q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ao != 0 {
		F = i
		h = ao
		goto N
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto d
	}
	bm = m.G22
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = Fn4043(m, ap, bn)
	a = m.M
	if bo != 0 {
		goto U
	}
	r = 336
	s = f
	t = e
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
	P = O
	goto q
M:
	if ak <= i {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+16+i<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		P = N
		goto q
	}
	O = N
	an = am
	goto p
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
Q:
	bs = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	g = bs
	goto R
P:
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		i = F
		f = h
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aN
	if aN != 0 {
		i = F
		f = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = F
	f = h
	goto i
}
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aO, b, j, aP, aQ, E, aR, aS, aT, aU, F, t, aV, G, aW int32
	var aX, d, p, aY, aZ, a0, a1, H, I, J, K, L, a2, u, a3, k int32
	var N, O, a4, a5, a6, P, h, a7, a8, a9, Q, ba, R, S, q, v int32
	var bb, bc, bd, T, U, be, bf, e, V, W, w, X, bg, bh, bi, l int32
	var Y, x, Z, aa, ab, ac, ad, ae, r, af, ag, ah, ai, aj, g, bj int32
	var bk, y, z, ak, al, am, an, i, n, ao, ap, aq, o, ar, as, at int32
	var au, av, aw, ax, ay, A, az, aA, bl, aB, B, bm, aC, bn, s, aD int32
	var aE, bo, f, aF, aG, bp, bq, br, aH, aI, C, aJ, aK, aL, c, bs int32
	var aM, bt, aN int32
	D = 0
	aO = m.G0
	b = aO - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aP {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		aN = D
	}
y:
	m.G0 = b + 16
	return aN
c:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = bt
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto c
a:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bs == 0 {
		goto b
	}
	aM = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, aM+92653, c, aM+2676)
	a = m.M
	goto b
j:
	aF = 346
	if f == 0 {
		c = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
z:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aH = m.Env.PyObject_VectorcallMethod(m, br, b, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto d
	}
	C = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		aK = C
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ
A:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if aH == 0 {
		c = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	goto b
B:
	bo = m.Env.PyObject_GetAttr(m, B, aB)
	a = m.M
	f = bo
	goto j
C:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
k:
	bl = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[68])))
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aC == 0 {
		goto B
	}
	bn = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, B, aB)
	a = m.M
	f = bn
	goto j
f:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = m.G43
	if bj == bk {
		goto D
	}
	i = 0
	n = g
	ao = b + 4
	ap = -2147483648
E:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	o = Fn4629(m, n, ao, ap)
	a = m.M
	if i == aq {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	av = 345
	if o == 0 {
		c = av
		goto a
	}
	aw = Fn4904(m, l0, o, b+12)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aw == 1 {
		goto C
	}
	if aw != 0 {
		c = av
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto k
F:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		c = p
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = p
	goto a
x:
	if l2 != 0 {
		goto G
	}
	c = 348
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto I
	}
	a7 = m.G1
	a8 = m.G6
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+55529)
	a = m.M
	c = 348
	goto a
w:
	if l2 != 0 {
		goto k
	}
	c = 345
	goto a
v:
	aQ = m.G5
	if l2 == aQ {
		goto J
	}
	E = 343
	if l2 == 0 {
		c = E
		goto a
	}
	aR = m.G1
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+79133)
	a = m.M
	c = E
	goto a
J:
	aU = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[64])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if G == 0 {
		goto K
	}
	aW = m.T0[G].(func(*base.Module, int32, int32) int32)(m, t, F)
	a = m.M
	d = aW
L:
	p = 344
	if d == 0 {
		c = p
		goto a
	}
	aY = m.G31
	if d == aY {
		goto o
	}
	aZ = m.G30
	if d == aZ {
		goto o
	}
	a0 = m.G5
	if d != a0 {
		goto M
	}
o:
	a1 = m.G31
	I = base.B2i32(d == a1)
N:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if I != 0 {
		goto H
	}
	L = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[70])))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a2, u, a3)
	a = m.M
	if k == 0 {
		goto O
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		g = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	g = k
	goto f
K:
	aX = m.Env.PyObject_GetAttr(m, t, F)
	a = m.M
	d = aX
	goto L
M:
	H = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if H < 0 {
		goto F
	}
	I = H
	goto N
O:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto q
	}
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, O, a5)
	a = m.M
	if a6 != 0 {
		goto P
	}
	c = 345
	goto a
q:
	P = Fn4636(m, u)
	a = m.M
	if P != 0 {
		g = P
		goto f
	}
	c = 345
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
I:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	R = b + 4
	S = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[65])))
	v = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66])))
	if v != bb {
		goto R
	}
	T = 24
S:
	U = *(*int32)(unsafe.Add(a, uint32(q+T)))
	if U == 0 {
		goto r
	}
	be = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, R, -2147483646, 0)
	a = m.M
	e = be
T:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	w = 348
	if e == 0 {
		c = w
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
U:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	l = m.Env.PyObject_VectorcallMethod(m, bi, b, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto h
	}
	x = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		aa = x
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
V:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if l == 0 {
		c = w
		goto a
	}
	ac = Fn4904(m, l0, l, b+12)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if ac == 1 {
		goto W
	}
	if ac != 0 {
		c = w
		goto a
	}
	goto b
r:
	bf = m.Env.PyObject_VectorcallDict(m, q, R, int32(-2147483646), int32(0))
	a = m.M
	e = bf
	goto T
R:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if bc&8 == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+28))
	T = bd
	goto S
W:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
D:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
Y:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	i = z
	n = y
	ao = b
	ap = 1
	goto E
}
func Fn4939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aO, b, j, aP, aQ, E, aR, aS, aT, aU, F, t, aV, G, aW int32
	var aX, d, p, aY, aZ, a0, a1, H, I, J, K, L, a2, u, a3, k int32
	var N, O, a4, a5, a6, P, h, a7, a8, a9, Q, ba, R, S, q, v int32
	var bb, bc, bd, T, U, be, bf, e, V, W, w, X, bg, bh, bi, l int32
	var Y, x, Z, aa, ab, ac, ad, ae, r, af, ag, ah, ai, aj, g, bj int32
	var bk, y, z, ak, al, am, an, i, n, ao, ap, aq, o, ar, as, at int32
	var au, av, aw, ax, ay, A, az, aA, bl, aB, B, bm, aC, bn, s, aD int32
	var aE, bo, f, aF, aG, bp, bq, br, aH, aI, C, aJ, aK, aL, c, bs int32
	var aM, bt, aN int32
	D = 0
	aO = m.G0
	b = aO - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aP {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		aN = D
	}
y:
	m.G0 = b + 16
	return aN
c:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = bt
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto c
a:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bs == 0 {
		goto b
	}
	aM = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, aM+117215, c, aM+2676)
	a = m.M
	goto b
j:
	aF = 353
	if f == 0 {
		c = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
z:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aH = m.Env.PyObject_VectorcallMethod(m, br, b, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto d
	}
	C = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		aK = C
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ
A:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if aH == 0 {
		c = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	goto b
B:
	bo = m.Env.PyObject_GetAttr(m, B, aB)
	a = m.M
	f = bo
	goto j
C:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
k:
	bl = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[68])))
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aC == 0 {
		goto B
	}
	bn = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, B, aB)
	a = m.M
	f = bn
	goto j
f:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = m.G43
	if bj == bk {
		goto D
	}
	i = 0
	n = g
	ao = b + 4
	ap = -2147483648
E:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	o = Fn4629(m, n, ao, ap)
	a = m.M
	if i == aq {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	av = 352
	if o == 0 {
		c = av
		goto a
	}
	aw = Fn4904(m, l0, o, b+12)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aw == 1 {
		goto C
	}
	if aw != 0 {
		c = av
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto k
F:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		c = p
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = p
	goto a
x:
	if l2 != 0 {
		goto G
	}
	c = 355
	goto a
H:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto I
	}
	a7 = m.G1
	a8 = m.G6
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+55529)
	a = m.M
	c = 355
	goto a
w:
	if l2 != 0 {
		goto k
	}
	c = 352
	goto a
v:
	aQ = m.G5
	if l2 == aQ {
		goto J
	}
	E = 350
	if l2 == 0 {
		c = E
		goto a
	}
	aR = m.G1
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+79133)
	a = m.M
	c = E
	goto a
J:
	aU = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[64])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if G == 0 {
		goto K
	}
	aW = m.T0[G].(func(*base.Module, int32, int32) int32)(m, t, F)
	a = m.M
	d = aW
L:
	p = 351
	if d == 0 {
		c = p
		goto a
	}
	aY = m.G31
	if d == aY {
		goto o
	}
	aZ = m.G30
	if d == aZ {
		goto o
	}
	a0 = m.G5
	if d != a0 {
		goto M
	}
o:
	a1 = m.G31
	I = base.B2i32(d == a1)
N:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if I != 0 {
		goto H
	}
	L = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[70])))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a2, u, a3)
	a = m.M
	if k == 0 {
		goto O
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		g = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	g = k
	goto f
K:
	aX = m.Env.PyObject_GetAttr(m, t, F)
	a = m.M
	d = aX
	goto L
M:
	H = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if H < 0 {
		goto F
	}
	I = H
	goto N
O:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto q
	}
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, O, a5)
	a = m.M
	if a6 != 0 {
		goto P
	}
	c = 352
	goto a
q:
	P = Fn4636(m, u)
	a = m.M
	if P != 0 {
		g = P
		goto f
	}
	c = 352
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
I:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	R = b + 4
	S = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[65])))
	v = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66])))
	if v != bb {
		goto R
	}
	T = 24
S:
	U = *(*int32)(unsafe.Add(a, uint32(q+T)))
	if U == 0 {
		goto r
	}
	be = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, R, -2147483646, 0)
	a = m.M
	e = be
T:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	w = 355
	if e == 0 {
		c = w
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
U:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	l = m.Env.PyObject_VectorcallMethod(m, bi, b, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto h
	}
	x = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		aa = x
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
V:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if l == 0 {
		c = w
		goto a
	}
	ac = Fn4904(m, l0, l, b+12)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if ac == 1 {
		goto W
	}
	if ac != 0 {
		c = w
		goto a
	}
	goto b
r:
	bf = m.Env.PyObject_VectorcallDict(m, q, R, int32(-2147483646), int32(0))
	a = m.M
	e = bf
	goto T
R:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if bc&8 == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+28))
	T = bd
	goto S
W:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
D:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
Y:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	i = z
	n = y
	ao = b
	ap = 1
	goto E
}
func Fn4949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aO, b, h, aP, aQ, E, aR, aS, aT, aU, F, t, aV, G, aW int32
	var aX, d, p, aY, aZ, a0, a1, H, I, J, K, L, a2, u, a3, k int32
	var N, O, a4, a5, a6, P, i, a7, a8, a9, Q, ba, R, S, q, v int32
	var bb, bc, bd, T, U, be, bf, e, V, W, w, X, bg, bh, bi, bj int32
	var l, Y, x, Z, aa, ab, ac, ad, ae, r, af, ag, ah, ai, aj, g int32
	var bk, bl, y, z, ak, al, am, an, j, n, ao, ap, aq, o, ar, as int32
	var at, au, av, aw, ax, ay, A, az, aA, bm, aB, B, bn, aC, bo, s int32
	var aD, aE, bp, f, aF, aG, bq, br, bs, bt, aH, aI, C, aJ, aK, aL int32
	var c, bu, aM, bv, aN int32
	D = 0
	aO = m.G0
	b = aO - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aP {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		aN = D
	}
y:
	m.G0 = b + 16
	return aN
c:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = bv
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto c
a:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bu == 0 {
		goto b
	}
	aM = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, aM+59683, c, aM+2676)
	a = m.M
	goto b
j:
	aF = 388
	if f == 0 {
		c = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
z:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	br = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aH = m.Env.PyObject_VectorcallMethod(m, bt, b, int32(-2147483645), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto d
	}
	C = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		aK = C
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ
A:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if aH == 0 {
		c = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	goto b
B:
	bp = m.Env.PyObject_GetAttr(m, B, aB)
	a = m.M
	f = bp
	goto j
C:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
k:
	bm = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[68])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if aC == 0 {
		goto B
	}
	bo = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, B, aB)
	a = m.M
	f = bo
	goto j
f:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = m.G43
	if bk == bl {
		goto D
	}
	j = 0
	n = g
	ao = b + 4
	ap = -2147483648
E:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	o = Fn4629(m, n, ao, ap)
	a = m.M
	if j == aq {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	av = 387
	if o == 0 {
		c = av
		goto a
	}
	aw = Fn4904(m, l0, o, b+12)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aw == 1 {
		goto C
	}
	if aw != 0 {
		c = av
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto k
F:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		c = p
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = p
	goto a
x:
	if l2 != 0 {
		goto G
	}
	c = 390
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		goto I
	}
	a7 = m.G1
	a8 = m.G6
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+55529)
	a = m.M
	c = 390
	goto a
w:
	if l2 != 0 {
		goto k
	}
	c = 387
	goto a
v:
	aQ = m.G5
	if l2 == aQ {
		goto J
	}
	E = 385
	if l2 == 0 {
		c = E
		goto a
	}
	aR = m.G1
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+79133)
	a = m.M
	c = E
	goto a
J:
	aU = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[64])))
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if G == 0 {
		goto K
	}
	aW = m.T0[G].(func(*base.Module, int32, int32) int32)(m, t, F)
	a = m.M
	d = aW
L:
	p = 386
	if d == 0 {
		c = p
		goto a
	}
	aY = m.G31
	if d == aY {
		goto o
	}
	aZ = m.G30
	if d == aZ {
		goto o
	}
	a0 = m.G5
	if d != a0 {
		goto M
	}
o:
	a1 = m.G31
	I = base.B2i32(d == a1)
N:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if I != 0 {
		goto H
	}
	L = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69])))
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[70])))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a2, u, a3)
	a = m.M
	if k == 0 {
		goto O
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		g = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	g = k
	goto f
K:
	aX = m.Env.PyObject_GetAttr(m, t, F)
	a = m.M
	d = aX
	goto L
M:
	H = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if H < 0 {
		goto F
	}
	I = H
	goto N
O:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto q
	}
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, O, a5)
	a = m.M
	if a6 != 0 {
		goto P
	}
	c = 387
	goto a
q:
	P = Fn4636(m, u)
	a = m.M
	if P != 0 {
		g = P
		goto f
	}
	c = 387
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
I:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	R = b + 4
	S = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[65])))
	v = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66])))
	if v != bb {
		goto R
	}
	T = 24
S:
	U = *(*int32)(unsafe.Add(a, uint32(q+T)))
	if U == 0 {
		goto r
	}
	be = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, R, -2147483646, 0)
	a = m.M
	e = be
T:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	w = 390
	if e == 0 {
		c = w
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
U:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	l = m.Env.PyObject_VectorcallMethod(m, bj, b, int32(-2147483645), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto h
	}
	x = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		aa = x
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
V:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if l == 0 {
		c = w
		goto a
	}
	ac = Fn4904(m, l0, l, b+12)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if ac == 1 {
		goto W
	}
	if ac != 0 {
		c = w
		goto a
	}
	goto b
r:
	bf = m.Env.PyObject_VectorcallDict(m, q, R, int32(-2147483646), int32(0))
	a = m.M
	e = bf
	goto T
R:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if bc&8 == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+28))
	T = bd
	goto S
W:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
D:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
Y:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
Z:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	j = z
	n = y
	ao = b
	ap = 1
	goto E
}
func Fn5925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, aY, b, y, aZ, a0, J, a1, a2, a3, K, a4, z, a5, q, L int32
	var N, a6, a7, a8, O, P, d, Q, a9, A, ba, r, R, S, bb, bc int32
	var bd, T, h, be, U, bf, V, bg, bh, e, W, X, bi, bj, B, C int32
	var Y, Z, aa, ab, i, f, ac, ad, bk, bl, bm, o, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, bn, D, bo, s, ap, aq, bp, bq, br int32
	var ar, t, as, at, j, bs, bt, E, F, au, av, aw, ax, ay, u, az int32
	var p, aA, g, aB, aC, aD, aE, G, aF, bu, bv, bw, v, aG, H, aH int32
	var aI, aJ, aK, aL, aM, w, aN, aO, aP, n, k, l, aQ, aR, aS, aT int32
	var x, aU, aV, c, bx, aW, by, aX int32
	I = 0
	aY = m.G0
	b = aY - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aZ {
	case 0:
		goto y
	case 1:
		goto z
	default:
		aX = I
	}
A:
	m.G0 = b + 32
	return aX
k:
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aX = by
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5738(m, l0)
	a = m.M
	goto k
a:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bx == 0 {
		goto c
	}
	aW = m.G1
	Fn5928(m)
	a = m.M
	Fn5725(m, aW+16698, c, aW+1056)
	a = m.M
	goto c
d:
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[73])))
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[75])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a9, A, ba)
	a = m.M
	if r == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		h = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	h = r
l:
	be = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if V == 0 {
		goto C
	}
	bg = m.T0[V].(func(*base.Module, int32, int32) int32)(m, h, U)
	a = m.M
	e = bg
D:
	if e != 0 {
		goto E
	}
	n = d
	k = h
	l = 0
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if k == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	x = 199
	if l == 0 {
		c = x
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		c = x
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = x
	goto a
z:
	if l2 != 0 {
		goto F
	}
	c = 200
	goto a
y:
	a0 = m.G5
	if l2 == a0 {
		goto G
	}
	J = 187
	if l2 == 0 {
		c = J
		goto a
	}
	a1 = m.G1
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+79133)
	a = m.M
	c = J
	goto a
G:
	K = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[74])))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a4, z, a5)
	a = m.M
	if q == 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		d = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
	d = q
	goto d
H:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto n
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, N, a7)
	a = m.M
	if a8 != 0 {
		goto I
	}
	c = 199
	goto a
n:
	O = Fn5728(m, z)
	a = m.M
	if O != 0 {
		d = O
		goto d
	}
	c = 199
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
F:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
o:
	aP = 0
	n = d
	k = aP
	l = aP
	goto b
B:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto K
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, S, bc)
	a = m.M
	if bd == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	T = Fn5728(m, A)
	a = m.M
	if T == 0 {
		goto o
	}
	h = T
	goto l
C:
	bh = m.Env.PyObject_GetAttr(m, h, U)
	a = m.M
	e = bh
	goto D
E:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G43
	if bi == bj {
		goto L
	}
	i = d
	f = 0
	ac = b | 4
	ad = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[77])))
	if o == 0 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
O:
	af = m.Env.PyObject_Vectorcall(m, i, ac, ad, o)
	a = m.M
	if f == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if af != 0 {
		goto P
	}
	c = 199
	goto a
L:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
R:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	i = B
	f = C
	ac = b
	ad = 3
	goto M
g:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = m.G43
	if bs == bt {
		goto S
	}
	ay = b + 4
	u = j
	az = -2147483648
	p = 0
T:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = Fn5717(m, u, ay, az)
	a = m.M
	if p == aA {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	G = 200
	if g == 0 {
		c = G
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
U:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	v = m.Env.PyObject_VectorcallMethod(m, bw, b, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto i
	}
	H = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		aI = H
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH
V:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if v == 0 {
		c = G
		goto a
	}
	aK = Fn5927(m, l0, v, b+28)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if aK == 1 {
		goto W
	}
	if aK != 0 {
		c = G
		goto a
	}
	goto c
N:
	t = 0
	if f == t {
		n = i
		k = t
		l = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		n = i
		k = t
		l = e
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		n = i
		k = t
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = i
	k = t
	l = e
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = af
	ao = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[73])))
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[79])))
	bo = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, D, bo)
	a = m.M
	if s == 0 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		j = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
	j = s
	goto g
X:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto w
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br != 0 {
		goto Y
	}
	c = 200
	goto a
w:
	ar = Fn5728(m, D)
	a = m.M
	if ar != 0 {
		j = ar
		goto g
	}
	c = 200
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
Z:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	ay = b
	u = E
	az = 1
	p = F
	goto T
W:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
}
func Fn5937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, aY, b, y, aZ, a0, J, a1, a2, a3, K, a4, z, a5, q, L int32
	var N, a6, a7, a8, O, P, d, Q, a9, A, ba, r, R, S, bb, bc int32
	var bd, T, h, be, U, bf, V, bg, bh, e, W, X, bi, bj, B, C int32
	var Y, Z, aa, ab, i, f, ac, ad, bk, bl, bm, o, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, bn, D, bo, s, ap, aq, bp, bq, br int32
	var ar, t, as, at, j, bs, bt, E, F, au, av, aw, ax, ay, u, az int32
	var p, aA, g, aB, aC, aD, aE, G, aF, bu, bv, bw, v, aG, H, aH int32
	var aI, aJ, aK, aL, aM, w, aN, aO, aP, n, k, l, aQ, aR, aS, aT int32
	var x, aU, aV, c, bx, aW, by, aX int32
	I = 0
	aY = m.G0
	b = aY - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aZ {
	case 0:
		goto y
	case 1:
		goto z
	default:
		aX = I
	}
A:
	m.G0 = b + 32
	return aX
k:
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aX = by
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5738(m, l0)
	a = m.M
	goto k
a:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bx == 0 {
		goto c
	}
	aW = m.G1
	Fn5928(m)
	a = m.M
	Fn5725(m, aW+16698, c, aW+1056)
	a = m.M
	goto c
d:
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[73])))
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[75])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a9, A, ba)
	a = m.M
	if r == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		h = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	h = r
l:
	be = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if V == 0 {
		goto C
	}
	bg = m.T0[V].(func(*base.Module, int32, int32) int32)(m, h, U)
	a = m.M
	e = bg
D:
	if e != 0 {
		goto E
	}
	n = d
	k = h
	l = 0
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if k == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	x = 263
	if l == 0 {
		c = x
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		c = x
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = x
	goto a
z:
	if l2 != 0 {
		goto F
	}
	c = 264
	goto a
y:
	a0 = m.G5
	if l2 == a0 {
		goto G
	}
	J = 249
	if l2 == 0 {
		c = J
		goto a
	}
	a1 = m.G1
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+79133)
	a = m.M
	c = J
	goto a
G:
	K = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[74])))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a4, z, a5)
	a = m.M
	if q == 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		d = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
	d = q
	goto d
H:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto n
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, N, a7)
	a = m.M
	if a8 != 0 {
		goto I
	}
	c = 263
	goto a
n:
	O = Fn5728(m, z)
	a = m.M
	if O != 0 {
		d = O
		goto d
	}
	c = 263
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
F:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
o:
	aP = 0
	n = d
	k = aP
	l = aP
	goto b
B:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto K
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, S, bc)
	a = m.M
	if bd == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	T = Fn5728(m, A)
	a = m.M
	if T == 0 {
		goto o
	}
	h = T
	goto l
C:
	bh = m.Env.PyObject_GetAttr(m, h, U)
	a = m.M
	e = bh
	goto D
E:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G43
	if bi == bj {
		goto L
	}
	i = d
	f = 0
	ac = b | 4
	ad = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[80])))
	if o == 0 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
O:
	af = m.Env.PyObject_Vectorcall(m, i, ac, ad, o)
	a = m.M
	if f == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if af != 0 {
		goto P
	}
	c = 263
	goto a
L:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
R:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	i = B
	f = C
	ac = b
	ad = 3
	goto M
g:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = m.G43
	if bs == bt {
		goto S
	}
	ay = b + 4
	u = j
	az = -2147483648
	p = 0
T:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = Fn5717(m, u, ay, az)
	a = m.M
	if p == aA {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	G = 264
	if g == 0 {
		c = G
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
U:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	v = m.Env.PyObject_VectorcallMethod(m, bw, b, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto i
	}
	H = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		aI = H
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH
V:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if v == 0 {
		c = G
		goto a
	}
	aK = Fn5927(m, l0, v, b+28)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if aK == 1 {
		goto W
	}
	if aK != 0 {
		c = G
		goto a
	}
	goto c
N:
	t = 0
	if f == t {
		n = i
		k = t
		l = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		n = i
		k = t
		l = e
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		n = i
		k = t
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = i
	k = t
	l = e
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = af
	ao = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[73])))
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[79])))
	bo = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, D, bo)
	a = m.M
	if s == 0 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		j = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
	j = s
	goto g
X:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto w
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br != 0 {
		goto Y
	}
	c = 264
	goto a
w:
	ar = Fn5728(m, D)
	a = m.M
	if ar != 0 {
		j = ar
		goto g
	}
	c = 264
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
Z:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	ay = b
	u = E
	az = 1
	p = F
	goto T
W:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
}
func Fn5943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, aY, b, y, aZ, a0, J, a1, a2, a3, K, a4, z, a5, q, L int32
	var N, a6, a7, a8, O, P, d, Q, a9, A, ba, r, R, S, bb, bc int32
	var bd, T, h, be, U, bf, V, bg, bh, e, W, X, bi, bj, B, C int32
	var Y, Z, aa, ab, i, f, ac, ad, bk, bl, bm, o, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, bn, D, bo, s, ap, aq, bp, bq, br int32
	var ar, t, as, at, j, bs, bt, E, F, au, av, aw, ax, ay, u, az int32
	var p, aA, g, aB, aC, aD, aE, G, aF, bu, bv, bw, v, aG, H, aH int32
	var aI, aJ, aK, aL, aM, w, aN, aO, aP, n, k, l, aQ, aR, aS, aT int32
	var x, aU, aV, c, bx, aW, by, aX int32
	I = 0
	aY = m.G0
	b = aY - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aZ {
	case 0:
		goto y
	case 1:
		goto z
	default:
		aX = I
	}
A:
	m.G0 = b + 32
	return aX
k:
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aX = by
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5738(m, l0)
	a = m.M
	goto k
a:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bx == 0 {
		goto c
	}
	aW = m.G1
	Fn5928(m)
	a = m.M
	Fn5725(m, aW+16698, c, aW+1056)
	a = m.M
	goto c
d:
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[73])))
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[75])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a9, A, ba)
	a = m.M
	if r == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		h = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	h = r
l:
	be = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[82])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if V == 0 {
		goto C
	}
	bg = m.T0[V].(func(*base.Module, int32, int32) int32)(m, h, U)
	a = m.M
	e = bg
D:
	if e != 0 {
		goto E
	}
	n = d
	k = h
	l = 0
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if k == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	x = 305
	if l == 0 {
		c = x
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		c = x
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = x
	goto a
z:
	if l2 != 0 {
		goto F
	}
	c = 306
	goto a
y:
	a0 = m.G5
	if l2 == a0 {
		goto G
	}
	J = 293
	if l2 == 0 {
		c = J
		goto a
	}
	a1 = m.G1
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+79133)
	a = m.M
	c = J
	goto a
G:
	K = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[74])))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a4, z, a5)
	a = m.M
	if q == 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < L {
		d = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
	d = q
	goto d
H:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto n
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, N, a7)
	a = m.M
	if a8 != 0 {
		goto I
	}
	c = 305
	goto a
n:
	O = Fn5728(m, z)
	a = m.M
	if O != 0 {
		d = O
		goto d
	}
	c = 305
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
F:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
o:
	aP = 0
	n = d
	k = aP
	l = aP
	goto b
B:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto K
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, S, bc)
	a = m.M
	if bd == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	T = Fn5728(m, A)
	a = m.M
	if T == 0 {
		goto o
	}
	h = T
	goto l
C:
	bh = m.Env.PyObject_GetAttr(m, h, U)
	a = m.M
	e = bh
	goto D
E:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G43
	if bi == bj {
		goto L
	}
	i = d
	f = 0
	ac = b | 4
	ad = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[80])))
	if o == 0 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
O:
	af = m.Env.PyObject_Vectorcall(m, i, ac, ad, o)
	a = m.M
	if f == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if af != 0 {
		goto P
	}
	c = 305
	goto a
L:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
R:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto t
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	i = B
	f = C
	ac = b
	ad = 3
	goto M
g:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = m.G43
	if bs == bt {
		goto S
	}
	ay = b + 4
	u = j
	az = -2147483648
	p = 0
T:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = Fn5717(m, u, ay, az)
	a = m.M
	if p == aA {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	G = 306
	if g == 0 {
		c = G
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
U:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	v = m.Env.PyObject_VectorcallMethod(m, bw, b, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto i
	}
	H = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		aI = H
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH
V:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if v == 0 {
		c = G
		goto a
	}
	aK = Fn5927(m, l0, v, b+28)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if aK == 1 {
		goto W
	}
	if aK != 0 {
		c = G
		goto a
	}
	goto c
N:
	t = 0
	if f == t {
		n = i
		k = t
		l = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		n = i
		k = t
		l = e
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		n = i
		k = t
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = i
	k = t
	l = e
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = af
	ao = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[73])))
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[79])))
	bo = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, D, bo)
	a = m.M
	if s == 0 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		j = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
	j = s
	goto g
X:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto w
	}
	bp = m.G11
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br != 0 {
		goto Y
	}
	c = 306
	goto a
w:
	ar = Fn5728(m, D)
	a = m.M
	if ar != 0 {
		j = ar
		goto g
	}
	c = 306
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
Z:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	ay = b
	u = E
	az = 1
	p = F
	goto T
W:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
}
func Fn5947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aZ, b, z, a0, a1, K, a2, a3, a4, L, a5, A, a6, r, N int32
	var O, a7, a8, a9, P, Q, d, R, ba, B, bb, s, S, T, bc, bd int32
	var be, U, h, bf, V, bg, W, bh, bi, e, X, Y, bj, bk, C, D int32
	var Z, aa, ab, ac, i, ad, f, ae, bl, bm, bn, p, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, bo, E, bp, t, aq, ar, bq, br, bs int32
	var as, u, x, at, au, j, bt, bu, F, G, av, aw, ax, ay, az, v int32
	var q, aA, aB, g, aC, aD, aE, aF, H, aG, bv, bw, bx, w, aH, I int32
	var aI, aJ, aK, aL, aM, aN, y, aO, aP, aQ, o, k, l, n, aR, aS int32
	var aT, aU, aV, aW, c, by, aX, bz, aY int32
	J = 0
	aZ = m.G0
	b = aZ - 32
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a0 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		aY = J
	}
A:
	m.G0 = b + 32
	return aY
k:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aY = bz
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5738(m, l0)
	a = m.M
	goto k
a:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if by == 0 {
		goto c
	}
	aX = m.G1
	Fn5928(m)
	a = m.M
	Fn5725(m, aX+16698, c, aX+1056)
	a = m.M
	goto c
d:
	R = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[73])))
	B = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[75])))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, ba, B, bb)
	a = m.M
	if s == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		h = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	h = s
l:
	bf = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[82])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if W == 0 {
		goto C
	}
	bh = m.T0[W].(func(*base.Module, int32, int32) int32)(m, h, V)
	a = m.M
	e = bh
D:
	if e != 0 {
		goto E
	}
	o = d
	k = h
	l = 337
	n = 0
b:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if k == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	if n == 0 {
		c = l
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		c = l
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = l
	goto a
z:
	if l2 != 0 {
		goto F
	}
	c = 340
	goto a
y:
	a1 = m.G5
	if l2 == a1 {
		goto G
	}
	K = 323
	if l2 == 0 {
		c = K
		goto a
	}
	a2 = m.G1
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+79133)
	a = m.M
	c = K
	goto a
G:
	L = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[73])))
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a5, A, a6)
	a = m.M
	if r == 0 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		d = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	d = r
	goto d
H:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto n
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, O, a8)
	a = m.M
	if a9 != 0 {
		goto I
	}
	c = 335
	goto a
n:
	P = Fn5728(m, A)
	a = m.M
	if P != 0 {
		d = P
		goto d
	}
	c = 335
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	goto c
o:
	aQ = 0
	o = d
	k = aQ
	l = 337
	n = aQ
	goto b
B:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, T, bd)
	a = m.M
	if be == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn5728(m, B)
	a = m.M
	if U == 0 {
		goto o
	}
	h = U
	goto l
C:
	bi = m.Env.PyObject_GetAttr(m, h, V)
	a = m.M
	e = bi
	goto D
E:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G43
	if bj == bk {
		goto L
	}
	i = d
	ad = b | 4
	f = 0
	ae = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bl = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	bm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[77])))
	if p == 0 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
O:
	ag = m.Env.PyObject_Vectorcall(m, i, ad, ae, p)
	a = m.M
	if f == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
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
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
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
	if ag != 0 {
		goto P
	}
	c = 335
	goto a
L:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
R:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	i = C
	ad = b
	f = D
	ae = 3
	goto M
g:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bu = m.G43
	if bt == bu {
		goto S
	}
	az = b + 4
	v = j
	q = 0
	aA = -2147483648
T:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = Fn5717(m, v, az, aA)
	a = m.M
	if q == aB {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	H = 340
	if g == 0 {
		c = H
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
U:
	bv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	w = m.Env.PyObject_VectorcallMethod(m, bx, b, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto i
	}
	I = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		aJ = I
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI
V:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if w == 0 {
		c = H
		goto a
	}
	aL = Fn5927(m, l0, w, b+28)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if aL == 1 {
		goto W
	}
	if aL != 0 {
		c = H
		goto a
	}
	goto c
N:
	u = 0
	x = 335
	if f == u {
		o = i
		k = u
		l = x
		n = e
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		o = i
		k = u
		l = x
		n = e
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		o = i
		k = u
		l = x
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = i
	k = u
	l = x
	n = e
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ag
	ap = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[73])))
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[79])))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bo, E, bp)
	a = m.M
	if t == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		j = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
	j = t
	goto g
X:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto w
	}
	bq = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ar, br)
	a = m.M
	if bs != 0 {
		goto Y
	}
	c = 340
	goto a
w:
	as = Fn5728(m, E)
	a = m.M
	if as != 0 {
		j = as
		goto g
	}
	c = 340
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	az = b
	v = F
	q = G
	aA = 1
	goto T
W:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
}
func Fn6446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aV, b, O, P, d, B, aW, C, D, Q, E, R, S, T, aX int32
	var U, aY, V, aZ, W, a0, X, n, Y, F, G, Z, a1, aa, ab, H int32
	var g, h, a2, a3, a4, a5, ac, o, ad, a6, a7, a8, a9, ba, I, bb int32
	var bc, bd, be, ae, p, J, K, af, bf, ag, ah, e, bg, bh, ai, aj int32
	var ak, al, q, bi, bj, bk, c, am, an, ao, ap, aq, bl, i, bm, bn int32
	var bo, bp, bq, r, ar, as, j, at, au, av, aw, ax, ay, f, s, az int32
	var aA, t, aB, aC, u, aD, aE, v, aF, aG, aH, aI, k, w, br, bs int32
	var bt, x, aJ, aK, y, aL, aM, z, aN, aO, A, aP, aQ, aR, aS, aT int32
	var l int32
	var aU, bu, bv, L int64
	_, _, _, _, _ = ba, be, bg, bk, bt
	N = 0
	aV = m.G0
	b = aV - 144
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aU
	O = 2
	if O < l2 {
		goto t
	}
	P = O
u:
	d = m.Env.PyTuple_FromArray(m, l1+8, P+-2)
	a = m.M
	if d == 0 {
		l = N
		goto b
	}
	B = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	bu = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
v:
	S = 2
	if l2 < S {
		goto z
	}
	T = S
A:
	aX = m.G1
	U = 0
	aY = Fn6420(m, l3, l1+l2<<2, b+96, 0, b+128, T, C, aX+9655, U)
	a = m.M
	if aY < U {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if V != 0 {
		n = V
		goto B
	}
	aZ = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < W {
		goto C
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = W + 1
C:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	n = X
B:
	if 1 < l2 {
		goto f
	}
	Y = (2 - l2) & 3
	if Y == 0 {
		H = l2
		goto D
	}
	F = l2
	G = b + 128 + l2<<2
	Z = Y
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a1 == 0 {
		k = F
		goto d
	}
	aa = F + 1
	ab = Z + -1
	if ab != 0 {
		F = aa
		G = G + 4
		Z = ab
		goto E
	}
	H = aa
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 128 + H<<2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a2 == 0 {
		k = g
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a3 != 0 {
		goto G
	}
	k = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 9655
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+124823, b+64)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aT = m.G1
	Fn6307(m, aT+9628, 169, aT+1716)
	a = m.M
	l = N
b:
	m.G0 = b + 144
	return l
t:
	P = l2
	goto u
H:
	k = g + 2
	goto d
I:
	k = g + 3
	goto d
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if v == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aH {
		l = f
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = f
	goto b
q:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	f = ay
	goto a
n:
	at = m.G1
	Fn6307(m, at+9628, 169, at+1716)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		f = 0
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	aw = 0
	if av != 0 {
		f = aw
		goto a
	}
	ax = j
	ay = aw
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
N:
	bl = m.G2
	i = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	r = Fn6443(m, bm, bl+3981, bn, c, bo, bp, bq)
	a = m.M
	if r == 0 {
		j = c
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		f = r
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		ax = c
		ay = r
		goto q
	}
	f = r
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 9655
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, q+124823, b)
	a = m.M
	goto e
P:
	ae = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[93])))
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[94])))
	if af < 1 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bf != 28 {
		goto s
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[94]))) = ah
	e = *(*int32)(unsafe.Add(a, uint32(ag+961236+ah<<2)+848))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	L = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(e))) = L
	bg = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto r
o:
	if l2 < 2 {
		goto O
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 9655
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, I+115467, b+32)
	a = m.M
	goto c
z:
	T = l2
	goto A
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o != 0 {
		goto P
	}
	ad = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad + 9655
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, ad+115467, b+48)
	a = m.M
	goto c
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a4 == 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a5 == 0 {
		goto I
	}
	ac = g + 4
	if ac != 2 {
		g = ac
		h = h + 16
		goto F
	}
	goto f
s:
	bh = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ai = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ai != 0 {
		c = ai
		goto r
	}
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		j = aj
		goto n
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	j = al
	goto n
}
func Fn7001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aR, b, w, n, O, x, P, y, Q, z, R, A, S, B, T int32
	var C, aS, aT, D, U, E, V, F, W, G, X, H, Y, o, aU, aV int32
	var aW, I, aX, aY, Z, J, aa, K, aZ, ab, ac, L, d, e, a0, a1 int32
	var a2, a3, ad, a4, ae, f, g, h, i, c, a5, af, a6, a7, ag, ah int32
	var a8, ai, a9, aj, ba, bb, ak, bc, al, bd, am, be, bf, an, bg, ao int32
	var bh, ap, bi, bj, aq, ar, as, at, p, au, j, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, k, q, bk, bl, bm, r, aF, aG, s, aH, aI int32
	var t, aJ, aK, u, aL, aM, v, aN, aO, aP, l int32
	var aQ, bn, bo, bp int64
	_, _ = aW, bm
	N = 0
	aR = m.G0
	b = aR - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	w = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == N {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto n
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, o+124823, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aP = m.G1
	Fn6820(m, aP+101913, 227, aP+1532)
	a = m.M
	l = 0
d:
	m.G0 = b + 128
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30796
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, q+124823, b+32)
	a = m.M
	goto b
y:
	k = e + 2
	goto a
z:
	k = e + 3
	goto a
e:
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[99])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if af == 0 {
		goto A
	}
	a6 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, i)
	a = m.M
	ag = a6
B:
	ah = 0
	if ah <= ag {
		goto C
	}
	p = 230
j:
	au = m.G1
	Fn6820(m, au+101913, p, au+1532)
	a = m.M
	j = ah
s:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if i == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if f == 0 {
		l = j
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		l = j
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		l = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = j
	goto d
u:
	Z = (1 - l2) & 3
	if Z == 0 {
		L = l2
		goto D
	}
	J = b + 96 + l2<<2
	aa = Z
	K = l2
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if aZ == 0 {
		k = K
		goto a
	}
	ab = K + 1
	ac = aa + -1
	if ac != 0 {
		J = J + 4
		aa = ac
		K = ab
		goto E
	}
	L = ab
D:
	if uint32(l2+-2) < 3 {
		goto e
	}
	d = b + 96 + L<<2
	e = L
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 == 0 {
		k = e
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a1 != 0 {
		goto G
	}
	k = e + 1
	goto a
v:
	I = 0
	aX = m.G1
	aY = Fn6957(m, l3, O, b+64, I, b+96, l2, n, aX+104311, I)
	a = m.M
	if aY < I {
		goto b
	}
	goto u
n:
	if l2 != 5 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	goto e
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	C = 0
	aS = m.G1
	aT = Fn6957(m, l3, O, b+64, C, b+96, l2, n, aS+104311, C)
	a = m.M
	if aT < C {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto u
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto p
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto q
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	goto r
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a2 == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a3 == 0 {
		goto z
	}
	ad = e + 4
	if ad != 5 {
		d = d + 16
		e = ad
		goto F
	}
	goto e
A:
	a7 = m.Env.PyObject_SetAttr(m, c, ae, i)
	a = m.M
	ag = a7
	goto B
C:
	a8 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[100])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if aj == 0 {
		goto R
	}
	ba = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, h)
	a = m.M
	ak = ba
S:
	if 0 <= ak {
		goto T
	}
	p = 231
	goto j
R:
	bb = m.Env.PyObject_SetAttr(m, c, ai, h)
	a = m.M
	ak = bb
	goto S
T:
	bc = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[101])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if am == 0 {
		goto U
	}
	be = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, g)
	a = m.M
	an = be
V:
	if 0 <= an {
		goto W
	}
	p = 232
	goto j
U:
	bf = m.Env.PyObject_SetAttr(m, c, al, g)
	a = m.M
	an = bf
	goto V
W:
	bg = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[102])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bh)+76))
	if ap == 0 {
		goto X
	}
	bi = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, f)
	a = m.M
	aq = bi
Y:
	if 0 <= aq {
		goto Z
	}
	p = 233
	goto j
X:
	bj = m.Env.PyObject_SetAttr(m, c, ao, f)
	a = m.M
	aq = bj
	goto Y
Z:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto s
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto s
}
func Fn9994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, K, o, L, x, N, y, O, z, P, A, aL, aM, B int32
	var Q, C, R, D, S, p, aN, aO, aP, E, aQ, aR, T, U, F, G int32
	var aS, H, I, e, f, aT, aU, aV, aW, V, c, W, j, k, aX, X int32
	var aY, Y, aZ, a0, d, a1, Z, a2, aa, a3, a4, g, ab, ac, a5, a6 int32
	var q, ad, ae, af, ag, ah, ai, aj, ak, a7, a8, r, al, am, an, ao int32
	var ap, aq, ar, as, at, s, au, av, h, aw, i, ax, ay, az, aA, aB int32
	var aC, l, t, a9, ba, bb, u, aD, aE, v, aF, aG, w, aH, aI, aJ int32
	var n int32
	var bc, bd int64
	_, _ = aP, bb
	J = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	if l3 == J {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 6753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30796
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+124823, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aJ = m.G1
	Fn9822(m, aJ+6705, 234, aJ+1085)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 6753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+124823, b+32)
	a = m.M
	goto c
A:
	l = f + 2
	goto a
B:
	l = f + 3
	goto a
C:
	l = l2 + G
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
D:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aX = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[105])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Y == 0 {
		goto E
	}
	aZ = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = aZ
F:
	if d == 0 {
		goto m
	}
	a1 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[106])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if aa == 0 {
		goto G
	}
	a3 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	g = a3
H:
	if g == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+80, int32(-2147483644), int32(0))
	a = m.M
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
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if q != 0 {
		goto I
	}
	h = 235
b:
	aw = m.G1
	Fn9822(m, aw+6705, h, aw+1085)
	a = m.M
	i = 0
q:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		n = i
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		n = i
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = i
	goto e
s:
	T = 3
	U = l2 & T
	if U == T {
		I = l2
		goto J
	}
	F = b + 64 + l2<<2
	G = 0
K:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		goto C
	}
	H = G + 1
	if U^H != 3 {
		F = F + 4
		G = H
		goto K
	}
	I = l2 + H
J:
	if uint32(l2) < 3 {
		goto f
	}
	e = b + 64 + I<<2
	f = I
L:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT == 0 {
		l = f
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aU != 0 {
		goto M
	}
	l = f + 1
	goto a
x:
	E = 0
	aQ = m.G1
	aR = Fn9933(m, l3, L, b+80, E, b+64, l2, o, aQ+6753, E)
	a = m.M
	if aR < E {
		goto c
	}
	goto s
j:
	if l2 != 3 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	A = 0
	aL = m.G1
	aM = Fn9933(m, l3, L, b+80, A, b+64, l2, o, aL+6753, A)
	a = m.M
	if aM < A {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto k
y:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto l
M:
	aV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aV == 0 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aW == 0 {
		goto B
	}
	V = f + 4
	if V != 3 {
		e = e + 16
		f = V
		goto L
	}
	goto f
E:
	a0 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a0
	goto F
m:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	s = 235
	if d == 0 {
		h = s
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		h = s
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		h = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = s
	goto b
G:
	a4 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	g = a4
	goto H
I:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
T:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a8, b+80, int32(-2147483647), ak)
	a = m.M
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
	if r == 0 {
		h = 236
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		i = ap
		goto q
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	i = ar
	goto q
}
func Fn11014(m *base.Module) int32 {
	a := m.M
	var J, b, j, K, k, L, N, l, g, O, P, n, f, Q, R, S int32
	var o, p, T, q, c, U, V, W, X, Y, Z, aa, r, d, ab, ac int32
	var ad, ae, s, t, af, u, e, ag, ah, ai, aj, v, w, ak, x, y int32
	var al, z, A, am, B, h, an, C, D, ao, E, F, ap, G, i, H int32
	var I int32
	var aq, ar, as int64
	J = m.G0
	b = J - 32
	m.G0 = b
	j = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110]))) = k
	if k == 0 {
		goto a
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = m.G1
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[111]))) = l
	if l == 0 {
		goto a
	}
	g = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))) = n
	if n == 0 {
		goto a
	}
	f = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	o = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119]))) = q
	if q == 0 {
		goto a
	}
	c = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	r = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = r
	if r == 0 {
		goto a
	}
	d = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	s = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	v = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[132]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136]))) = B
	if B == 0 {
		goto a
	}
	h = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	aq = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	C = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[141]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[143]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	H = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146]))) = H
	if H != 0 {
		I = 0
		goto b
	}
a:
	I = -1
b:
	m.G0 = b + 32
	return I
}
func Fn11476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aL, b, aM, x, y, G, aN, aO, g, r, aP, aQ, aR, s, H int32
	var c, aS, I, aT, J, aU, t, aV, aW, aX, K, L, aY, i, N, O int32
	var aZ, a0, P, a1, Q, a2, a3, f, a4, a5, a6, a7, R, S, T, U int32
	var V, a8, a9, W, ba, bb, l, X, Y, Z, aa, bc, z, bd, n, ab int32
	var ac, be, bf, bg, ad, e, bh, ae, bi, af, bj, bk, j, bl, bm, A int32
	var B, ag, ah, ai, aj, o, k, ak, al, h, am, an, ao, ap, aq, ar int32
	var bn, as, bo, at, bp, bq, au, av, aw, br, ax, bs, ay, bt, bu, bv int32
	var bw, az, bx, aA, by, aB, bz, bA, C, aC, aD, aE, u, v, aF, aG int32
	var D, E, d, aH, p, w, aI, aJ, aK, q int32
	var bB int64
	_, _ = aR, aX
	F = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aM = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == F {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 7929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125401
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
b:
	aK = m.G1
	Fn11358(m, aK+7900, 374, aK+2301)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
i:
	if i != 0 {
		goto w
	}
	d = 375
a:
	aH = m.G1
	Fn11358(m, aH+7900, d, aH+2301)
	a = m.M
	p = 0
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		q = p
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		q = p
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = p
	goto c
y:
	aY = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	i = aY
	goto i
z:
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	aS = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[148])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if J == 0 {
		goto y
	}
	aU = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	i = aU
	goto i
g:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	c = s
	goto d
h:
	aN = m.G1
	aO = Fn11429(m, l3, l1+l2<<2, b+64, b+60, l2, x, aN+7929)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO < 0 {
		goto z
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 7929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125401
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124823, b+32)
	a = m.M
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
w:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aZ = m.G5
	if i != aZ {
		goto k
	}
	a0 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[149])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Q == 0 {
		goto C
	}
	a2 = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = a2
D:
	if f != 0 {
		goto E
	}
	d = 376
	goto a
e:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = E
	goto a
l:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		d = v
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		d = v
		goto a
	}
	D = u
	E = v
	goto e
F:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC <= 1073741823 {
		goto G
	}
	d = 378
	goto a
k:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[148])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aB == 0 {
		goto H
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	C = bz
I:
	if C != 0 {
		p = C
		goto x
	}
	d = 380
	goto a
C:
	a3 = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = a3
	goto D
E:
	a4 = m.G31
	if f == a4 {
		goto m
	}
	a5 = m.G30
	if f == a5 {
		goto m
	}
	a6 = m.G5
	if f != a6 {
		goto J
	}
m:
	a7 = m.G31
	S = base.B2i32(f == a7)
K:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if S == 0 {
		goto L
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	W = 377
	ba = m.G6
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	l = Fn11369(m, bb, b+68, -2147483647)
	a = m.M
	if l == V {
		d = W
		goto a
	}
	Fn11430(m, l)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		d = W
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	Z = 377
	if Y == 0 {
		D = l
		E = Z
		goto e
	}
	d = Z
	goto a
J:
	R = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= R {
		S = R
		goto K
	}
	u = f
	v = 376
	goto l
L:
	aa = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[150])))
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[151])))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bc, z, bd)
	a = m.M
	if n == 0 {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		e = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	e = n
o:
	bh = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[152])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if af == 0 {
		goto N
	}
	bj = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	j = bj
O:
	if j == 0 {
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = m.G43
	if bl == bm {
		goto P
	}
	o = e
	k = 0
	ak = b + 68
	al = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	h = Fn11369(m, o, ak, al)
	a = m.M
	if k == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if h != 0 {
		goto R
	}
	d = 378
	goto a
M:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto r
	}
	be = m.G11
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ac, bf)
	a = m.M
	if bg != 0 {
		goto S
	}
	d = 378
	goto a
r:
	ad = Fn11374(m, z)
	a = m.M
	if ad != 0 {
		e = ad
		goto o
	}
	d = 378
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
N:
	bk = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	j = bk
	goto O
P:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
U:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	o = A
	k = B
	ak = b + 64
	al = 3
	goto Q
R:
	bn = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[148])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if at == 0 {
		goto V
	}
	bp = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, h)
	a = m.M
	au = bp
W:
	if 0 <= au {
		goto X
	}
	u = h
	v = 378
	goto l
V:
	bq = m.Env.PyObject_SetAttr(m, c, as, h)
	a = m.M
	au = bq
	goto W
X:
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
	br = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[149])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if ay == 0 {
		goto Y
	}
	bt = m.G31
	bu = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, bt)
	a = m.M
	az = bu
Z:
	if 0 <= az {
		goto k
	}
	d = 379
	goto a
Y:
	bv = m.G31
	bw = m.Env.PyObject_SetAttr(m, c, ax, bv)
	a = m.M
	az = bw
	goto Z
H:
	bA = m.Env.PyObject_GetAttr(m, c, aA)
	a = m.M
	C = bA
	goto I
G:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	aE = 378
	if aD != 0 {
		d = aE
		goto a
	}
	D = e
	E = aE
	goto e
}
func Fn13042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, K, aS, A, B, L, aT, aU, N, aV, O, aW, P, C, aX int32
	var s, aY, aZ, a0, t, Q, R, D, S, a1, T, a2, U, E, V, a3 int32
	var a4, F, a5, o, W, u, a6, a7, a8, v, X, Y, Z, aa, a9, ba int32
	var bb, ab, f, bc, ac, bd, ad, be, bf, c, ae, af, ag, bg, G, bh int32
	var p, ah, ai, bi, bj, bk, aj, g, bl, ak, bm, al, bn, bo, d, am int32
	var an, bp, bq, H, I, ao, ap, aq, ar, h, e, as, at, br, bs, n int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, w, aE, aF, x, J, aG int32
	var aH, i, k, j, aI, aJ, aK, aL, l, aM, q, y, aN, aO, z, aP int32
	var aQ, r int32
	var bt int64
	_, _ = a0, a8
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bt = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 83819
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125401
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124823, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	Z = m.G1
	Fn12972(m, Z+83812, 155, Z+3058)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = q
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		r = q
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = q
	goto d
a:
	aM = m.G1
	Fn12972(m, aM+83812, l, aM+3058)
	a = m.M
	q = 0
	goto m
h:
	bc = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[158])))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ad == 0 {
		goto A
	}
	be = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	c = be
B:
	if c != 0 {
		goto C
	}
	x = f
	J = 164
D:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if c == 0 {
		l = J
		goto a
	}
	i = 0
	k = c
	j = J
b:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if i == 0 {
		l = j
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		l = j
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		l = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto a
E:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto p
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, aa, ba)
	a = m.M
	if bb != 0 {
		goto F
	}
	l = 164
	goto a
i:
	V = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[156])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[157])))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a4, F, a5)
	a = m.M
	if o == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		f = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	f = o
	goto h
k:
	if l2 != 1 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a1 = m.G31
	T = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < T {
		goto H
	}
	a2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a2))) = T + 1
H:
	U = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	E = U
	goto i
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
l:
	aT = m.G1
	aU = Fn13018(m, l3, l1+l2<<2, b+64, b+56, l2, A, aT+83819)
	a = m.M
	if aU < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N != 0 {
		C = N
		goto I
	}
	aV = m.G31
	O = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < O {
		goto J
	}
	aW = m.G31
	*(*int32)(unsafe.Add(a, uint32(aW))) = O + 1
J:
	P = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	C = P
I:
	if l2 != 0 {
		E = C
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aX != 0 {
		E = C
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 83819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125401
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+124823, b+32)
	a = m.M
	goto e
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	goto l
p:
	ab = Fn12978(m, F)
	a = m.M
	if ab != 0 {
		f = ab
		goto h
	}
	l = 164
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
A:
	bf = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	c = bf
	goto B
C:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ag = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[156])))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[157])))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bg, G, bh)
	a = m.M
	if p == 0 {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		g = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
	g = p
r:
	bl = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[159])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if al == 0 {
		goto M
	}
	bn = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	d = bn
N:
	if d != 0 {
		goto O
	}
	x = g
	J = 165
	goto D
s:
	i = 0
	k = c
	j = 165
	goto b
L:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto P
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ai, bj)
	a = m.M
	if bk == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aj = Fn12978(m, G)
	a = m.M
	if aj == 0 {
		goto s
	}
	g = aj
	goto r
M:
	bo = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	d = bo
	goto N
O:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G43
	if bp == bq {
		goto Q
	}
	h = c
	e = 0
	as = b + 64 | 4
	at = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	br = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bs = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[160])))
	if n == 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = au + 1
T:
	av = m.Env.PyObject_Vectorcall(m, h, as, at, n)
	a = m.M
	if e == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if av != 0 {
		q = av
		goto m
	}
	l = 164
	goto a
Q:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ao + 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
V:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	h = H
	e = I
	as = b + 64
	at = 2
	goto R
S:
	w = 164
	if e == 0 {
		i = d
		k = h
		j = w
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		i = d
		k = h
		j = w
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		i = d
		k = h
		j = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	k = h
	j = w
	goto b
}
func Fn13879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, aT, b, aU, K, L, V, aV, aW, h, z, aX, aY, aZ, A, W int32
	var c, N, X, q, a0, O, i, a1, Y, P, B, a2, a3, a4, Z, aa int32
	var ab, Q, ac, a5, j, k, l, ad, a6, R, a7, r, ae, af, a8, a9 int32
	var ba, ag, d, ah, ai, aj, ak, bb, bc, bd, be, g, al, am, S, an int32
	var ao, ap, aq, ar, as, C, at, au, D, bf, bg, bh, av, T, E, bi int32
	var bj, bk, aw, n, bl, bm, s, ax, ay, t, bn, bo, u, az, aA, aB int32
	var aC, e, F, v, G, aD, aE, o, f, p, H, aF, aG, I, aH, aI int32
	var aJ, aK, aL, w, x, aM, aN, aO, aP, J, aQ, aR, aS, y int32
	var bp int64
	_, _ = aZ, a4
	U = 0
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	aU = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == U {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 86170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125401
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, B+124823, b)
	a = m.M
a:
	aS = m.G1
	Fn13821(m, aS+86133, 85, aS+2173)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
o:
	ad = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[162])))
	R = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[163])))
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a6, R, a7)
	a = m.M
	if r == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		d = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + 1
	d = r
p:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if aj == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		goto q
	}
	bb = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	g = bb
r:
	if g == 0 {
		au = d
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	if k == S {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	if j == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if l == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	C = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	if C != 0 {
		goto A
	}
	o = g
	f = 0
	p = 91
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aL = m.G1
	Fn13821(m, aL+86133, p, aL+2173)
	a = m.M
	w = 0
	x = o
B:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if x == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		y = w
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		y = w
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aR
	if aR != 0 {
		y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = w
	goto d
C:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
E:
	a5 = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	k = Q
	l = a5
	goto o
F:
	if h == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
G:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	O = a0
H:
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == 0 {
		goto I
	}
	a1 = m.G5
	if i != a1 {
		goto C
	}
I:
	Y = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if Y != 0 {
		O = Y
		goto H
	}
	P = 0
	j = P
	k = P
	l = P
	goto o
m:
	if l2 != 1 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	c = A
	goto l
n:
	aV = m.G1
	aW = Fn13864(m, l3, l1+l2<<2, b+56, b+52, l2, K, aV+86170)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aW < 0 {
		goto F
	}
	if l2 != 0 {
		c = h
		goto l
	}
	if h != 0 {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 86170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125401
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, z+124823, b+32)
	a = m.M
	goto a
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto n
s:
	Fn13805(m, au)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	bf = m.G54
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn13882(m, q, bg)
	a = m.M
	if bh != 0 {
		goto L
	}
	Fn13883(m, q, k, j, l)
	a = m.M
	av = 0
	o = av
	f = av
	p = 88
	goto c
z:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto M
	}
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, af, a9)
	a = m.M
	if ba == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ag = Fn13827(m, R)
	a = m.M
	if ag != 0 {
		d = ag
		goto p
	}
N:
	au = 0
	goto s
q:
	if ai == 0 {
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if bc != 0 {
		bd = Fn13880(m, d, c)
		a = m.M
		g = bd
		goto r
	}
O:
	be = Fn13881(m, d, c)
	a = m.M
	g = be
	goto r
A:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
P:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	w = C
	x = g
	goto B
L:
	T = m.G1
	Fn13821(m, T+86133, 88, T+2173)
	a = m.M
	Fn13884(m, q, b+72, b+76, b+68)
	a = m.M
	E = m.Env.PyObject_Repr(m, c)
	a = m.M
	if E == 0 {
		e = D
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[164])))
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bk = m.G17
	if bj == bk {
		n = E
		goto Q
	}
	aw = Fn13885(m, E, bi)
	a = m.M
	if aw == 0 {
		e = D
		goto b
	}
	n = aw
Q:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[165])))
	s = m.Env.PyUnicode_Concat(m, bm, n)
	a = m.M
	if s != 0 {
		goto R
	}
	e = n
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn13883(m, q, k, j, l)
	a = m.M
	v = 0
	G = 90
	if F == v {
		o = v
		f = e
		p = G
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		o = v
		f = e
		p = G
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		o = v
		f = e
		p = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = v
	f = e
	p = G
	goto c
R:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	bn = m.G57
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	u = Fn13817(m, bo, b+60, -2147483647)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if u == 0 {
		e = t
		goto b
	}
	Fn13870(m, u)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		e = t
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		e = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = t
	goto b
}
func Fn14390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aT, b, aU, A, B, L, C, aV, aW, j, u, aX, aY, aZ, v int32
	var N, c, a0, O, a1, P, a2, w, a3, a4, a5, Q, R, a6, d, r int32
	var S, T, a7, D, a8, s, U, V, a9, ba, bb, W, f, bc, X, bd int32
	var Y, be, bf, g, bg, bh, bi, Z, bj, bk, e, aa, ab, ac, ad, bl int32
	var bm, ae, x, af, bn, ag, bo, bp, bq, ah, y, ai, aj, ak, al, am int32
	var an, ao, br, E, bs, t, ap, aq, bt, bu, bv, ar, h, bw, as, bx int32
	var at, by, bz, i, F, au, bA, av, bB, aw, bC, bD, k, ax, bE, ay int32
	var az, aA, aB, aC, aD, bF, aE, bG, aF, bH, bI, G, H, I, aG, aH int32
	var aI, aJ, aK, aL, l, n, o, p, q, aM, aN, aO, aP, z, aQ, aR int32
	var aS, J int32
	var bJ int64
	_, _ = aZ, a5
	K = 0
	aT = m.G0
	b = aT - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aU = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == K {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 111274
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125401
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+124823, b)
	a = m.M
a:
	aS = m.G1
	Fn14065(m, aS+110982, 464, aS+2827)
	a = m.M
	J = 0
h:
	m.G0 = b + 64
	return J
i:
	r = 465
	S = 0
	if d == S {
		H = r
		goto d
	}
	T = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[168])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[169])))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a7, D, a8)
	a = m.M
	if s == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		f = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
	f = s
j:
	bc = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[170])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if Y == 0 {
		goto C
	}
	be = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	g = be
D:
	if g == 0 {
		aK = f
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+87)))
	if bh&16 == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if Z == 0 {
		goto l
	}
	bj = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	e = bj
E:
	if e != 0 {
		goto F
	}
	l = 0
	n = d
	o = g
	p = f
	q = r
b:
	Fn14020(m, n)
	a = m.M
	Fn14020(m, p)
	a = m.M
	Fn14020(m, o)
	a = m.M
	Fn14020(m, l)
	a = m.M
	aM = m.G1
	Fn14065(m, aM+110982, q, aM+2827)
	a = m.M
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO == aN {
		J = S
		goto h
	}
	aP = aN
	z = aO
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	J = aP
	goto h
H:
	a6 = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	d = a6
	goto i
I:
	if j == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	a0 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[167])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if P == 0 {
		goto H
	}
	a2 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	d = a2
	goto i
f:
	if l2 != 1 {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	c = v
	goto e
g:
	C = 0
	aV = m.G1
	aW = Fn14322(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aV+111274, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aW < C {
		goto I
	}
	if l2 != 0 {
		c = j
		goto e
	}
	if j != 0 {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 111274
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125401
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+124823, b+32)
	a = m.M
	goto a
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto g
k:
	aL = 0
	l = aL
	n = d
	o = aL
	p = aK
	q = r
	goto b
n:
	aK = 0
	goto k
o:
	l = aG
	n = 0
	o = aH
	p = aI
	q = aJ
	goto b
d:
	I = 0
	aG = I
	aH = I
	aI = I
	aJ = H
	goto o
B:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto L
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, V, ba)
	a = m.M
	if bb == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	W = Fn14068(m, D)
	a = m.M
	if W == 0 {
		goto n
	}
	f = W
	goto j
C:
	bf = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	g = bf
	goto D
l:
	bk = m.Env.PyObject_GetAttr(m, f, g)
	a = m.M
	e = bk
	goto E
F:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G20
	if bl != bm {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae <= x {
		goto r
	}
	if x <= ae>>1 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x + 1
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bn+x<<2))) = e
c:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ao = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[168])))
	E = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[169])))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, br, E, bs)
	a = m.M
	if t == 0 {
		goto O
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		h = t
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
	h = t
u:
	bw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[170])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if at == 0 {
		goto P
	}
	by = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	i = by
Q:
	F = 466
	if i != 0 {
		goto R
	}
	au = 0
	aG = h
	aH = au
	aI = au
	aJ = F
	goto o
M:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ah = 0
	y = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483646), ah)
	a = m.M
	if y != 0 {
		goto S
	}
	l = e
	n = d
	o = 0
	p = ah
	q = r
	goto b
r:
	ag = 0
	bo = m.Env.PyList_Append(m, d, e)
	a = m.M
	if ag <= bo {
		goto c
	}
	l = e
	n = d
	o = 0
	p = ag
	q = r
	goto b
S:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
v:
	H = 466
	goto d
O:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto T
	}
	bt = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, aq, bu)
	a = m.M
	if bv == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ar = Fn14068(m, E)
	a = m.M
	if ar == 0 {
		goto v
	}
	h = ar
	goto u
P:
	bz = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	i = bz
	goto Q
R:
	bA = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[172])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aw == 0 {
		goto U
	}
	bC = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	k = bC
V:
	if k != 0 {
		goto W
	}
	ax = 0
	l = h
	n = i
	o = ax
	p = ax
	q = F
	goto b
U:
	bD = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	k = bD
	goto V
W:
	bE = m.Env.PyObject_SetAttr(m, h, i, k)
	a = m.M
	if bE == -1 {
		l = h
		n = i
		o = k
		p = 0
		q = F
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	bF = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[172])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aF == 0 {
		goto X
	}
	bH = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	G = bH
Y:
	if G != 0 {
		aP = G
		z = c
		goto G
	}
	H = 467
	goto d
X:
	bI = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	G = bI
	goto Y
}
