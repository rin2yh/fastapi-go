//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p116"
	"unsafe"
)

func Fn456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a9, b, ba, E, F, R, G, bb, bc, j, x, bd, be, bf, y int32
	var S, h, bg, T, bh, U, bi, z, bj, bk, bl, V, W, bm, f, X int32
	var bn, H, bo, s, Y, Z, bp, bq, br, aa, d, ab, bs, I, bt, t int32
	var ac, ad, bu, bv, bw, ae, e, bx, af, by, ag, bz, bA, g, J, ah int32
	var ai, aj, ak, bB, bC, bD, bE, k, al, am, an, ao, bF, bG, K, L int32
	var ap, aq, ar, as, at, n, u, au, av, c, aw, ax, ay, az, aA, aB int32
	var N, aC, bH, bI, aD, O, aE, aF, aG, aH, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, v, bR, P, A, aI, i, aJ, B, aK, aL, aM, aN, aO, aP int32
	var aQ, C, aR, aS, aT, o, p, q, r, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, l, D, a5, a6, a7, w int32
	var bS int64
	var a8 float64
	_, _ = bf, bl
	Q = 0
	a9 = m.G0
	b = a9 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	ba = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	if l3 == Q {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto a
	}
	if E == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 12934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107899
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, z+107279, b)
	a = m.M
a:
	a7 = m.G1
	Fn277(m, a7+12918, 416, a7+2009)
	a = m.M
	w = 0
b:
	m.G0 = b + 64
	return w
o:
	if f == 0 {
		goto c
	}
	X = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, H, bo)
	a = m.M
	if s == 0 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		d = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y + 1
	d = s
p:
	ab = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bs, I, bt)
	a = m.M
	if t == 0 {
		goto H
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		e = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
	e = t
q:
	bx = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[5])))
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ag == 0 {
		goto I
	}
	bz = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, h, af)
	a = m.M
	g = bz
J:
	J = 0
	if g == J {
		aO = J
		aP = e
		aQ = d
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if aj == 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		goto s
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	k = bB
t:
	if k == 0 {
		o = J
		p = e
		q = d
		r = g
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = m.G32
	if bF == bG {
		goto K
	}
	at = b + 60
	n = 0
	u = d
	au = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	av = 0
	c = Fn261(m, u, at, au, av)
	a = m.M
	if n == av {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	N = 0
	if c == N {
		C = N
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G27
	bI = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[6])))
	if aC != bH {
		goto M
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O&1 == 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto O
	}
	i = c
g:
	aJ = 0
	B = Fn450(m, f, i, aJ)
	a = m.M
	if B != 0 {
		goto P
	}
	aR = aJ
	aS = i
Q:
	aT = 0
	o = aT
	p = aR
	q = aS
	r = aT
u:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if o == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if q == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if r == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	a4 = m.G1
	Fn277(m, a4+12918, 419, a4+2009)
	a = m.M
	l = 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		w = l
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		w = l
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		w = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = l
	goto b
R:
	bm = m.Env.PyObject_GetAttr(m, h, T)
	a = m.M
	f = bm
	goto o
S:
	if j == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
l:
	bg = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if U == 0 {
		goto R
	}
	bi = m.T0[U].(func(*base.Module, int32, int32) int32)(m, h, T)
	a = m.M
	f = bi
	goto o
m:
	if l2 != 1 {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	h = y
	goto l
n:
	G = 0
	bb = m.G1
	bc = Fn411(m, l3, l1+l2<<2, b+56, G, b+52, l2, E, bb+12934, G)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc < G {
		goto S
	}
	if l2 != 0 {
		h = j
		goto l
	}
	if j != 0 {
		h = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 12934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107899
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, x+107279, b+32)
	a = m.M
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto n
d:
	aR = 0
	aS = C
	goto Q
A:
	C = 0
	goto d
G:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto V
	}
	bp = m.G20
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, Z, bq)
	a = m.M
	if br == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aa = Fn278(m, H)
	a = m.M
	if aa == 0 {
		goto A
	}
	d = aa
	goto p
H:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto W
	}
	bu = m.G20
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, ad, bv)
	a = m.M
	if bw == 0 {
		C = d
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ae = Fn278(m, I)
	a = m.M
	if ae == 0 {
		C = d
		goto d
	}
	e = ae
	goto q
I:
	bA = m.Env.PyObject_GetAttr(m, h, af)
	a = m.M
	g = bA
	goto J
r:
	o = aO
	p = aP
	q = aQ
	r = 0
	goto u
s:
	if ai == 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if bC != 0 {
		bD = Fn430(m, e, g)
		a = m.M
		k = bD
		goto t
	}
X:
	bE = Fn431(m, e, g)
	a = m.M
	k = bE
	goto t
K:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	at = b + 56
	n = L
	u = K
	au = 2
	goto L
C:
	if 1073741823 < P {
		i = A
		goto g
	}
	aI = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		i = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = A
	goto g
e:
	if v != 0 {
		goto aa
	}
	aO = c
	aP = 0
	aQ = N
	goto r
M:
	bO = m.G25
	if aC != bO {
		goto ab
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bP = m.Env.PyFloat_FromDouble(m, base.F64_add(a8, a8))
	a = m.M
	v = bP
	goto e
N:
	if O&-8 != 8 {
		goto ac
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O&2 != 0 {
		goto ad
	}
	aH = aG
ae:
	bJ = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(aH)<<1)
	a = m.M
	v = bJ
	goto e
O:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	P = aF
	A = c
	goto C
ac:
	bK = m.G27
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	bN = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	v = bN
	goto e
ad:
	aH = 0 - aG
	goto ae
ab:
	bQ = m.Env.PyNumber_Multiply(m, c, aD)
	a = m.M
	v = bQ
	goto e
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bR
	A = v
	goto C
P:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		l = B
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		l = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = B
	goto k
}
func Fn490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a1, b, X, s, Y, C, Z, D, aa, E, ab, F, a2, a3, G int32
	var ac, H, ad, I, ae, t, a4, a5, a6, J, a7, a8, af, ag, K, L int32
	var a9, N, O, g, h, ba, bb, bc, bd, ah, ai, be, bf, bg, bh, P int32
	var bi, j, aj, ak, bj, bk, bl, al, d, bm, bn, Q, R, am, an, ao int32
	var ap, k, i, aq, ar, as, c, at, au, av, aw, ax, bo, S, bp, l int32
	var ay, az, aA, bq, br, bs, T, bt, n, U, aB, aC, aD, bu, V, aE int32
	var bv, bw, f, u, aF, aG, aH, aI, aJ, o, p, aK, aL, aM, aN, e int32
	var v, aO, aP, w, aQ, aR, x, aS, aT, q, y, bx, by, bz, z, aU int32
	var aV, A, aW, aX, B, aY, aZ, a0, r int32
	var bA, bB int64
	_, _ = a6, bz
	W = 0
	a1 = m.G0
	b = a1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	if l3 == W {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto o
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 47353
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+107279, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a0 = m.G1
	Fn277(m, a0+47349, 710, a0+2009)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 47353
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29282
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+107279, b+32)
	a = m.M
	goto b
D:
	q = h + 2
	goto a
E:
	q = h + 3
	goto a
F:
	q = l2 + L
	goto a
e:
	ai = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, P, bi)
	a = m.M
	if j == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		d = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	d = j
r:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G32
	if bm == bn {
		goto H
	}
	k = d
	i = 0
	aq = b + 80 | 4
	ar = -2147483645
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	as = 0
	c = Fn261(m, k, aq, ar, as)
	a = m.M
	if i == as {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if c == 0 {
		goto j
	}
	ax = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[10])))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bo, S, bp)
	a = m.M
	if l == 0 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if ay < 1073741824 {
		goto K
	}
	if c != l {
		goto k
	}
t:
	bu = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[11])))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		f = V
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[11])))
	f = bw
u:
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto L
	}
	aH = f
	aI = 720
M:
	aJ = m.G1
	Fn277(m, aJ+47349, aI, aJ+2009)
	a = m.M
	o = 0
	p = aH
N:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if p == 0 {
		e = o
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		e = o
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		e = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		r = e
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		r = e
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = e
	goto d
w:
	af = 3
	ag = l2 & af
	if ag == af {
		O = l2
		goto O
	}
	K = b + 64 + l2<<2
	L = 0
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		goto F
	}
	N = L + 1
	if ag^N != 3 {
		K = K + 4
		L = N
		goto P
	}
	O = l2 + N
O:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 64 + O<<2
	h = O
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if ba == 0 {
		q = h
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bb != 0 {
		goto R
	}
	q = h + 1
	goto a
A:
	J = 0
	a7 = m.G1
	a8 = Fn411(m, l3, Y, b+80, J, b+64, l2, s, a7+47353, J)
	a = m.M
	if a8 < J {
		goto b
	}
	goto w
o:
	if l2 != 3 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = 0
	a2 = m.G1
	a3 = Fn411(m, l3, Y, b+80, F, b+64, l2, s, a2+47353, F)
	a = m.M
	if a3 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto p
B:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto q
R:
	bc = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bc == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bd == 0 {
		goto E
	}
	ah = h + 4
	if ah != 3 {
		g = g + 16
		h = ah
		goto Q
	}
	goto e
n:
	aH = 0
	aI = 719
	goto M
j:
	aD = m.G1
	Fn277(m, aD+47349, 718, aD+2009)
	a = m.M
	e = 0
	goto f
G:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto Y
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ak, bk)
	a = m.M
	if bl == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	al = Fn278(m, P)
	a = m.M
	if al == 0 {
		goto j
	}
	d = al
	goto r
H:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	k = Q
	i = R
	aq = b + 80
	ar = 4
	goto I
k:
	aC = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aC == 0 {
		goto n
	}
	f = aC
	goto u
y:
	if 1073741823 < U {
		goto z
	}
	aB = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	if c == n {
		goto t
	}
	goto k
J:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	bq = m.G20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, aA, br)
	a = m.M
	if bs == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	T = Fn278(m, S)
	a = m.M
	if T == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	n = T
	U = bt
	goto y
K:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	n = l
	U = az
	goto y
z:
	if c == n {
		goto t
	}
	goto k
L:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = f
	o = u
	p = f
	goto N
}
func Fn492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a0, b, a1, D, E, P, F, a2, a3, j, v, a4, a5, a6, w int32
	var Q, l, R, S, T, U, V, f, a7, a8, W, X, x, a9, ba, bb int32
	var Y, Z, aa, ab, bc, bd, be, bf, G, bg, bh, bi, bj, bk, ac, ad int32
	var H, c, d, bl, bm, ae, af, ag, ah, bn, bo, bp, bq, I, g, br int32
	var bs, bt, bu, ai, aj, ak, al, bv, bw, bx, am, J, an, ao, ap, aq int32
	var by, bz, bA, bB, ar, n, as, bC, bD, bE, o, bF, K, y, at, h int32
	var au, av, aw, ax, ay, e, az, aA, bG, bH, aB, aC, aD, aE, bI, bJ int32
	var bK, bL, L, bM, bN, bO, bP, bQ, k, z, aF, aG, aH, aI, aJ, aK int32
	var A, aL, aM, aN, aO, p, q, r, aP, aQ, aR, s, B, t, aS, aT int32
	var aU, aV, i, C, aW, aX, u int32
	var bR, bS, bT, aY, aZ, N int64
	_, _, _, _ = a6, bb, bk, bQ
	O = 0
	a0 = m.G0
	b = a0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a1 = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	if l3 == O {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 9368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 107899
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, x+107279, b+32)
	a = m.M
a:
	ad = m.G1
	Fn277(m, ad+9364, 736, ad+2009)
	a = m.M
	u = 0
d:
	m.G0 = b + 112
	return u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		u = i
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		u = i
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
m:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if s == 0 {
		i = t
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		i = t
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		i = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto b
o:
	s = aQ
	B = aR
	t = 0
	goto m
c:
	aP = m.G1
	Fn277(m, aP+9364, r, aP+2009)
	a = m.M
	aQ = p
	aR = q
	goto o
f:
	c = H
	d = f
g:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G27
	if bl != bm {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae&1 == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	g = d
p:
	br = m.G26
	if g == br {
		goto q
	}
	bs = m.G14
	if g == bs {
		goto q
	}
	bt = m.G5
	if g != bt {
		goto H
	}
q:
	bu = m.G26
	aj = base.B2i32(g == bu)
I:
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
	if aj == 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G27
	bx = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[13])))
	if bv != bw {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&1 == 0 {
		goto K
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto L
	}
	h = c
i:
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+112))
	if av == 0 {
		goto M
	}
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aw != 0 {
		e = aw
		goto N
	}
	ax = 0
	ay = Fn493(m, ax)
	a = m.M
	if ay == ax {
		goto s
	}
	e = ay
N:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G27
	if bG != bH {
		goto O
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB&1 == 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		k = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
	k = e
u:
	z = Fn494(m, h, k, 1)
	a = m.M
	if z != 0 {
		goto Q
	}
	aJ = h
	aK = e
	A = k
	aL = 742
R:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aO = m.G1
	Fn277(m, aO+9364, aL, aO+2009)
	a = m.M
	aQ = aJ
	aR = aK
	goto o
w:
	ac = m.G1
	Fn277(m, ac+9364, 737, ac+2009)
	a = m.M
	i = 0
	goto b
S:
	bg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, bh+38654, b)
	a = m.M
	goto w
x:
	if G != 0 {
		H = G
		goto f
	}
	p = 0
	q = f
	r = 738
	goto c
T:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[14])))
	bf = m.Env.PyNumber_And(m, f, be)
	a = m.M
	G = bf
	goto x
U:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W&2 == 0 {
		ab = aa
		goto V
	}
	ab = 1073741824 - aa
V:
	bc = m.Env.PyLong_FromLong(m, ab&63)
	a = m.M
	G = bc
	goto x
W:
	if j == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+112))
	if S == 0 {
		goto S
	}
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if T != 0 {
		f = T
		goto X
	}
	U = 0
	V = Fn493(m, U)
	a = m.M
	if V == U {
		goto w
	}
	f = V
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = m.G27
	if a7 != a8 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W&1 == 0 {
		goto U
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		H = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	H = f
	goto f
k:
	if l2 != 1 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	l = w
	goto j
l:
	F = 0
	a2 = m.G1
	a3 = Fn411(m, l3, l1+l2<<2, b+96, F, b+108, l2, D, a2+9368, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a3 < F {
		goto W
	}
	if l2 != 0 {
		l = j
		goto j
	}
	if j != 0 {
		l = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v + 9368
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v + 107899
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, v+107279, b+64)
	a = m.M
	goto a
D:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto l
aa:
	p = h
	q = d
	r = 741
	goto c
y:
	if I != 0 {
		g = I
		goto p
	}
	p = c
	q = d
	r = 739
	goto c
F:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[15])))
	bq = m.Env.PyNumber_And(m, d, bp)
	a = m.M
	I = bq
	goto y
G:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae&2 == 0 {
		ah = ag
		goto ab
	}
	ah = 1073741824 - ag
ab:
	bn = m.Env.PyLong_FromLong(m, ah&64)
	a = m.M
	I = bn
	goto y
H:
	ai = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto I
	}
	aJ = c
	aK = d
	A = g
	aL = 739
	goto R
z:
	if 1073741823 < K {
		h = y
		goto i
	}
	at = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		h = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = y
	goto i
e:
	if o != 0 {
		goto ac
	}
	p = c
	q = d
	r = 740
	goto c
ad:
	bE = m.Env.PyLong_FromLong(m, n<<6)
	a = m.M
	o = bE
	goto e
h:
	bD = m.Env.PyNumber_InPlaceLshift(m, c, am)
	a = m.M
	o = bD
	goto e
A:
	if 288230376151711743 < uint64(N+144115188075855872) {
		goto h
	}
	bC = m.Env.PyLong_FromLongLong(m, N<<6)
	a = m.M
	o = bC
	goto e
ae:
	if uint32(n) < 33554432 {
		goto ad
	}
	N = base.I64_extend_i32_u(n)
	goto A
J:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
af:
	s = c
	B = d
	t = c
	goto m
K:
	ap = J & 2
	aq = int32(uint32(J) >> 3)
	if aq == 1 {
		goto ag
	}
	if aq != 2 {
		goto ah
	}
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aY = bS<<30 | bT
	if ap != 0 {
		goto ai
	}
	aZ = aY
aj:
	N = aZ
	goto A
L:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	K = ao
	y = c
	goto z
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap != 0 {
		goto ak
	}
	n = ar
al:
	if 0 <= n {
		goto ae
	}
	goto h
ah:
	by = m.G27
	bz = *(*int32)(unsafe.Add(a, uint32(by)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	o = bB
	goto e
ai:
	aZ = 0 - aY
	goto aj
ak:
	n = 0 - ar
	goto al
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bF
	y = o
	goto z
s:
	goto aa
M:
	bM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = m.G1
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, bN+38654, b+16)
	a = m.M
	goto s
B:
	if L != 0 {
		k = L
		goto u
	}
	p = h
	q = e
	r = 742
	goto c
O:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[14])))
	bL = m.Env.PyNumber_And(m, e, bK)
	a = m.M
	L = bL
	goto B
P:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aB&2 == 0 {
		aE = aD
		goto am
	}
	aE = 1073741824 - aD
am:
	bI = m.Env.PyLong_FromLong(m, aE&63)
	a = m.M
	L = bI
	goto B
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		c = z
		d = e
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		c = z
		d = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = z
	d = e
	goto g
}
func Fn965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a1, c, a2, I, J, V, K, a3, a4, r, B, a5, a6, a7, C int32
	var W, s, X, d, Y, D, a8, a9, ba, Z, aa, ab, bb, bc, ac, ad int32
	var E, bd, ae, af, ag, e, L, h, f, be, bf, ah, bg, N, ai, O int32
	var aj, ak, P, Q, al, am, bh, bi, bj, an, ao, bk, bl, ap, t, b int32
	var aq, ar, bm, as, bn, at, bo, bp, g, R, au, bq, w, br, bs, S int32
	var bt, bu, bv, o, bw, bx, by, bz, bA, T, av, aw, bB, x, ax, ay int32
	var bC, bD, az, aA, bE, aB, bF, aC, bG, bH, i, aD, aE, F, aF, bI int32
	var bJ, aG, aH, j, aI, G, aJ, bK, bL, aK, aL, aM, aN, aO, k, p int32
	var l, n, aP, aQ, aR, aS, u, v, aT, y, z, aU, aV, aW, aX, q int32
	var H, aY, aZ, a0, A int32
	var bM int64
	_, _ = a7, ba
	U = 0
	a1 = m.G0
	c = a1 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = U
	a2 = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bM
	if l3 == U {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 61274
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 107899
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, D+107279, c)
	a = m.M
a:
	a0 = m.G1
	Fn780(m, a0+61234, 256, a0+2244)
	a = m.M
	A = 0
f:
	m.G0 = c + 80
	return A
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if H == 0 {
		A = q
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		A = q
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		A = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	A = q
	goto f
C:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bb = m.G11
	if ab == bb {
		goto D
	}
	bc = m.G13
	if ab != bc {
		goto E
	}
D:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		ad = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	ad = 0
F:
	ag = 0
	e = s
	L = ad
G:
	h = ag
	f = 0
d:
	if L != 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G11
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be != bf {
		goto I
	}
	if ah <= h {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bg+h<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if ai < 1073741824 {
		ak = ai
		P = N
		goto n
	}
	Q = N
o:
	t = h + 1
	b = Q
J:
	if f == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	bm = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[17])))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if at == 0 {
		goto K
	}
	bo = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	g = bo
L:
	R = 0
	au = 260
	if g != 0 {
		goto M
	}
	k = b
	p = e
	l = au
	n = R
b:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if n == 0 {
		u = k
		v = l
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		u = k
		v = l
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		u = k
		v = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = k
	v = l
e:
	aT = m.G1
	Fn780(m, aT+61234, v, aT+2244)
	a = m.M
	y = 0
	z = u
N:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if z == 0 {
		q = y
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		q = y
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		q = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = y
	goto c
O:
	if r == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
k:
	X = 0
	d = m.Env.PyList_New(m, X)
	a = m.M
	if d != 0 {
		goto C
	}
	Y = m.G1
	Fn780(m, Y+61234, 258, Y+2244)
	a = m.M
	q = X
	goto c
l:
	if l2 != 1 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	s = C
	goto k
m:
	K = 0
	a3 = m.G1
	a4 = Fn927(m, l3, l1+l2<<2, c+64, K, c+76, l2, I, a3+61274, K)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a4 < K {
		goto O
	}
	if l2 != 0 {
		s = r
		goto k
	}
	if r != 0 {
		s = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 61274
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 107899
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, B+107279, c+32)
	a = m.M
	goto a
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = J
	goto m
E:
	E = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if E == 0 {
		u = 0
		v = 259
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if ae != 0 {
		ag = -1
		e = E
		L = ae
		goto G
	}
	af = 0
	k = af
	p = E
	l = 259
	n = af
	goto b
R:
	k = b
	p = e
	l = au
	n = g
	goto b
g:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[18])))
	ap = m.Env.PyUnicode_Join(m, bl, d)
	a = m.M
	if ap != 0 {
		y = ap
		z = f
		goto N
	}
	u = f
	v = 264
	goto e
H:
	al = m.T0[L].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if al != 0 {
		t = h
		b = al
		goto J
	}
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto g
	}
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = Fn804(m, am, bi)
	a = m.M
	if bj != 0 {
		goto S
	}
	k = f
	p = e
	l = 259
	n = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
	Q = P
	goto o
I:
	if ah <= h {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		Q = O
		goto o
	}
	ak = aj
	P = O
	goto n
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
K:
	bp = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	g = bp
	goto L
M:
	bq = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[19])))
	br = m.G5
	if w != br {
		goto T
	}
	bs = m.G5
	if g != bs {
		goto h
	}
	x = 1
i:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if x == 0 {
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = m.G33
	if bC != bD {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		j = b
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 1
	j = b
t:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI <= G {
		goto u
	}
	if G <= aI>>1 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G + 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bK+G<<2))) = j
X:
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		h = t
		f = b
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		h = t
		f = b
		goto d
	}
	aO = j
Y:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = t
	f = b
	goto d
v:
	goto R
Z:
	bB = m.Env.PyUnicode_Equal(m, g, w)
	a = m.M
	x = base.B2i32(bB != 0)
	goto i
h:
	o = m.Env.PyObject_RichCompare(m, g, w, int32(2))
	a = m.M
	if o == 0 {
		goto v
	}
	bw = m.G26
	if o == bw {
		goto w
	}
	bx = m.G14
	if o == bx {
		goto w
	}
	by = m.G5
	if o != by {
		goto aa
	}
w:
	bz = m.G26
	T = base.B2i32(o == bz)
ab:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if T < 0 {
		goto v
	}
	x = T
	goto i
T:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G25
	if S == bt {
		goto h
	}
	bu = m.G27
	if S != bu {
		goto ac
	}
	if g != w {
		goto h
	}
	x = 1
	goto i
ac:
	bv = m.G33
	if S != bv {
		goto h
	}
	if g != w {
		goto Z
	}
	x = 1
	goto i
aa:
	bA = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	T = bA
	goto ab
y:
	k = b
	p = e
	l = aL
	n = aK
	goto b
U:
	bE = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[20])))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aC == 0 {
		goto ad
	}
	bG = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, b, aB)
	a = m.M
	i = bG
ae:
	aD = 263
	if i != 0 {
		goto af
	}
	k = b
	p = e
	l = aD
	n = R
	goto b
V:
	aA = m.Env.PyObject_Str(m, b)
	a = m.M
	if aA != 0 {
		j = aA
		goto t
	}
	k = b
	p = e
	l = 261
	n = R
	goto b
ad:
	bH = m.Env.PyObject_GetAttr(m, b, aB)
	a = m.M
	i = bH
	goto ae
af:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE <= F {
		goto z
	}
	if F <= aE>>1 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bI+F<<2))) = i
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		h = t
		f = b
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		h = t
		f = b
		goto d
	}
	aO = i
	goto Y
z:
	bJ = m.Env.PyList_Append(m, d, i)
	a = m.M
	if bJ == -1 {
		aK = i
		aL = aD
		goto y
	}
	goto ah
u:
	bL = m.Env.PyList_Append(m, d, j)
	a = m.M
	if bL != -1 {
		goto X
	}
	aK = j
	aL = 261
	goto y
}
func Fn2207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, c, N, aS, t, O, A, P, B, Q, aT, aU, C, R, D, S int32
	var u, aV, aW, aX, aY, aZ, T, E, F, U, a0, V, W, G, h, i int32
	var a1, a2, a3, a4, X, b, Y, Z, a5, a6, d, aa, ab, a7, a8, a9 int32
	var ba, ac, ad, g, ae, af, bb, ag, bc, bd, be, bf, k, H, ah, ai int32
	var bg, aj, bh, bi, bj, bk, bl, ak, bm, al, bn, l, bo, I, bp, am int32
	var an, bq, ao, br, bs, bt, bu, n, J, ap, aq, bv, ar, bw, bx, by int32
	var bz, bA, as, bB, at, bC, o, bD, K, bE, au, bF, bG, bH, p, L int32
	var av, aw, bI, ax, bJ, bK, bL, bM, bN, ay, bO, az, bP, q, aA, bQ int32
	var aB, e, aC, aD, bR, bS, r, aE, j, aF, aG, aH, f, v, aI, aJ int32
	var aK, aL, s, w, bT, bU, bV, x, aM, aN, y, aO, aP, aQ, z int32
	var bW int64
	_, _ = aX, bV
	aR = m.G0
	c = aR - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	N = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aS
	bW = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bW
	if l3 == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto q
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto r
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 6682
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 29282
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+107279, c)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if y == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	aQ = m.G1
	Fn2071(m, aQ+6662, 313, aQ+2406)
	a = m.M
	z = 0
m:
	m.G0 = c + 80
	return z
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+72))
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
c:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 6682
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 29282
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, w+107279, c+32)
	a = m.M
	goto d
A:
	s = h + 2
	goto c
B:
	s = h + 3
	goto c
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
C:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	d = m.Env.PyObject_VectorcallMethod(m, a6, c+56, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if d == 0 {
		goto g
	}
	a7 = m.G26
	if d == a7 {
		goto t
	}
	a8 = m.G14
	if d == a8 {
		goto t
	}
	a9 = m.G5
	if d != a9 {
		goto D
	}
t:
	ba = m.G26
	ad = base.B2i32(d == ba)
E:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad != 0 {
		goto F
	}
	if 1073741823 < g {
		goto u
	}
	ae = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 1
G:
	bb = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[24])))
	if b != ag {
		goto H
	}
	e = 1
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	bR = m.G14
	bS = m.G26
	if e != 0 {
		goto I
	}
	r = bR
J:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		f = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	f = r
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if v == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		z = f
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		z = f
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	z = f
	goto m
w:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto K
	}
	E = l2
	F = c + 72 + l2<<2
	U = T
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a0 == 0 {
		s = E
		goto c
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto L
	}
	G = V
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = c + 72 + G<<2
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a1 == 0 {
		s = h
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a2 != 0 {
		goto N
	}
	s = h + 1
	goto c
x:
	aY = m.G1
	aZ = Fn2161(m, l3, O, c+56, c+72, l2, t, aY+6682)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto w
q:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	goto f
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = B
	aT = m.G1
	aU = Fn2161(m, l3, O, c+56, c+72, l2, t, aT+6682)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = A
	goto r
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a3 == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a4 == 0 {
		goto B
	}
	X = h + 4
	if X != 2 {
		h = X
		i = i + 16
		goto M
	}
	goto f
g:
	aH = m.G1
	Fn2071(m, aH+6662, 316, aH+2406)
	a = m.M
	f = 0
	goto b
h:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto g
D:
	ac = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ac < 0 {
		j = d
		goto h
	}
	ad = ac
	goto E
H:
	bc = m.G5
	if b == bc {
		goto S
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G33
	if bd != be {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = k & 32
	ah = int32(uint32(k)>>2) & 7
	if ah == 1 {
		goto U
	}
	if ah != 2 {
		goto V
	}
	if H == 0 {
		goto W
	}
	if k&64 != 0 {
		goto X
	}
	ai = 28
Y:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b+ai))))
	l = bg
i:
	if l != 40 {
		goto o
	}
	e = 1
	goto a
F:
	if 1073741823 < g {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	if g == 1073741823 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto b
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = m.G33
	if bs != bt {
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bu != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = n & 32
	ap = int32(uint32(n)>>2) & 7
	if ap == 1 {
		goto ab
	}
	if ap != 2 {
		goto ac
	}
	if J == 0 {
		goto ad
	}
	if n&64 != 0 {
		goto ae
	}
	aq = 28
af:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+aq))))
	o = bv
j:
	if o != 41 {
		goto p
	}
	e = 1
	goto a
S:
	an = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[25])))
	ao = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[26])))
	e = base.B2i32(bq == ao) | base.B2i32(ao == br)
	goto a
o:
	bp = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[25])))
	if b != am {
		goto Z
	}
	e = 1
	goto a
T:
	bo = m.Env.PyObject_RichCompare(m, b, ag, int32(2))
	a = m.M
	I = Fn2173(m, bo)
	a = m.M
	if I < 0 {
		j = b
		goto h
	}
	if I != 0 {
		e = I
		goto a
	}
	goto o
V:
	if H == 0 {
		goto ag
	}
	if k&64 != 0 {
		goto ah
	}
	ak = 28
ai:
	al = b + ak
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	l = bn
	goto i
W:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	l = bl
	goto i
U:
	if H == 0 {
		goto ak
	}
	if k&64 != 0 {
		goto al
	}
	aj = 28
am:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+aj))))
	l = bh
	goto i
X:
	ai = 20
	goto Y
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	l = bj
	goto i
al:
	aj = 20
	goto am
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = bm
	goto aj
ah:
	ak = 20
	goto ai
p:
	bE = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[26])))
	if b == au {
		e = 1
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = m.G33
	if bF != bG {
		goto an
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH != 1 {
		goto ao
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = p & 32
	av = int32(uint32(p)>>2) & 7
	if av == 1 {
		goto ap
	}
	if av != 2 {
		goto aq
	}
	if L == 0 {
		goto ar
	}
	if p&64 != 0 {
		goto as
	}
	aw = 28
at:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw))))
	q = bI
k:
	if q == 92 {
		aA = 1
		goto au
	}
ao:
	aA = 0
au:
	e = aA
	goto a
aa:
	bD = m.Env.PyObject_RichCompare(m, b, am, int32(2))
	a = m.M
	K = Fn2173(m, bD)
	a = m.M
	if K < 0 {
		j = b
		goto h
	}
	if K != 0 {
		e = K
		goto a
	}
	goto p
ac:
	if J == 0 {
		goto av
	}
	if n&64 != 0 {
		goto aw
	}
	as = 28
ax:
	at = b + as
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	o = bC
	goto j
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	o = bA
	goto j
ab:
	if J == 0 {
		goto az
	}
	if n&64 != 0 {
		goto aA
	}
	ar = 28
aB:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b+ar))))
	o = bw
	goto j
ae:
	aq = 20
	goto af
az:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	o = by
	goto j
aA:
	ar = 20
	goto aB
av:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	at = bB
	goto ay
aw:
	as = 20
	goto ax
an:
	bQ = m.Env.PyObject_RichCompare(m, b, au, int32(2))
	a = m.M
	aB = Fn2173(m, bQ)
	a = m.M
	if aB < 0 {
		j = b
		goto h
	}
	e = aB
	goto a
aq:
	if L == 0 {
		goto aC
	}
	if p&64 != 0 {
		goto aD
	}
	ay = 28
aE:
	az = b + ay
aF:
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	q = bP
	goto k
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	q = bN
	goto k
ap:
	if L == 0 {
		goto aG
	}
	if p&64 != 0 {
		goto aH
	}
	ax = 28
aI:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+ax))))
	q = bJ
	goto k
as:
	aw = 20
	goto at
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	q = bL
	goto k
aH:
	ax = 20
	goto aI
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = bO
	goto aF
aD:
	ay = 20
	goto aE
I:
	r = bS
	goto J
}
func Fn2390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, ac, a8, C, ad, K, ae, L, af, N, a9, ba, O, ag, P int32
	var ah, D, bb, bc, bd, Q, be, bf, ai, R, S, aj, bg, ak, al, T int32
	var q, r, bh, bi, bj, bk, am, an, k, d, bl, U, bm, t, ao, ap int32
	var bn, bo, bp, aq, l, ar, as, at, bq, E, au, br, av, bs, aw, bt int32
	var bu, g, F, s, bv, ax, bw, ay, bx, by, n, c, az, aA, aB, aC int32
	var bz, bA, bB, bC, aD, aE, aF, o, aG, bD, aH, bE, aI, bF, bG, h int32
	var V, bH, aJ, bI, aK, bJ, bK, p, aL, i, aM, aN, aO, aP, u, W int32
	var aQ, X, Y, Z, aR, aa, aS, aT, aU, aV, v, w, x, y, z, aW int32
	var ab, aX, e, f, aY, aZ, j, G, a0, a1, A, H, bL, bM, bN, I int32
	var a2, a3, J, a4, a5, a6, B int32
	var bO int64
	_, _ = bd, bN
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bO = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	if l3 == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto j
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto k
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 92543
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 29282
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, D+107279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	a6 = m.G1
	Fn2266(m, a6+92298, 145, a6+777)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 92543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29282
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, H+107279, b+32)
	a = m.M
	goto c
C:
	A = q + 2
	goto b
D:
	A = q + 3
	goto b
f:
	an = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[29])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[30])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if t == 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		l = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	l = t
l:
	ar = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if ar != -1 {
		goto F
	}
	X = l
	Y = 0
	Z = 146
m:
	aR = 0
	v = X
	w = aR
	x = Y
	y = aR
	z = Z
g:
	Fn2243(m, v)
	a = m.M
	Fn2243(m, x)
	a = m.M
	Fn2243(m, w)
	a = m.M
	Fn2243(m, y)
	a = m.M
	aW = m.G1
	Fn2266(m, aW+92298, z, aW+777)
	a = m.M
	ab = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX == ab {
		j = ab
		goto h
	}
	e = ab
	f = aX
a:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		j = e
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		j = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		B = j
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		B = j
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		B = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	B = j
	goto e
n:
	ai = (2 - l2) & 3
	if ai == 0 {
		T = l2
		goto G
	}
	R = l2
	S = b + 72 + l2<<2
	aj = ai
H:
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if bg == 0 {
		A = R
		goto b
	}
	ak = R + 1
	al = aj + -1
	if al != 0 {
		R = ak
		S = S + 4
		aj = al
		goto H
	}
	T = ak
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = T
	r = b + 72 + T<<2
I:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if bh == 0 {
		A = q
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bi != 0 {
		goto J
	}
	A = q + 1
	goto b
z:
	Q = 0
	be = m.G1
	bf = Fn2356(m, l3, ad, b+56, Q, b+72, l2, C, be+92543, Q)
	a = m.M
	if bf < Q {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto f
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = 0
	a9 = m.G1
	ba = Fn2356(m, l3, ad, b+56, N, b+72, l2, C, a9+92543, N)
	a = m.M
	if ba < N {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto k
J:
	bj = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bj == 0 {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bk == 0 {
		goto D
	}
	am = q + 4
	if am != 2 {
		q = am
		r = r + 16
		goto I
	}
	goto f
o:
	v = 0
	w = aS
	x = aT
	y = aU
	z = aV
	goto g
p:
	aa = 0
	aS = aa
	aT = aa
	aU = aa
	aV = 146
	goto o
E:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto O
	}
	bn = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ap, bo)
	a = m.M
	if bp == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aq = Fn2273(m, U)
	a = m.M
	if aq == 0 {
		goto p
	}
	l = aq
	goto l
F:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ar != 0 {
		goto P
	}
	bq = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[31])))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
Q:
	if d != 0 {
		e = E
		f = d
		goto a
	}
	j = E
	goto h
P:
	br = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[32])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aw == 0 {
		goto R
	}
	bt = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	g = bt
S:
	F = 148
	s = 0
	if g == s {
		aQ = F
		goto r
	}
	bv = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[32])))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ay == 0 {
		goto T
	}
	bx = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	n = bx
U:
	if n == 0 {
		X = s
		Y = g
		Z = F
		goto m
	}
	c = Fn2376(m, g, n)
	a = m.M
	if c != 0 {
		goto V
	}
	v = s
	w = n
	x = g
	y = 0
	z = F
	goto g
R:
	bu = m.Env.PyObject_GetAttr(m, d, av)
	a = m.M
	g = bu
	goto S
r:
	X = s
	Y = 0
	Z = aQ
	goto m
T:
	by = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	n = by
	goto U
V:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bz = m.G26
	if c == bz {
		goto u
	}
	bA = m.G14
	if c == bA {
		goto u
	}
	bB = m.G5
	if c != bB {
		goto W
	}
u:
	bC = m.G26
	aF = base.B2i32(c == bC)
X:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		goto Y
	}
	if 1073741823 < o {
		goto v
	}
	aG = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bD = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[33])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aI == 0 {
		goto Z
	}
	bF = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	h = bF
aa:
	V = 149
	if h == 0 {
		aQ = V
		goto r
	}
	bH = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[33])))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aK == 0 {
		goto ab
	}
	bJ = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, k, aJ)
	a = m.M
	p = bJ
ac:
	if p != 0 {
		goto ad
	}
	aL = 0
	v = s
	w = aL
	x = aL
	y = h
	z = V
	goto g
W:
	aD = 0
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aD <= aE {
		aF = aE
		goto X
	}
	aS = 0
	aT = aD
	aU = c
	aV = F
	goto o
w:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	e = W
	f = d
	goto a
ab:
	bK = m.Env.PyObject_GetAttr(m, k, aJ)
	a = m.M
	p = bK
	goto ac
Y:
	if 1073741823 < o {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		W = c
		goto w
	}
	e = c
	f = d
	goto a
Z:
	bG = m.Env.PyObject_GetAttr(m, d, aH)
	a = m.M
	h = bG
	goto aa
ad:
	i = Fn2376(m, h, p)
	a = m.M
	if i == 0 {
		v = s
		w = p
		x = 0
		y = h
		z = V
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	if u == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		e = i
		f = d
		goto a
	}
	W = i
	goto w
}
func Fn2808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, bd, b, e, S, T, o, U, V, W, be, J, K, X, Y, Z int32
	var bf, bg, aa, bh, ab, bi, ac, B, ad, L, N, ae, bj, af, ag, O int32
	var u, v, bk, bl, bm, bn, ah, P, ai, bo, aj, bp, ak, q, w, al int32
	var bq, br, am, bs, an, bt, C, bu, bv, bw, bx, h, by, ao, Q, bz int32
	var ap, bA, aq, bB, bC, x, bD, ar, as, bE, at, bF, au, bG, c, bH int32
	var av, bI, aw, bJ, bK, d, p, R, r, ax, f, ay, az, g, bL, aA int32
	var bM, bN, aB, bO, bP, bQ, bR, aC, D, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, i, j, k, l, n, aS, y, z int32
	var aT, aU, E, aV, aW, F, aX, aY, aZ, a0, a1, a2, a3, A, G, bS int32
	var bT, bU, H, a4, a5, I, a6, a7, a8, a9, ba, bb, bc, s int32
	var bV int64
	_, _ = bw, bU
	t = 0
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == t {
		s = t
		goto b
	}
	S = 1
	if S < l2 {
		goto A
	}
	T = S
B:
	o = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if o != 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		s = t
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		a3 = t
		goto l
	}
	s = t
b:
	m.G0 = b + 80
	return s
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bc = m.G1
	Fn2591(m, bc+9930, 1142, bc+2886)
	a = m.M
	s = t
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 10040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 107899
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, G+107279, b+32)
	a = m.M
	goto h
D:
	A = v + 2
	goto d
E:
	A = v + 3
	goto d
l:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = a3
	goto b
C:
	W = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	bV = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto h
	}
	if J == 0 {
		goto o
	}
	if l2 == 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
F:
	Y = 1
	if l2 < Y {
		goto H
	}
	Z = Y
I:
	bf = m.G1
	bg = Fn2694(m, l3, l1+l2<<2, b+56, e, b+72, Z, J, bf+10040, 1)
	a = m.M
	if bg < 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa != 0 {
		B = aa
		goto J
	}
	bh = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ab {
		goto K
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ab + 1
K:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	B = ac
J:
	if 0 < l2 {
		q = B
		goto e
	}
	ad = (1 - l2) & 3
	if ad == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 72 + l2<<2
	ae = ad
M:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if bj == 0 {
		A = L
		goto d
	}
	af = L + 1
	ag = ae + -1
	if ag != 0 {
		L = af
		N = N + 4
		ae = ag
		goto M
	}
	O = af
L:
	if uint32(l2+2) < 3 {
		q = B
		goto e
	}
	u = b + 72 + O<<2
	v = O
N:
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if bk == 0 {
		A = v
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bl != 0 {
		goto O
	}
	A = v + 1
	goto d
A:
	T = l2
	goto B
i:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		s = z
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		s = z
		goto b
	}
	a3 = z
	goto l
a:
	Fn2567(m, j)
	a = m.M
	Fn2567(m, k)
	a = m.M
	Fn2567(m, n)
	a = m.M
	aS = m.G1
	Fn2591(m, aS+9930, l, aS+2886)
	a = m.M
	y = i
	z = 0
	goto i
r:
	aR = 0
	i = aO
	j = aR
	k = aP
	l = aQ
	n = aR
	goto a
f:
	bH = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[36])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aw == 0 {
		goto P
	}
	bJ = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	d = bJ
Q:
	p = 1145
	if d != 0 {
		goto R
	}
	R = 0
	i = c
	j = R
	k = R
	l = p
	n = R
	goto a
s:
	by = m.G5
	ao = 1144
	Q = 0
	if h == Q {
		aO = by
		aP = Q
		aQ = ao
		goto r
	}
	bz = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[37])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aq == 0 {
		goto S
	}
	bB = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	x = bB
T:
	bD = m.G5
	if x != 0 {
		goto U
	}
	i = bD
	j = h
	k = Q
	l = ao
	n = 0
	goto a
V:
	bx = m.Env.PyObject_GetAttr(m, w, am)
	a = m.M
	h = bx
	goto s
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 10040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107899
	bu = m.G16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+107279, b)
	a = m.M
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
X:
	bq = m.G5
	if q != bq {
		c = q
		goto f
	}
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[38])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto V
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, w, am)
	a = m.M
	h = bt
	goto s
o:
	if l2 < 1 {
		goto W
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bo = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < aj {
		goto Z
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = aj + 1
Z:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	q = ak
	goto e
H:
	Z = l2
	goto I
O:
	bm = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bm == 0 {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bn == 0 {
		goto E
	}
	ah = v + 4
	if ah != 1 {
		u = u + 16
		v = ah
		goto N
	}
	q = B
	goto e
S:
	bC = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	x = bC
	goto T
U:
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
	bE = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < at {
		c = x
		goto f
	}
	bF = m.G5
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	if au != 0 {
		c = x
		goto f
	}
	bG = m.G5
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	c = x
	goto f
P:
	bK = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	d = bK
	goto Q
R:
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r == 0 {
		aO = c
		aP = d
		aQ = p
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = w
	f = m.Env.PyNumber_Add(m, r, o)
	a = m.M
	if f == 0 {
		i = c
		j = r
		k = d
		l = p
		n = 0
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		i = c
		j = 0
		k = d
		l = p
		n = f
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if aA == 0 {
		goto ab
	}
	bM = m.G1
	bN = m.Env.Py_EnterRecursiveCall(m, bM+14230)
	a = m.M
	if bN != 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		D = aB
		goto v
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO != 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	bP = m.G1
	bQ = m.G24
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+53532)
	a = m.M
	i = c
	j = g
	k = d
	l = p
	n = f
	goto a
v:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		y = c
		z = aL
		goto i
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	y = c
	z = aN
	goto i
ab:
	aC = m.Env.PyObject_Call(m, d, f, g)
	a = m.M
	if aC == 0 {
		i = c
		j = g
		k = d
		l = p
		n = f
		goto a
	}
	D = aC
	goto v
}
func Fn4009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, a4, b, d, V, W, f, X, Y, Z, a5, K, L, aa, N, ab int32
	var ac, ad, a6, a7, ae, a8, w, af, x, ag, O, P, ah, a9, ai, aj int32
	var Q, o, p, ba, bb, bc, bd, ak, y, al, R, S, am, be, z, an int32
	var i, ao, T, bf, bg, q, ap, A, bh, bi, bj, aq, bk, bl, c, s int32
	var ar, as, g, at, au, av, e, aw, ax, h, bm, ay, bn, bo, az, bp int32
	var bq, br, bs, aA, B, aB, aC, aD, aE, r, t, u, aF, aG, C, D int32
	var aH, aI, E, aJ, U, j, aK, aL, k, F, aM, aN, G, aO, aP, aQ int32
	var aR, aS, aT, aU, v, H, bt, bu, bv, I, aV, aW, J, aX, aY, aZ int32
	var a0, a1, a2, a3, l int32
	var bw int64
	_, _ = bj, bv
	n = 0
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == n {
		l = n
		goto a
	}
	V = 2
	if V < l2 {
		goto y
	}
	W = V
z:
	f = m.Env.PyTuple_FromArray(m, l1+8, W+-2)
	a = m.M
	if f != 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		l = n
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y == 0 {
		aU = n
		goto n
	}
	l = n
a:
	m.G0 = b + 80
	return l
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aZ {
		goto o
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a3 = m.G1
	Fn3811(m, a3+46787, 1326, a3+1634)
	a = m.M
	l = n
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 46816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 107899
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, H+107279, b+32)
	a = m.M
	goto h
B:
	v = o + 2
	goto c
C:
	v = o + 3
	goto c
n:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = aU
	goto a
A:
	Z = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bw = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto h
	}
	if K == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
D:
	ac = 2
	if l2 < ac {
		goto H
	}
	ad = ac
I:
	a6 = m.G1
	a7 = Fn3972(m, l3, l1+l2<<2, b+56, d, b+72, ad, K, a6+46816, 1)
	a = m.M
	if a7 < 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae != 0 {
		x = ae
		goto J
	}
	a8 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[41])))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	x = w
J:
	if 0 < l2 {
		i = x
		goto d
	}
	ag = (1 - l2) & 3
	if ag == 0 {
		Q = l2
		goto L
	}
	O = l2
	P = b + 72 + l2<<2
	ah = ag
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a9 == 0 {
		v = O
		goto c
	}
	ai = O + 1
	aj = ah + -1
	if aj != 0 {
		O = ai
		P = P + 4
		ah = aj
		goto M
	}
	Q = ai
L:
	if uint32(l2+2) < 3 {
		i = x
		goto d
	}
	o = Q
	p = b + 72 + Q<<2
N:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if ba == 0 {
		v = o
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bb != 0 {
		goto O
	}
	v = o + 1
	goto c
y:
	W = l2
	goto z
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		l = k
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		l = k
		goto a
	}
	aU = k
	goto n
P:
	aq = 0
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[42])))
	c = Fn3790(m, q, bl)
	a = m.M
	if c != 0 {
		goto Q
	}
	r = q
	t = aq
	u = 1344
k:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if t == 0 {
		E = u
		goto l
	}
	C = t
	D = u
R:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		E = D
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		E = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	E = D
l:
	aJ = m.G1
	Fn3811(m, aJ+46787, E, aJ+1634)
	a = m.M
	U = 0
	if c == U {
		k = U
		goto e
	}
	j = U
f:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		k = j
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		k = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 46816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107899
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+107279, b)
	a = m.M
	goto b
d:
	ao = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[43])))
	q = Fn3789(m, bg, b+56, 1)
	a = m.M
	if q != 0 {
		goto P
	}
	ap = m.G1
	Fn3811(m, ap+46787, 1344, ap+1634)
	a = m.M
	k = 0
	goto e
q:
	switch l2 {
	case 0:
		goto S
	case 1:
		R = 0
		goto T
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	R = y
T:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	if R != 0 {
		i = R
		goto d
	}
	be = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[41])))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	i = z
	goto d
H:
	ad = l2
	goto I
O:
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bc == 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bd == 0 {
		goto C
	}
	ak = o + 4
	if ak != 1 {
		o = ak
		p = p + 16
		goto N
	}
	i = x
	goto d
Q:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	if s == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		at = m.G1
		Fn3811(m, at+46787, 1346, at+1634)
		a = m.M
		j = 0
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = T
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	e = m.Env.PyNumber_Add(m, g, f)
	a = m.M
	if e == 0 {
		r = g
		t = aq
		u = 1346
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	h = m.Env.PyDict_Copy(m, d)
	a = m.M
	if h == 0 {
		C = e
		D = 1346
		goto R
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+64))
	if ay == 0 {
		goto Z
	}
	bn = m.G1
	bo = m.Env.Py_EnterRecursiveCall(m, bn+14230)
	a = m.M
	if bo != 0 {
		goto v
	}
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, e, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if az != 0 {
		B = az
		goto w
	}
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp != 0 {
		goto v
	}
	bq = m.G1
	br = m.G24
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.Env.PyErr_SetString(m, bs, bq+53532)
	a = m.M
v:
	r = h
	t = e
	u = 1346
	goto k
w:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		j = B
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		j = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = B
	goto f
Z:
	aA = m.Env.PyObject_Call(m, c, e, h)
	a = m.M
	if aA != 0 {
		B = aA
		goto w
	}
	r = h
	t = e
	u = 1346
	goto k
}
func Fn4138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, a0, b, d, O, P, h, Q, R, S, a1, D, E, T, F, U int32
	var V, W, a2, a3, X, G, H, Y, a4, Z, aa, I, q, r, a5, a6 int32
	var a7, a8, ab, J, ac, K, ad, u, a9, ba, bb, j, bc, bd, be, v int32
	var ae, L, af, ag, w, N, bf, bg, bh, ah, ai, bi, bj, g, aj, ak int32
	var bk, al, bl, am, bm, bn, c, an, ao, k, ap, e, aq, ar, f, bo int32
	var as, bp, bq, at, br, bs, bt, bu, au, x, av, aw, ax, ay, az, aA int32
	var i, l, aB, aC, y, aD, aE, aF, aG, aH, bv, n, s, aI, aJ, z int32
	var aK, aL, aM, aN, aO, aP, aQ, t, A, bw, bx, by, B, aR, aS, C int32
	var aT, aU, aV, aW, aX, aY, aZ, o int32
	var bz int64
	_, _ = bb, by
	p = 0
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == p {
		o = p
		goto a
	}
	O = 2
	if O < l2 {
		goto z
	}
	P = O
A:
	h = m.Env.PyTuple_FromArray(m, l1+8, P+-2)
	a = m.M
	if h != 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		o = p
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R == 0 {
		aQ = p
		goto m
	}
	o = p
a:
	m.G0 = b + 80
	return o
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aZ = m.G1
	Fn4052(m, aZ+54912, 41, aZ+2928)
	a = m.M
	o = p
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 54947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29282
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, A+107279, b+32)
	a = m.M
	goto h
C:
	t = r + 2
	goto c
D:
	t = r + 3
	goto c
m:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = aQ
	goto a
B:
	S = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bz = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto h
	}
	if D == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
F:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
E:
	V = 2
	if l2 < V {
		goto I
	}
	W = V
J:
	a2 = m.G1
	a3 = Fn4139(m, l3, l1+l2<<2, b+64, d, b+56, W, D, a2+54947, 1)
	a = m.M
	if a3 < 0 {
		goto h
	}
	if 1 < l2 {
		goto f
	}
	X = (2 - l2) & 3
	if X == 0 {
		I = l2
		goto K
	}
	G = b + 56 + l2<<2
	H = l2
	Y = X
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a4 == 0 {
		t = H
		goto c
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		G = G + 4
		H = Z
		Y = aa
		goto L
	}
	I = Z
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = b + 56 + I<<2
	r = I
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a5 == 0 {
		t = r
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if a6 != 0 {
		goto N
	}
	t = r + 1
	goto c
z:
	P = l2
	goto A
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto O
	}
	bc = m.G1
	bd = m.G6
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+53379)
	a = m.M
d:
	aH = m.G1
	Fn4052(m, aH+54912, 62, aH+2928)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = bv
	s = 0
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		o = s
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		o = s
		goto a
	}
	aQ = s
	goto m
p:
	if l2 < 2 {
		goto P
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto f
I:
	W = l2
	goto J
N:
	a7 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if a8 == 0 {
		goto D
	}
	ab = r + 4
	if ab != 2 {
		q = q + 16
		r = ab
		goto M
	}
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 54947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29282
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+107279, b)
	a = m.M
	goto b
O:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
S:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	af = b + 68
	ag = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[46])))
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[47])))
	if N != bf {
		goto T
	}
	ah = 24
U:
	ai = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	if ai == 0 {
		goto r
	}
	bi = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, af, -2147483646, 0)
	a = m.M
	g = bi
V:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if g == 0 {
		goto d
	}
	bk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[48])))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if am == 0 {
		goto W
	}
	bm = m.T0[am].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	c = bm
X:
	if c != 0 {
		goto Y
	}
	i = g
	l = 0
e:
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
	if l == 0 {
		goto l
	}
	y = l
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if c == 0 {
		goto d
	}
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
r:
	bj = m.Env.PyObject_VectorcallDict(m, w, af, int32(-2147483646), int32(0))
	a = m.M
	g = bj
	goto V
T:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if bg&8 == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)+28))
	ah = bh
	goto U
W:
	bn = m.Env.PyObject_GetAttr(m, g, al)
	a = m.M
	c = bn
	goto X
Y:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto aa
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	e = m.Env.PyNumber_Add(m, k, h)
	a = m.M
	if e == 0 {
		i = k
		l = 0
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		y = e
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+64))
	if as == 0 {
		goto ac
	}
	bp = m.G1
	bq = m.Env.Py_EnterRecursiveCall(m, bp+14230)
	a = m.M
	if bq != 0 {
		i = f
		l = e
		goto e
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, e, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		x = at
		goto w
	}
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br != 0 {
		i = f
		l = e
		goto e
	}
	bs = m.G1
	bt = m.G24
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.Env.PyErr_SetString(m, bu, bs+53532)
	a = m.M
	i = f
	l = e
	goto e
w:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		n = v
		s = x
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		n = v
		s = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = v
	s = x
	goto i
ac:
	au = m.Env.PyObject_Call(m, c, e, f)
	a = m.M
	if au == 0 {
		i = f
		l = e
		goto e
	}
	x = au
	goto w
}
func Fn5128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aF, c, aG, D, E, R, aH, aI, i, v, aJ, aK, aL, w, S int32
	var b, T, U, aM, aN, f, V, W, X, x, aO, aP, aQ, Y, Z, aR int32
	var aa, aS, ab, aT, aU, d, y, ac, F, aV, aW, g, aX, aY, G, aZ int32
	var ad, h, a0, a1, a2, a3, a4, z, ae, af, a5, o, H, ag, I, ah int32
	var ai, aj, ak, p, al, J, K, L, a6, a7, N, am, a8, a9, q, an int32
	var ao, ap, ba, bb, r, aq, A, ar, bc, bd, as, at, s, be, au, bf int32
	var av, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, t, bt int32
	var bu, bv, u, aw, ax, ay, O, az, e, aA, aB, j, k, aC, aD, aE int32
	var B, C int32
	var bw int64
	var l, bx, by, bz, bA, bB, n, P float64
	_, _ = aL, aQ
	Q = 0
	aF = m.G0
	c = aF - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	aG = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bw
	if l3 == Q {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 43839
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 107899
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, x+107279, c)
	a = m.M
c:
	aE = m.G1
	Fn5071(m, aE+43822, 59, aE+1482)
	a = m.M
	B = 0
	C = c
j:
	m.G0 = C + 80
	return B
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		B = j
		C = k
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		B = j
		C = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	B = j
	C = k
	goto j
A:
	aR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[50])))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ab == 0 {
		goto B
	}
	aT = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, aa)
	a = m.M
	d = aT
C:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto D
	}
	if 1073741823 < y {
		goto q
	}
	ac = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if aV&1 == 0 {
		goto e
	}
	aW = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[51])))
	aX = m.G5
	if g == aX {
		goto r
	}
	if d == g {
		goto a
	}
	aY = m.G25
	if F != aY {
		goto E
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(G) {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_ge(l, base.F64_convert_i32_s(aZ*(1-G&3))) != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G25
	if s != be {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
	e = b
b:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		j = e
		k = c
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		j = e
		k = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = e
	k = c
	goto d
H:
	if i == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 1
I:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	f = m.Env.PyObject_VectorcallMethod(m, aN, c+64, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto s
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if f != 0 {
		goto A
	}
	X = m.G1
	Fn5071(m, X+43822, 77, X+1482)
	a = m.M
	j = 0
	k = c
	goto d
o:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		b = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
	b = w
	goto g
p:
	aH = m.G1
	aI = Fn5123(m, l3, l1+l2<<2, c+64, c+60, l2, D, aH+43839)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aI < 0 {
		goto H
	}
	if l2 != 0 {
		b = i
		goto g
	}
	if i != 0 {
		b = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v + 43839
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v + 107899
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, v+107279, c+32)
	a = m.M
	goto c
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	goto p
B:
	aU = m.Env.PyObject_GetAttr(m, f, aa)
	a = m.M
	d = aU
	goto C
k:
	e = 0
	goto b
l:
	az = m.G1
	Fn5071(m, az+43822, O, az+1482)
	a = m.M
	goto k
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = m.G27
	if bc != bd {
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
	e = b
	goto b
t:
	if ar == 0 {
		goto e
	}
	goto a
h:
	ar = int32(uint32(A^-1) >> 31)
	goto t
m:
	if r == 0 {
		goto a
	}
	if o&2 != 0 {
		goto L
	}
	aq = r
M:
	A = aq
	goto h
N:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = ba - bb
	goto m
u:
	ap = m.G1
	Fn5071(m, ap+43822, 78, ap+1482)
	a = m.M
	goto k
D:
	if 1073741823 < y {
		goto v
	}
	an = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	ao = m.G1
	Fn5071(m, ao+43822, 77, ao+1482)
	a = m.M
	j = 0
	k = c
	goto d
i:
	if q < 0 {
		goto u
	}
	ar = q
	goto t
r:
	a8 = m.Env.PyObject_RichCompare(m, d, g, int32(5))
	a = m.M
	a9 = Fn5129(m, a8)
	a = m.M
	q = a9
	goto i
E:
	a5 = m.G27
	if F != a5 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o != H {
		goto O
	}
	p = int32(uint32(o) >> 3)
P:
	if p == 0 {
		goto a
	}
	if p == 1 {
		goto N
	}
	al = p<<2 + 8
	J = p
	K = d + al
	L = g + al
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	N = a6 - a7
	if uint32(J) < 2 {
		r = N
		goto m
	}
	am = -4
	if N == 0 {
		J = J + -1
		K = K + am
		L = L + am
		goto Q
	}
	r = N
	goto m
F:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto R
	}
	if base.F64_ge(l, float64(0)) == 0 {
		goto e
	}
	goto a
R:
	ad = G & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto S
	}
	if 1 < uint32(ad) {
		goto a
	}
	if base.F64_lt(l, float64(1.073741824e+09)) != 0 {
		goto e
	}
T:
	h = m.Env.PyObject_RichCompare(m, d, g, int32(5))
	a = m.M
	if h == 0 {
		goto u
	}
	a0 = m.G26
	if h == a0 {
		goto w
	}
	a1 = m.G14
	if h == a1 {
		goto w
	}
	a2 = m.G5
	if h != a2 {
		goto U
	}
w:
	a3 = m.G26
	z = base.B2i32(h == a3)
V:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		q = z
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		q = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = z
	goto i
S:
	if ad == 0 {
		goto e
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto T
U:
	a4 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	z = a4
	goto V
O:
	ag = 3
	I = o & ag
	ah = H & ag
	if !(uint32(I) <= uint32(ah)) {
		A = -1
		goto h
	}
	if !(uint32(ah) <= uint32(I)) {
		A = 1
		goto h
	}
	ai = 3
	aj = int32(uint32(o) >> (uint(ai) % 32))
	ak = (aj - int32(uint32(H)>>(uint(ai)%32))) * (1 - I)
	if ak != 0 {
		A = ak
		goto h
	}
	p = aj
	goto P
L:
	aq = 0 - r
	goto M
K:
	at = m.Env.PyNumber_Long(m, b)
	a = m.M
	if at != 0 {
		e = at
		goto b
	}
	O = 79
	goto l
G:
	bf = m.G27
	if s != bf {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(av) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = base.F64_convert_i32_s(bg * (1 - av&3))
x:
	bs = m.Env.PyFloat_FromDouble(m, P)
	a = m.M
	t = bs
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = t
	if t != 0 {
		goto Z
	}
	O = 81
	goto l
f:
	if base.F64_ne(n, float64(-1)) != 0 {
		P = n
		goto x
	}
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		P = float64(-1)
		goto x
	}
	O = 81
	goto l
X:
	bB = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	n = bB
	goto f
W:
	bh = m.G33
	if s != bh {
		goto aa
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bi&64 == 0 {
		goto ab
	}
	bj = m.Env.PyUnicode_AsUTF8AndSize(m, b, c+64)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bx = Fn5130(m, b, bj, bk)
	a = m.M
	n = bx
	goto f
aa:
	bl = m.G42
	if s != bl {
		goto ac
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = Fn5130(m, b, b+16, bm)
	a = m.M
	n = bz
	goto f
ab:
	by = Fn5131(m, b)
	a = m.M
	n = by
	goto f
ac:
	bn = m.G38
	if s == bn {
		bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bA = Fn5130(m, b, bo, bp)
		a = m.M
		n = bA
		goto f
	}
	bq = m.Env.PyNumber_Float(m, b)
	a = m.M
	t = bq
	goto Y
Z:
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bu = m.G25
	if bt == bu {
		e = t
		goto b
	}
	bv = Fn5132(m, c+76)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 <= bv {
		e = u
		goto b
	}
	if u == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	ay = m.G1
	Fn5071(m, ay+43822, 81, ay+1482)
	a = m.M
	goto k
}
func Fn5346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, z, a4, A, B, R, C, S, D, T, E, U, a5, a6, V int32
	var a7, W, a8, X, n, Y, a9, Z, ba, aa, o, bb, F, bc, G, p int32
	var ab, ac, q, ad, H, I, J, ae, K, af, bd, ag, be, ah, L, bf int32
	var ai, bg, aj, h, bh, ak, al, bi, bj, bk, d, i, j, k, e, bl int32
	var bm, bn, am, an, ao, r, N, bo, bp, bq, ap, aq, br, bs, c, ar int32
	var as, O, at, P, bt, f, au, bu, bv, s, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, Q, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO int32
	var aP, t, aQ, aR, aS, u, bw, bx, by, v, aT, aU, w, aV, aW, x int32
	var aX, aY, y, aZ, a0, a1, l int32
	var a2, bz, bA int64
	_, _, _ = bh, bk, by
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	z = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bz = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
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
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	bh = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ak = h + 7868
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 2 {
		goto E
	}
	al = 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+107279, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	a1 = m.G1
	Fn5307(m, a1+85941, 45, a1+1509)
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
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 29282
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, u+107279, b+32)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto G
	}
	bl = m.G1
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+53379)
	a = m.M
a:
	aJ = m.G1
	Fn5307(m, aJ+85941, 83, aJ+1509)
	a = m.M
	g = 0
q:
	if k == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		l = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = g
	goto d
k:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto s
	case 1:
		ac = G
		goto t
	case 2:
		goto H
	default:
		goto B
	}
l:
	a5 = m.G1
	a6 = Fn5347(m, l3, l1+l2<<2, b+64, b+96, l2, A, a5+87756)
	a = m.M
	if a6 < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V != 0 {
		n = V
		goto I
	}
	a7 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < W {
		goto J
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = W + 1
J:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	n = X
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y != 0 {
		o = Y
		goto K
	}
	a9 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Z {
		goto L
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z + 1
L:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	o = aa
K:
	if 1 < uint32(l2) {
		d = n
		i = o
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bb == 0 {
		aS = l2
		goto p
	}
	F = l2 + 1
	if F == 2 {
		d = n
		i = o
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if bc == 0 {
		aS = F
		goto p
	}
	d = n
	i = o
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto m
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto n
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto o
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto S
	}
	bd = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ag {
		goto T
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ag + 1
T:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	L = ah
S:
	if I != 0 {
		d = L
		i = I
		goto b
	}
	bf = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ai {
		goto U
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ai + 1
U:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	d = L
	i = aj
	goto b
t:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = ac
	goto s
H:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ac = p
	goto t
C:
	ak = h + 8549
	goto D
E:
	al = 2
	goto F
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	an = b + 68
	ao = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[56])))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[57])))
	if N != bo {
		goto Y
	}
	ap = 24
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(r+ap)))
	if aq == 0 {
		goto u
	}
	br = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, an, -2147483646, 0)
	a = m.M
	c = br
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if c == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto ab
	}
	at = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	P = at
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bt = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[58])))
	if f == 0 {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[59])))
	s = m.Env.PyObject_VectorcallMethod(m, bv, b+64, int32(-2147483647), f)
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
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if s == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		g = aD
		goto q
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	g = aF
	goto q
u:
	bs = m.Env.PyObject_VectorcallDict(m, r, an, int32(-2147483646), int32(0))
	a = m.M
	c = bs
	goto aa
Y:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if bp&8 == 0 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)+28))
	ap = bq
	goto Z
ac:
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aH = Q
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG
ae:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn5484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, F, a5, o, W, G, X, H, Y, I, Z, J, aa, a6, a7 int32
	var K, ab, L, ac, N, ad, O, ae, p, a8, a9, ba, bb, bc, af, ag int32
	var P, ah, Q, bd, ai, aj, R, h, i, be, bf, bg, bh, ak, al, am int32
	var q, S, T, U, V, an, bi, ao, ap, e, bj, bk, aq, ar, as, at int32
	var d, au, av, aw, ax, j, r, s, t, u, bl, c, bm, ay, v, az int32
	var aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, f, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, l, A, bn, bo, bp, B, aT int32
	var aU, C, aV, aW, D, aX, aY, E, aZ, a0, a1, n int32
	var a2, bq, br, g, a3 int64
	_, _, _ = ba, bj, bp
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	F = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	bq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29282
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, p+107279, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a1 = m.G1
	Fn5391(m, a1+95162, 15, a1+2585)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29282
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, A+107279, b+32)
	a = m.M
	goto b
B:
	l = i + 2
	goto a
C:
	l = i + 3
	goto a
e:
	am = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64])))
	if an < 1 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bi != 60 {
		goto r
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[64]))) = ap
	e = *(*int32)(unsafe.Add(a, uint32(ao+958020+ap<<2)+352))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	bj = m.Env.PyObject_Init(m, e, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	d = e
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
H:
	j = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	c = m.Env.X_PyObject_GC_New(m, bl)
	a = m.M
	if c == 0 {
		k = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bm = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm + 2959
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
I:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if s == v {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if t == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if r == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if u == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aC + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		f = c
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		aJ = d
		aK = c
		goto w
	}
	f = c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		n = f
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = f
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = f
	goto d
x:
	af = 0
	ag = (af - l2) & 3
	if ag == af {
		R = l2
		goto J
	}
	P = b + 96 + l2<<2
	ah = ag
	Q = l2
K:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		l = Q
		goto a
	}
	ai = Q + 1
	aj = ah + -1
	if aj != 0 {
		P = P + 4
		ah = aj
		Q = ai
		goto K
	}
	R = ai
J:
	if uint32(l2+-1) < 3 {
		goto e
	}
	h = b + 96 + R<<2
	i = R
L:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be == 0 {
		l = i
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bf != 0 {
		goto M
	}
	l = i + 1
	goto a
y:
	bb = m.G1
	bc = Fn5479(m, l3, W, b+64, b+96, l2, o, bb+95387)
	a = m.M
	if bc < 0 {
		goto b
	}
	goto x
n:
	if l2 != 4 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	a6 = m.G1
	a7 = Fn5479(m, l3, W, b+64, b+96, l2, o, a6+95387)
	a = m.M
	if a7 < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto x
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto p
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto q
M:
	bg = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bh == 0 {
		goto C
	}
	ak = 4
	al = i + ak
	if al != ak {
		h = h + 16
		i = al
		goto L
	}
	goto e
w:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	f = aK
	goto f
j:
	aF = m.G1
	Fn5391(m, aF+95162, 15, aF+2585)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		f = 0
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	aI = 0
	if aH != 0 {
		f = aI
		goto f
	}
	aJ = k
	aK = aI
	goto w
r:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+152))
	aq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto D
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		k = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	k = at
	goto j
}
func Fn5563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a0, b, a1, C, D, O, a2, a3, o, w, a4, a5, a6, x, P int32
	var E, Q, a7, F, a8, r, R, y, a9, ba, bb, S, T, U, bc, bd int32
	var be, V, W, h, bf, X, bg, Y, bh, bi, j, z, Z, bj, bk, G int32
	var H, aa, ab, ac, ad, s, q, ae, af, k, ag, ah, ai, aj, bl, ak int32
	var bm, al, bn, bo, c, am, an, bp, ao, bq, ap, br, bs, aq, ar, bt int32
	var as, l, at, au, bu, av, bv, aw, bw, bx, d, ax, ay, by, az, bz int32
	var aA, bA, bB, aB, aC, bC, aD, n, aE, aF, bD, aG, bE, aH, bF, bG int32
	var e, aI, aJ, bH, aK, bI, aL, bJ, bK, aM, aN, bL, aO, A, aP, aQ int32
	var aR, aS, I, J, bM, bN, bO, f, g, aT, aU, t, u, aV, aW, K int32
	var L, i, aX, p, B, aY, aZ, v int32
	var bP int64
	_, _ = a6, bb
	N = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	a1 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == N {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 47958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107899
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+107279, b)
	a = m.M
c:
	W = m.G1
	Fn5524(m, W+47937, 9, W+2186)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = p
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		v = p
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		v = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = p
	goto d
a:
	aX = m.G1
	Fn5524(m, aX+47937, i, aX+2186)
	a = m.M
	p = 0
	goto e
f:
	bf = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[73])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if Y == 0 {
		goto B
	}
	bh = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, h, X)
	a = m.M
	j = bh
C:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto D
	}
	if 1073741823 < z {
		goto n
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = m.G32
	if bj == bk {
		goto E
	}
	s = j
	q = 0
	ae = b + 60
	af = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	k = Fn5544(m, s, ae, af)
	a = m.M
	if q == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if k != 0 {
		goto G
	}
	i = 15
	goto a
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto p
	}
	bc = m.G20
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, U, bd)
	a = m.M
	if be != 0 {
		goto I
	}
	i = 15
	goto a
J:
	if o == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
h:
	Q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[71])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[72])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if r == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		h = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	h = r
	goto f
l:
	if l2 != 1 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	E = x
	goto h
m:
	a2 = m.G1
	a3 = Fn5564(m, l3, l1+l2<<2, b+56, b+52, l2, C, a2+47958)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < 0 {
		goto J
	}
	if l2 != 0 {
		E = o
		goto h
	}
	if o != 0 {
		E = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 47958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107899
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+107279, b+32)
	a = m.M
	goto c
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
p:
	V = Fn5565(m, F)
	a = m.M
	if V != 0 {
		h = V
		goto f
	}
	i = 15
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
B:
	bi = m.Env.PyObject_GetAttr(m, h, X)
	a = m.M
	j = bi
	goto C
i:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	i = L
	goto a
j:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		i = u
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		i = u
		goto a
	}
	K = t
	L = u
	goto i
b:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		i = g
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU == 0 {
		K = f
		L = g
		goto i
	}
	i = g
	goto a
k:
	bM = m.G1
	bN = m.G24
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetString(m, bO, bM+53532)
	a = m.M
	f = I
	g = J
	goto b
D:
	if z <= 1073741823 {
		goto M
	}
	i = 15
	goto a
E:
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	s = G
	q = H
	ae = b + 56
	af = 2
	goto F
G:
	bl = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[74])))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if al == 0 {
		goto P
	}
	bn = m.T0[al].(func(*base.Module, int32, int32) int32)(m, k, ak)
	a = m.M
	c = bn
Q:
	if c != 0 {
		goto R
	}
	t = k
	u = 16
	goto j
P:
	bo = m.Env.PyObject_GetAttr(m, k, ak)
	a = m.M
	c = bo
	goto Q
R:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[75])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+64))
	if ap == 0 {
		goto S
	}
	br = m.G1
	bs = m.Env.Py_EnterRecursiveCall(m, br+14230)
	a = m.M
	if bs == 0 {
		goto T
	}
	f = c
	g = 16
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bu = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[74])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aw == 0 {
		goto U
	}
	bw = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l, av)
	a = m.M
	d = bw
V:
	if d != 0 {
		goto W
	}
	t = l
	u = 17
	goto j
S:
	as = m.Env.PyObject_Call(m, c, ao, int32(0))
	a = m.M
	if as != 0 {
		l = as
		goto s
	}
	f = c
	g = 16
	goto b
T:
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		l = aq
		goto s
	}
	ar = 16
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		f = c
		g = ar
		goto b
	}
	I = c
	J = ar
	goto k
U:
	bx = m.Env.PyObject_GetAttr(m, l, av)
	a = m.M
	d = bx
	goto V
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	by = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[76])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bz)+64))
	if aA == 0 {
		goto X
	}
	bA = m.G1
	bB = m.Env.Py_EnterRecursiveCall(m, bA+14230)
	a = m.M
	if bB == 0 {
		goto Y
	}
	f = d
	g = 17
	goto b
v:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bD = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[74])))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aH == 0 {
		goto Z
	}
	bF = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, n, aG)
	a = m.M
	e = bF
aa:
	if e != 0 {
		goto ab
	}
	t = n
	u = 18
	goto j
X:
	aD = m.Env.PyObject_Call(m, d, az, int32(0))
	a = m.M
	if aD != 0 {
		n = aD
		goto v
	}
	f = d
	g = 17
	goto b
Y:
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d, az, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aB != 0 {
		n = aB
		goto v
	}
	aC = 17
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		I = d
		J = aC
		goto k
	}
	f = d
	g = aC
	goto b
Z:
	bG = m.Env.PyObject_GetAttr(m, n, aG)
	a = m.M
	e = bG
	goto aa
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	bH = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[77])))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bI)+64))
	if aL == 0 {
		goto ac
	}
	bJ = m.G1
	bK = m.Env.Py_EnterRecursiveCall(m, bJ+14230)
	a = m.M
	if bK == 0 {
		goto ad
	}
	f = e
	g = 18
	goto b
y:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		p = A
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		p = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto e
ac:
	aO = m.Env.PyObject_Call(m, e, aK, int32(0))
	a = m.M
	if aO != 0 {
		A = aO
		goto y
	}
	f = e
	g = 18
	goto b
ad:
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, e, aK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		A = aM
		goto y
	}
	aN = 18
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		I = e
		J = aN
		goto k
	}
	f = e
	g = aN
	goto b
M:
	aR = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	aS = 15
	if aR != 0 {
		i = aS
		goto a
	}
	K = h
	L = aS
	goto i
}
func Fn6155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, P, aY, s, Q, C, R, D, S, aZ, a0, E, T, F, U int32
	var t, a1, a2, a3, a4, a5, V, G, H, W, a6, X, Y, I, i, j int32
	var a7, a8, a9, ba, Z, bb, aa, bc, ab, bd, be, k, ac, ad, bf, bg int32
	var bh, bi, bj, ae, bk, J, bl, l, af, ag, bm, bn, bo, ah, d, bp int32
	var ai, bq, aj, br, bs, e, u, ak, bt, bu, v, g, al, am, an, ao int32
	var bv, bw, ap, bx, K, by, aq, h, n, ar, o, as, at, f, au, av int32
	var aw, ax, ay, az, aA, aB, aC, bz, bA, aD, aE, L, aF, aG, aH, aI int32
	var aJ, w, N, aK, aL, O, aM, c, aN, p, x, aO, aP, y, aQ, aR int32
	var q, z, bB, bC, bD, A, aS, aT, B, aU, aV, aW, r int32
	var bE int64
	_, _ = a3, bD
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bE = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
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
	Q = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43979
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+107279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aW = m.G1
	Fn6104(m, aW+43907, 64, aW+2023)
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
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 43979
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29282
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+107279, b+32)
	a = m.M
	goto c
A:
	q = i + 2
	goto b
B:
	q = i + 3
	goto b
f:
	bb = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[80])))
	if bc == 0 {
		goto m
	}
	ab = 65
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[81])))
	k = Fn6095(m, be)
	a = m.M
	if k == 0 {
		c = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bf = m.G5
	if k != bf {
		goto m
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	bi = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	Fn6156(m, bj, bh)
	a = m.M
	c = ab
a:
	aN = m.G1
	Fn6104(m, aN+43907, c, aN+2023)
	a = m.M
	p = 0
C:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		r = p
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
o:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto D
	}
	G = l2
	H = b + 56 + l2<<2
	W = V
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a6 == 0 {
		q = G
		goto b
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto E
	}
	I = X
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 56 + I<<2
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 == 0 {
		q = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a8 != 0 {
		goto G
	}
	q = i + 1
	goto b
x:
	a4 = m.G1
	a5 = Fn6148(m, l3, Q, b+64, b+56, l2, s, a4+43979)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aZ = m.G1
	a0 = Fn6148(m, l3, Q, b+64, b+56, l2, s, aZ+43979)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a9 == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ba == 0 {
		goto B
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto F
	}
	goto f
m:
	ae = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[83])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[81])))
	bl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bk, J, bl)
	a = m.M
	if l == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		d = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	d = l
p:
	bp = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[84])))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if aj == 0 {
		goto M
	}
	br = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	e = br
N:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto O
	}
	if 1073741823 < u {
		goto q
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G32
	if bt != bu {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
Q:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am + 1
R:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[85])))
	if ap == 0 {
		goto S
	}
	h = ap
	n = v
	ar = b + 64
	o = g
	as = 2
T:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = at + 1
U:
	f = m.Env.PyObject_Vectorcall(m, n, ar, as, h)
	a = m.M
	if o == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	aA = 66
	if f == 0 {
		c = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
V:
	aC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aD = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto j
	}
	L = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		aG = L
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if aD == 0 {
		c = aA
		goto a
	}
	p = aD
	goto C
L:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto u
	}
	bm = m.G20
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, ag, bn)
	a = m.M
	if bo != 0 {
		goto X
	}
	c = 66
	goto a
u:
	ah = Fn6108(m, J)
	a = m.M
	if ah != 0 {
		d = ah
		goto p
	}
	c = 66
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
M:
	bs = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	e = bs
	goto N
O:
	O = 66
	if 1073741823 < u {
		c = O
		goto a
	}
	aM = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = O
	goto a
v:
	N = 66
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		c = N
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = N
	goto a
S:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	w = v
	goto v
P:
	bx = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	by = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
	if aq == K {
		w = e
		goto v
	}
	h = aq
	n = e
	ar = b + 68
	o = K
	as = -2147483647
	goto T
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, V, a2, x, W, G, X, H, Y, I, a3, a4, J, Z, K int32
	var aa, y, a5, a6, a7, L, a8, a9, ab, N, O, ac, ba, ad, ae, P int32
	var k, l, bb, bc, bd, be, af, ag, z, Q, R, ah, bf, ai, aj, p int32
	var bg, bh, ak, al, am, an, ao, c, ap, aq, ar, bi, S, bj, q, as int32
	var at, bk, bl, bm, au, d, e, av, bn, bo, bp, aw, bq, br, bs, r int32
	var bt, bu, bv, bw, n, s, bx, by, T, U, ax, ay, az, aA, aB, t int32
	var o, aC, aD, f, aE, aF, aG, aH, aI, aJ, u, aK, aL, A, aM, aN int32
	var g, h, aO, i, j, aP, aQ, B, aR, aS, C, aT, aU, v, D, bz int32
	var bA, bB, E, aV, aW, F, aX, aY, aZ, w int32
	var bC, a0 int64
	_, _, _ = a7, bg, bB
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bC = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	if l3 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto m
	}
	W = l1 + l2<<2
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 6267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 29282
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, y+107279, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aZ = m.G1
	Fn6255(m, aZ+6251, 276, aZ+2714)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 6267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29282
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+107279, b+32)
	a = m.M
	goto c
A:
	v = k + 2
	goto b
B:
	v = k + 3
	goto b
f:
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[90])))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[91])))
	if ah < 1 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bf != 16 {
		goto o
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[91]))) = aj
	p = *(*int32)(unsafe.Add(a, uint32(ai+965924+aj<<2)+uint32(_consts[92])))
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(p))) = a0
	bg = m.Env.PyObject_Init(m, p, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
E:
	ar = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[93])))
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[94])))
	bj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bi, S, bj)
	a = m.M
	if q == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		d = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
	d = q
p:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto g
	}
	av = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[95])))
	bo = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[96])))
	bp = m.Env.PyDict_SetItem(m, e, bn, bo)
	a = m.M
	if bp < 0 {
		goto g
	}
	aw = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[97])))
	br = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[98])))
	bs = m.Env.PyDict_SetItem(m, e, bq, br)
	a = m.M
	if bs < 0 {
		goto g
	}
	r = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	bw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	n = Fn6233(m, r+820508, 8, bt, c, bu, bv, bw)
	a = m.M
	if n == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = e
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	if s == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = m.G32
	if bx == by {
		goto G
	}
	aB = b + 60
	t = d
	o = 0
	aC = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	aD = 0
	f = Fn6235(m, t, aB, aC, aD)
	a = m.M
	if o == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if f != 0 {
		goto I
	}
	g = c
	h = 282
a:
	aO = m.G1
	Fn6255(m, aO+6251, h, aO+2714)
	a = m.M
	i = 0
	j = g
h:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		w = i
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		w = i
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		w = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = i
	goto e
t:
	ab = (2 - l2) & 3
	if ab == 0 {
		P = l2
		goto J
	}
	N = l2
	O = b + 72 + l2<<2
	ac = ab
K:
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if ba == 0 {
		v = N
		goto b
	}
	ad = N + 1
	ae = ac + -1
	if ae != 0 {
		N = ad
		O = O + 4
		ac = ae
		goto K
	}
	P = ad
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = P
	l = b + 72 + P<<2
L:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if bb == 0 {
		v = k
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bc != 0 {
		goto M
	}
	v = k + 1
	goto b
x:
	L = 0
	a8 = m.G1
	a9 = Fn6687(m, l3, W, b+56, L, b+72, l2, x, a8+6267, L)
	a = m.M
	if a9 < L {
		goto c
	}
	goto t
m:
	if l2 != 2 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	a3 = m.G1
	a4 = Fn6687(m, l3, W, b+56, I, b+72, l2, x, a3+6267, I)
	a = m.M
	if a4 < I {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto n
M:
	bd = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bd == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if be == 0 {
		goto B
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto L
	}
	goto f
o:
	bh = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ak = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto C
	}
	al = 276
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		g = am
		h = al
		goto a
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	g = ao
	h = al
	goto a
F:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto u
	}
	bk = m.G20
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, at, bl)
	a = m.M
	if bm != 0 {
		goto R
	}
	g = c
	h = 282
	goto a
u:
	au = Fn6258(m, S)
	a = m.M
	if au != 0 {
		d = au
		goto p
	}
	g = c
	h = 282
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
g:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	A = 282
	if e == 0 {
		g = c
		h = A
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		g = c
		h = A
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		g = c
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	h = A
	goto a
G:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
S:
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
T:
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
	aB = b + 56
	t = T
	o = U
	aC = 2
	goto H
I:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= u {
		i = f
		j = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	if u == 1073741823 {
		i = f
		j = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		i = f
		j = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = f
	j = c
	goto h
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
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bR = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[103])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 69232
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29282
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+107279, b)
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
	Fn7625(m, a3+69220, 36, a3+2777)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 69232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 29282
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, D+107279, b+32)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[104])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[105])))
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
	bc = Fn7665(m, l3, ab, b+56, b+72, l2, t, bb+69232)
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
	a7 = Fn7665(m, l3, ab, b+56, b+72, l2, t, a6+69232)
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
	Fn7625(m, aV+69220, f, aV+2777)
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
	l = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	n = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[107])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = bz + 28
	au = as<<25>>31 + int32(uint32(as)>>2)&7
	av = 4
	if au < av {
		goto O
	}
	Q = av
P:
	bA = *(*int32)(unsafe.Add(a, uint32(P+437424+Q<<2)))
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
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[108])))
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
	m.Env.PyErr_SetString(m, bK, bI+59415)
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
func Fn7961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aO, b, S, s, T, B, U, C, V, D, W, aP, aQ, E, X int32
	var F, Y, G, Z, t, aR, aS, aT, aU, aV, aa, ab, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ac, e, f, ad, a1, a2, c, ae, af int32
	var a3, a4, a5, a6, ag, ah, ai, aj, ak, al, am, an, a7, a8, d, ao int32
	var ap, a9, l, ba, bb, L, bc, bd, be, aq, g, bf, bg, bh, bi, bj int32
	var N, ar, as, bk, n, at, au, bl, bm, O, P, o, p, av, aw, k int32
	var ax, ay, az, bn, u, bo, v, Q, aA, h, w, aB, aC, aD, aE, aF int32
	var aG, q, x, bp, bq, br, y, aH, aI, z, aJ, aK, A, aL, aM, aN int32
	var r int32
	var bs, bt int64
	_, _ = aT, br
	R = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == R {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto o
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+107279, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	aN = m.G1
	Fn7830(m, aN+13440, 69, aN+2662)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29282
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+107279, b+32)
	a = m.M
	goto c
C:
	q = j + 2
	goto b
D:
	q = j + 3
	goto b
E:
	q = l2 + I
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if c == 0 {
		goto G
	}
	a3 = m.G26
	if c == a3 {
		goto s
	}
	a4 = m.G14
	if c == a4 {
		goto s
	}
	a5 = m.G5
	if c != a5 {
		goto H
	}
s:
	a6 = m.G26
	ai = base.B2i32(c == a6)
I:
	if ai != 0 {
		goto J
	}
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		u = aj
		goto l
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	u = al
l:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u
	Q = bo
K:
	if 1073741823 < Q {
		h = v
		goto g
	}
	aA = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = v
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if e == 0 {
		r = h
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		r = h
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = h
	goto e
u:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		K = l2
		goto L
	}
	H = b + 80 + l2<<2
	I = 0
M:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto E
	}
	J = I + 1
	if ab^J != 3 {
		H = H + 4
		I = J
		goto M
	}
	K = l2 + J
L:
	if uint32(l2) < 3 {
		goto f
	}
	i = b + 80 + K<<2
	j = K
N:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		q = j
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto O
	}
	q = j + 1
	goto b
z:
	aU = m.G1
	aV = Fn7962(m, l3, T, b+64, b+80, l2, s, aU+13583)
	a = m.M
	if aV < 0 {
		goto c
	}
	goto u
o:
	if l2 != 3 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto f
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn7962(m, l3, T, b+64, b+80, l2, s, aP+13583)
	a = m.M
	if aQ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto q
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto D
	}
	ac = j + 4
	if ac != 3 {
		i = i + 16
		j = ac
		goto N
	}
	goto f
V:
	bn = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(bn))) = O
	u = P
	goto l
W:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto X
	}
	h = c
	goto g
a:
	ax = m.G1
	Fn7830(m, ax+13440, k, ax+2662)
	a = m.M
	u = 0
	goto l
G:
	ah = m.G1
	Fn7830(m, ah+13440, 70, ah+2662)
	a = m.M
	h = 0
	goto g
H:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ag {
		ai = ag
		goto I
	}
	k = 71
	goto a
J:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if d == 0 {
		k = 73
		goto a
	}
	a9 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[113])))
	ba = m.G5
	if l != ba {
		goto Z
	}
	bb = m.G5
	if d != bb {
		goto h
	}
	n = 1
i:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if n == 0 {
		goto W
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[114])))
	O = m.Env.PyUnicode_Join(m, bm, c)
	a = m.M
	if O != 0 {
		goto aa
	}
	k = 75
	goto a
n:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		k = p
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		k = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = p
	goto a
ab:
	bk = m.Env.PyUnicode_Equal(m, d, l)
	a = m.M
	n = base.B2i32(bk != 0)
	goto i
h:
	aq = 73
	g = m.Env.PyObject_RichCompare(m, d, l, int32(2))
	a = m.M
	if g == 0 {
		o = d
		p = aq
		goto n
	}
	bf = m.G26
	if g == bf {
		goto x
	}
	bg = m.G14
	if g == bg {
		goto x
	}
	bh = m.G5
	if g != bh {
		goto ac
	}
x:
	bi = m.G26
	N = base.B2i32(g == bi)
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if 0 <= N {
		n = N
		goto i
	}
	o = d
	p = aq
	goto n
Z:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G25
	if L == bc {
		goto h
	}
	bd = m.G27
	if L != bd {
		goto ae
	}
	if d != l {
		goto h
	}
	n = 1
	goto i
ae:
	be = m.G33
	if L != be {
		goto h
	}
	if d != l {
		goto ab
	}
	n = 1
	goto i
ac:
	bj = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	N = bj
	goto ad
aa:
	P = m.Env.PyList_New(m, int32(1))
	a = m.M
	if P != 0 {
		goto V
	}
	o = O
	p = 75
	goto n
X:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	v = c
	Q = az
	goto K
}
func Fn7970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aS, b, aT, E, F, S, aU, aV, j, y, aW, aX, aY, z, T int32
	var k, U, V, h, A, aZ, a0, a1, W, X, Y, Z, c, a2, a3, l int32
	var aa, ab, ac, ad, ae, a4, a5, q, a6, af, ag, a7, ah, G, a8, ai int32
	var a9, ba, d, bb, t, bc, bd, H, be, bf, bg, aj, f, bh, bi, bj int32
	var bk, bl, I, ak, al, bm, u, am, an, bn, ao, J, bo, ap, bp, bq int32
	var e, br, v, bs, bt, K, bu, bv, bw, aq, g, bx, by, bz, bA, bB int32
	var L, ar, as, bC, w, at, au, av, aw, ax, ay, bD, bE, bF, bG, az int32
	var bH, bI, aA, N, aB, aC, aD, O, aE, aF, aG, aH, i, r, aI, aJ int32
	var aK, n, o, aL, P, Q, B, C, aM, aN, s, p, aO, aP, D, aQ int32
	var aR, x int32
	var bJ int64
	_, _ = aY, a1
	R = 0
	aS = m.G0
	b = aS - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aT = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == R {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 53652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 107899
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, A+107279, b)
	a = m.M
b:
	aK = m.G1
	Fn7830(m, aK+53628, 85, aK+2662)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
e:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		x = p
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		x = p
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		x = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = p
	goto d
o:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		s = B
		p = C
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		s = B
		p = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = B
	p = C
	goto e
p:
	if h == 0 {
		s = P
		p = Q
		goto e
	}
	B = P
	C = Q
	goto o
a:
	aL = m.G1
	Fn7830(m, aL+53628, o, aL+2662)
	a = m.M
	P = n
	Q = V
	goto p
E:
	Y = m.G5
	if k == Y {
		O = Y
		goto j
	}
	Z = b + 60
	c = k
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[116])))
	l = Fn7829(m, a3, Z, -2147483647)
	a = m.M
	if l != 0 {
		goto G
	}
	n = c
	o = 89
	goto a
H:
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
I:
	V = 0
	h = m.Env.PySet_New(m, V)
	a = m.M
	if h != 0 {
		goto E
	}
	n = k
	o = 88
	goto a
l:
	if l2 != 1 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	k = z
	goto k
m:
	aU = m.G1
	aV = Fn7962(m, l3, l1+l2<<2, b+56, b+52, l2, E, aU+53652)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV < 0 {
		goto H
	}
	if l2 != 0 {
		k = j
		goto k
	}
	if j != 0 {
		k = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 53652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 107899
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, y+107279, b+32)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto m
c:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	n = c
	o = r
	goto a
j:
	aE = m.G14
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		aH = aE
		goto L
	}
	aG = m.G14
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	aH = aG
L:
	P = O
	Q = aH
	goto p
M:
	O = aD
	goto j
G:
	aa = m.Env.PySet_Contains(m, h, l)
	a = m.M
	if -1 < aa {
		ac = aa
		goto r
	}
	ab = Fn7971(m, h, l)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto r
	}
	i = l
	r = 89
	goto c
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if ac != 0 {
		O = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[116])))
	q = Fn7829(m, a5, Z, -2147483647)
	a = m.M
	if q == 0 {
		n = c
		o = 90
		goto a
	}
	a6 = m.Env.PySet_Add(m, h, q)
	a = m.M
	if a6 == -1 {
		i = q
		r = 90
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	a7 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[117])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ai == 0 {
		goto N
	}
	a9 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, G, ah)
	a = m.M
	d = a9
O:
	if d != 0 {
		goto P
	}
	n = c
	o = 92
	goto a
N:
	ba = m.Env.PyObject_GetAttr(m, G, ah)
	a = m.M
	d = ba
	goto O
P:
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[118])))
	bc = m.G5
	if t != bc {
		goto Q
	}
	bd = m.G5
	if d != bd {
		goto f
	}
	u = 1
g:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	bn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[119])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ap == 0 {
		goto R
	}
	bp = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, J, ao)
	a = m.M
	e = bp
S:
	if e != 0 {
		goto T
	}
	n = c
	o = 93
	goto a
U:
	bm = m.Env.PyUnicode_Equal(m, d, t)
	a = m.M
	u = base.B2i32(bm != 0)
	goto g
f:
	aj = 92
	f = m.Env.PyObject_RichCompare(m, d, t, int32(2))
	a = m.M
	if f == 0 {
		i = d
		r = aj
		goto c
	}
	bh = m.G26
	if f == bh {
		goto w
	}
	bi = m.G14
	if f == bi {
		goto w
	}
	bj = m.G5
	if f != bj {
		goto V
	}
w:
	bk = m.G26
	I = base.B2i32(f == bk)
W:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if I < 0 {
		i = d
		r = aj
		goto c
	}
	u = I
	goto g
Q:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G25
	if H == be {
		goto f
	}
	bf = m.G27
	if H != bf {
		goto X
	}
	if d != t {
		goto f
	}
	u = 1
	goto g
X:
	bg = m.G33
	if H != bg {
		goto f
	}
	if d != t {
		goto U
	}
	u = 1
	goto g
V:
	bl = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	I = bl
	goto W
v:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[120])))
	bF = m.Env.PyObject_GetOptionalAttr(m, c, bE, b+56)
	a = m.M
	if bF != 0 {
		goto Y
	}
	bG = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < az {
		goto Z
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = az + 1
Z:
	bI = m.G5
	N = bI
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aD = m.G5
	if N != aD {
		c = N
		goto F
	}
	goto M
R:
	bq = m.Env.PyObject_GetAttr(m, J, ao)
	a = m.M
	e = bq
	goto S
T:
	br = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[121])))
	bs = m.G5
	if v != bs {
		goto ab
	}
	bt = m.G5
	if e != bt {
		goto h
	}
	w = 1
i:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if w == 0 {
		goto v
	}
	av = m.G26
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		ay = av
		goto ac
	}
	ax = m.G26
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	ay = ax
ac:
	B = c
	C = ay
	goto o
ad:
	bC = m.Env.PyUnicode_Equal(m, e, v)
	a = m.M
	w = base.B2i32(bC != 0)
	goto i
h:
	aq = 93
	g = m.Env.PyObject_RichCompare(m, e, v, int32(2))
	a = m.M
	if g == 0 {
		i = e
		r = aq
		goto c
	}
	bx = m.G26
	if g == bx {
		goto A
	}
	by = m.G14
	if g == by {
		goto A
	}
	bz = m.G5
	if g != bz {
		goto ae
	}
A:
	bA = m.G26
	L = base.B2i32(g == bA)
af:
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
	if L < 0 {
		i = e
		r = aq
		goto c
	}
	w = L
	goto i
ab:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G25
	if K == bu {
		goto h
	}
	bv = m.G27
	if K != bv {
		goto ag
	}
	if e != v {
		goto h
	}
	w = 1
	goto i
ag:
	bw = m.G33
	if K != bw {
		goto h
	}
	if e != v {
		goto ad
	}
	w = 1
	goto i
ae:
	bB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	L = bB
	goto af
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA != 0 {
		N = aA
		goto aa
	}
	n = c
	o = 96
	goto a
}
func Fn8427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, bb, c, B, bc, bd, O, be, bf, bg, P, bh, C, bi, r, Q int32
	var R, bj, bk, bl, S, g, bm, T, bn, U, bo, bp, h, V, W, bq int32
	var br, D, E, X, Y, Z, aa, s, p, ab, ac, bs, bt, ad, t, ae int32
	var af, ag, ah, ai, aj, ak, al, F, am, an, ao, bu, G, bv, u, ap int32
	var x, aq, ar, as, bw, bx, by, at, e, bz, au, bA, av, bB, bC, i int32
	var y, aw, bD, bE, H, I, ax, ay, az, aA, aB, q, aC, v, J, l int32
	var aD, aE, aF, aG, bF, aH, bG, aI, bH, bI, d, aJ, aK, w, o, K int32
	var aL, bJ, aM, bK, f, aN, aO, bL, aP, bM, bN, aQ, bO, bP, bQ, bR int32
	var aR, aS, aT, aU, aV, aW, aX, z, aY, aZ, A, a0, a1, a2, a3, L int32
	var a4, n, j, k, a5, a6, a7, a8, b, bS, a9, bT, ba int32
	N = 0
	bb = m.G0
	c = bb - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bc {
	case 0:
		goto D
	case 1:
		goto E
	default:
		ba = N
	}
F:
	m.G0 = c + 16
	return ba
i:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = bT
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8178(m, l0)
	a = m.M
	goto i
a:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bS == 0 {
		goto b
	}
	Fn8430(m, 0)
	a = m.M
	a9 = m.G1
	Fn8167(m, a9+80274, b, a9+1010)
	a = m.M
	goto b
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if k == 0 {
		b = j
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		b = j
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = j
	goto a
d:
	bz = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[126])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if av == 0 {
		goto G
	}
	bB = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	i = bB
H:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto I
	}
	if 1073741823 < y {
		goto k
	}
	aw = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bE = m.G32
	if bD == bE {
		goto J
	}
	aB = c + 8
	q = 0
	aC = -2147483648
	v = i
K:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	l = Fn8160(m, v, aB, aC, J)
	a = m.M
	if q == J {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if l != 0 {
		goto L
	}
	b = 107
	goto a
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto m
	}
	bw = m.G20
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, as, bx)
	a = m.M
	if by != 0 {
		goto N
	}
	b = 107
	goto a
O:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
n:
	ao = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[122])))
	G = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[127])))
	bv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bu, G, bv)
	a = m.M
	if u == 0 {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
	e = u
	goto d
g:
	bm = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[124])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if U == 0 {
		goto P
	}
	bo = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	h = bo
Q:
	if h != 0 {
		goto R
	}
	n = g
	j = 106
	k = 0
	goto c
E:
	if l2 != 0 {
		goto n
	}
	b = 106
	goto a
D:
	bd = m.G5
	if l2 == bd {
		goto S
	}
	O = 105
	if l2 == 0 {
		b = O
		goto a
	}
	be = m.G1
	bf = m.G16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+68829)
	a = m.M
	b = O
	goto a
S:
	P = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122])))
	C = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[123])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bh, C, bi)
	a = m.M
	if r == 0 {
		goto T
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		g = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
	g = r
	goto g
T:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto o
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, R, bk)
	a = m.M
	if bl != 0 {
		goto U
	}
	b = 106
	goto a
o:
	S = Fn8170(m, C)
	a = m.M
	if S != 0 {
		g = S
		goto g
	}
	b = 106
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
P:
	bp = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	h = bp
	goto Q
R:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G32
	if bq == br {
		goto V
	}
	s = h
	p = 0
	ab = -2147483647
	ac = c + 8
W:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	ad = 0
	t = Fn8160(m, s, ac, ab, ad)
	a = m.M
	if p == ad {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	ai = 106
	if t == 0 {
		b = ai
		goto a
	}
	aj = Fn8429(m, l0, t, c+12)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if aj == 1 {
		goto O
	}
	if aj != 0 {
		b = ai
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto n
V:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
X:
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
Y:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	s = D
	p = E
	ab = 2
	ac = c + 4
	goto W
m:
	at = Fn8170(m, G)
	a = m.M
	if at != 0 {
		e = at
		goto d
	}
	b = 107
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
G:
	bC = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	i = bC
	goto H
I:
	L = 107
	if 1073741823 < y {
		b = L
		goto a
	}
	a4 = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		b = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = L
	goto a
J:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
aa:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aB = c + 4
	q = I
	aC = 1
	v = H
	goto K
L:
	bF = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[128])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aI == 0 {
		goto ab
	}
	bH = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, l, aH)
	a = m.M
	d = bH
ac:
	if d == 0 {
		A = l
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	w = 107
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		a3 = w
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aL {
		aM = K
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aL + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aM = bJ
ad:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f = m.Env.PyNumber_Add(m, o, bK)
	a = m.M
	if f == 0 {
		A = o
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	if aP == 0 {
		goto ae
	}
	bM = m.G1
	bN = m.Env.Py_EnterRecursiveCall(m, bM+14230)
	a = m.M
	if bN != 0 {
		n = d
		j = w
		k = f
		goto c
	}
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, d, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aQ != 0 {
		aT = aQ
		goto z
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO != 0 {
		n = d
		j = w
		k = f
		goto c
	}
	bP = m.G1
	bQ = m.G24
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.Env.PyErr_SetString(m, bR, bP+53532)
	a = m.M
	n = d
	j = w
	k = f
	goto c
ab:
	bI = m.Env.PyObject_GetAttr(m, l, aH)
	a = m.M
	d = bI
	goto ac
x:
	n = d
	j = a3
	k = 0
	goto c
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	a2 = 107
	if d == 0 {
		b = a2
		goto a
	}
	a3 = a2
	goto x
z:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	if z == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
ae:
	aR = 0
	aS = m.Env.PyObject_Call(m, d, f, aR)
	a = m.M
	if aS == aR {
		n = d
		j = w
		k = f
		goto c
	}
	aT = aS
	goto z
}
func Fn8432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a0, b, a1, C, D, R, E, a2, a3, i, u, a4, a5, a6, v int32
	var S, h, T, a7, F, a8, p, U, w, a9, ba, bb, V, W, X, bc int32
	var bd, be, Y, Z, d, bf, aa, bg, ab, bh, bi, f, x, ac, bj, bk int32
	var G, H, ad, ae, af, ag, q, ah, l, ai, I, j, aj, ak, al, am int32
	var bl, an, bm, ao, bn, bo, ap, aq, ar, as, bp, J, bq, r, at, au int32
	var br, bs, bt, av, aw, ax, e, bu, ay, bv, az, bw, bx, g, y, aA int32
	var by, bz, K, L, aB, aC, aD, aE, s, aF, n, aG, N, k, aH, aI int32
	var aJ, aK, bA, aL, bB, aM, bC, bD, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var z, A, aV, aW, O, P, c, aX, o, B, aY, aZ, t int32
	var bE int64
	_, _ = a6, bb
	Q = 0
	a0 = m.G0
	b = a0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	a1 = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == Q {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 107899
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, w+107279, b)
	a = m.M
b:
	Z = m.G1
	Fn8167(m, Z+83819, 113, Z+1010)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = o
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		t = o
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = o
	goto c
a:
	aX = m.G1
	Fn8167(m, aX+83819, c, aX+1010)
	a = m.M
	o = 0
	goto d
e:
	bf = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[130])))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ab == 0 {
		goto z
	}
	bh = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	f = bh
A:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto B
	}
	if 1073741823 < x {
		goto m
	}
	ac = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = m.G32
	if bj == bk {
		goto C
	}
	q = f
	ah = b + 60
	l = 0
	ai = -2147483648
D:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	j = Fn8160(m, q, ah, ai, I)
	a = m.M
	if l == I {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if j != 0 {
		goto E
	}
	c = 114
	goto a
F:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto o
	}
	bc = m.G20
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, X, bd)
	a = m.M
	if be != 0 {
		goto G
	}
	c = 114
	goto a
H:
	if i == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	T = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[122])))
	F = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[123])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if p == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		d = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
	d = p
	goto e
k:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	h = v
	goto g
l:
	E = 0
	a2 = m.G1
	a3 = Fn8404(m, l3, l1+l2<<2, b+56, E, b+52, l2, C, a2+87756, E)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 < E {
		goto H
	}
	if l2 != 0 {
		h = i
		goto g
	}
	if i != 0 {
		h = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 107899
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+107279, b+32)
	a = m.M
	goto b
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto l
o:
	Y = Fn8170(m, F)
	a = m.M
	if Y != 0 {
		d = Y
		goto e
	}
	c = 114
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
z:
	bi = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	f = bi
	goto A
h:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = O
	goto a
p:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		c = z
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		c = z
		goto a
	}
	O = z
	P = A
	goto h
i:
	bu = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[132])))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if az == 0 {
		goto K
	}
	bw = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	g = bw
L:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto M
	}
	if 1073741823 < y {
		goto q
	}
	aA = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bz = m.G32
	if by == bz {
		goto N
	}
	s = g
	aF = b + 60
	n = 0
	aG = -2147483648
O:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	k = Fn8160(m, s, aF, aG, N)
	a = m.M
	if n == N {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if k != 0 {
		goto P
	}
	c = 115
	goto a
B:
	if x <= 1073741823 {
		goto Q
	}
	c = 114
	goto a
C:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
S:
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
	q = G
	ah = b + 56
	l = H
	ai = 1
	goto D
E:
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[131])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ao == 0 {
		goto T
	}
	bn = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, h, an, j)
	a = m.M
	ap = bn
U:
	if 0 <= ap {
		goto V
	}
	z = 114
	A = j
	goto p
T:
	bo = m.Env.PyObject_SetAttr(m, h, an, j)
	a = m.M
	ap = bo
	goto U
V:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	as = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[122])))
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[123])))
	bq = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bp, J, bq)
	a = m.M
	if r == 0 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		e = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	e = r
	goto i
W:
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
		goto X
	}
	c = 115
	goto a
u:
	av = Fn8170(m, J)
	a = m.M
	if av != 0 {
		e = av
		goto i
	}
	c = 115
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Q:
	aw = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	ax = 114
	if aw != 0 {
		c = ax
		goto a
	}
	O = ax
	P = d
	goto h
K:
	bx = m.Env.PyObject_GetAttr(m, e, ay)
	a = m.M
	g = bx
	goto L
M:
	if y <= 1073741823 {
		goto Y
	}
	c = 115
	goto a
N:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	s = K
	aF = b + 56
	n = L
	aG = 1
	goto O
P:
	bA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[133])))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if aM == 0 {
		goto ab
	}
	bC = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, h, aL, k)
	a = m.M
	aN = bC
ac:
	if 0 <= aN {
		goto ad
	}
	z = 115
	A = k
	goto p
ab:
	bD = m.Env.PyObject_SetAttr(m, h, aL, k)
	a = m.M
	aN = bD
	goto ac
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		o = aQ
		goto d
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	o = aS
	goto d
Y:
	aT = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	aU = 115
	if aT == 0 {
		O = aU
		P = e
		goto h
	}
	c = aU
	goto a
}
func Fn8852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bm, b, g, bn, ad, ae, P, d, af, ag, bo, bp, bq, I, ah int32
	var c, br, ai, z, aj, bs, bt, bu, ak, bv, bw, al, bx, by, Q, J int32
	var am, an, ao, bz, ap, bA, bB, bC, aq, ar, bD, bE, bF, bG, bH, bI int32
	var bJ, R, as, bK, e, bL, bM, bN, at, au, av, aw, bO, A, S, ax int32
	var ay, t, bP, u, az, aA, j, aB, bQ, bR, v, T, aC, aD, aE, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, aF, aG, b0, k, aH, aI, f, b1, b2 int32
	var b3, aJ, aK, aL, aM, b4, B, U, aN, aO, w, b5, l, aP, aQ, b6 int32
	var n, C, aR, K, aS, aT, aU, D, b7, V, aV, aW, W, X, aX, aY int32
	var b8, aZ, Y, L, a0, x, a1, b9, ca, o, a2, a3, cb, Z, cc, aa int32
	var a4, a5, N, a6, a7, E, F, G, p, q, r, s, a8, a9, ba, bb int32
	var y, h, i, O, bc, bd, be, bf, bg, bh, ab, cd, bi, H, bj int32
	var ce, cf, bk, bl int64
	var cg float64
	_, _, _ = bq, bC, bF
	ac = 0
	bm = m.G0
	b = bm - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bn != 0 {
		bj = ac
		goto z
	}
	ad = 581
	ae = 0
	if l2 != 0 {
		goto A
	}
	y = ad
	h = ae
	i = 0
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if O == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	ab = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cd == ab {
		H = ab
		goto d
	}
	bi = m.G1
	Fn8855(m)
	a = m.M
	Fn8677(m, bi+37302, y, bi+1614)
	a = m.M
	H = ab
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8688(m, l0)
	a = m.M
	bj = H
z:
	m.G0 = b + 48
	return bj
A:
	P = 0
	d = m.Env.PyList_New(m, P)
	a = m.M
	if d == P {
		y = ad
		h = ae
		i = P
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if af != 0 {
		goto B
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 99089
	bo = m.G43
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, ag+10711, b)
	a = m.M
	a6 = 582
	a7 = 0
C:
	E = a6
	F = 0
	G = a7
e:
	p = E
	q = 0
	r = F
	s = G
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if s == 0 {
		y = p
		h = q
		i = r
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		y = p
		h = q
		i = r
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		y = p
		h = q
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	y = p
	h = q
	i = r
	goto b
B:
	I = 582
	ah = 0
	c = m.Env.PyObject_GetIter(m, af)
	a = m.M
	if c == 0 {
		E = I
		F = ah
		G = 0
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+112))
	if ai == 0 {
		E = I
		F = ah
		G = c
		goto e
	}
D:
	z = m.T0[ai].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if z != 0 {
		goto E
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto q
	}
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn8684(m, aj, bt)
	a = m.M
	if bu != 0 {
		goto F
	}
	a6 = I
	a7 = c
	goto C
a:
	E = 581
	F = 0
	G = c
	goto e
G:
	p = 581
	q = a1
	r = o
	s = c
	goto k
r:
	b1 = m.G5
	if f != b1 {
		goto H
	}
	l = 2147483647
l:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if l < C {
		goto I
	}
	aR = C
J:
	if l < 0 {
		goto K
	}
	K = aR
L:
	aS = C + u
	aT = 0
	if aT < aS {
		goto M
	}
	aU = aT
N:
	if u < 0 {
		goto O
	}
	D = u
P:
	if D < K {
		goto Q
	}
	b7 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[134])))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= aV {
		W = V
		goto t
	}
	L = V
	a0 = aV
R:
	*(*int32)(unsafe.Add(a, uint32(L))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	x = L
u:
	a1 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	o = m.Env.PyNumber_Add(m, ca, x)
	a = m.M
	if o != 0 {
		goto S
	}
	p = 581
	q = a1
	r = 0
	s = c
	goto k
q:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		H = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		H = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = d
	goto d
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
E:
	ak = m.G5
	if z == ak {
		Q = ak
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bw = m.G27
	if bv == bw {
		Q = z
		goto v
	}
	al = 0
	bx = Fn8845(m, b+44)
	a = m.M
	if bx < al {
		E = I
		F = al
		G = c
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q = by
v:
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	if J == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if bz == 0 {
		ap = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 46773
		bA = m.G17
		bB = *(*int32)(unsafe.Add(a, uint32(bA)))
		bC = m.Env.PyErr_Format(m, bB, ap+68239, b+16)
		a = m.M
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if aq == 0 {
		ar = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 59789
		bD = m.G17
		bE = *(*int32)(unsafe.Add(a, uint32(bD)))
		bF = m.Env.PyErr_Format(m, bE, ar+68239, b+32)
		a = m.M
		goto a
	}
	bG = m.G5
	if aq == bG {
		bH = m.G1
		bI = m.G16
		bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
		m.Env.PyErr_SetString(m, bJ, bH+71826)
		a = m.M
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		e = R
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
	bK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = bK
T:
	bL = m.G5
	if e != bL {
		goto U
	}
	u = 0
n:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	j = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bQ = m.G27
	bR = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[135])))
	if aB != bQ {
		goto V
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if T&1 == 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	f = v
	goto r
U:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+87)))
	if bN&1 == 0 {
		goto Y
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = int32(uint32(at) >> 3)
	switch au {
	case 0:
		u = au
		goto n
	case 1:
		goto Z
	default:
	}
	bO = m.Env.PyLong_AsSsize_t(m, e)
	a = m.M
	t = bO
f:
	if t != -1 {
		u = t
		goto n
	}
aa:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto ab
	}
	p = 581
	q = e
	r = 0
	s = c
	goto k
Y:
	A = m.Env.PyNumber_Index(m, e)
	a = m.M
	if A == 0 {
		goto aa
	}
	S = Fn8848(m, A)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		t = S
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		t = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = S
	goto f
Z:
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at&2 != 0 {
		goto ac
	}
	aw = av
ad:
	t = aw
	goto f
ac:
	aw = 0 - av
	goto ad
ab:
	u = -1
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k != 0 {
		f = k
		goto r
	}
	goto a
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aD != 0 {
		goto af
	}
	aG = aF
ag:
	b0 = m.Env.PyLong_FromLong(m, aG+3)
	a = m.M
	k = b0
	goto c
V:
	bX = m.G25
	if aB != bX {
		goto ah
	}
	cg = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bY = m.Env.PyFloat_FromDouble(m, base.F64_add(cg, float64(3)))
	a = m.M
	k = bY
	goto c
W:
	aD = T & 2
	aE = int32(uint32(T) >> 3)
	if aE == 1 {
		goto ae
	}
	if aE != 2 {
		goto ai
	}
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	bk = ce<<30 | cf
	if aD != 0 {
		goto aj
	}
	bl = bk
ak:
	bS = m.Env.PyLong_FromLongLong(m, bl+3)
	a = m.M
	k = bS
	goto c
ai:
	bT = m.G27
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+48))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, j, v)
	a = m.M
	k = bW
	goto c
aj:
	bl = 0 - bk
	goto ak
ah:
	bZ = m.Env.PyNumber_Add(m, j, v)
	a = m.M
	k = bZ
	goto c
af:
	aG = 0 - aF
	goto ag
H:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+87)))
	if b3&1 == 0 {
		goto al
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = int32(uint32(aJ) >> 3)
	switch aK {
	case 0:
		l = aK
		goto l
	case 1:
		goto am
	default:
	}
	b4 = m.Env.PyLong_AsSsize_t(m, f)
	a = m.M
	w = b4
g:
	if w != -1 {
		l = w
		goto l
	}
an:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 != 0 {
		goto a
	}
	l = -1
	goto l
al:
	B = m.Env.PyNumber_Index(m, f)
	a = m.M
	if B == 0 {
		goto an
	}
	U = Fn8848(m, B)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		w = U
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		w = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = U
	goto g
am:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aJ&2 != 0 {
		goto ao
	}
	aM = aL
ap:
	w = aM
	goto g
ao:
	aM = 0 - aL
	goto ap
x:
	X = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aX = int32(uint32(X)>>2) & 7
	if X&32 == 0 {
		goto aq
	}
	if X&64 != 0 {
		goto ar
	}
	aY = 28
as:
	aZ = n + aY
at:
	Y = m.Env.PyUnicode_FromKindAndData(m, aX, aZ+aX*D, K-D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	if Y == 0 {
		goto a
	}
	x = Y
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	x = W
	goto u
Q:
	if K != C {
		goto x
	}
	if D != 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if aW < 1073741824 {
		L = n
		a0 = aW
		goto R
	}
	W = n
	goto t
I:
	aR = l
	goto J
K:
	K = C + l
	goto L
M:
	aU = aS
	goto N
O:
	D = aU
	goto P
aq:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aZ = b8
	goto at
ar:
	aY = 20
	goto as
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb <= Z {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z + 1
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cc+Z<<2))) = o
	N = 0
o:
	if N == 0 {
		goto D
	}
	goto G
au:
	aa = m.Env.PyList_Append(m, d, o)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		N = aa
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		N = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	N = aa
	goto o
}
func Fn9204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aT, b, aU, D, E, P, F, aV, aW, h, v, aX, aY, aZ, w int32
	var Q, x, R, n, a0, G, a1, o, S, y, a2, a3, a4, T, U, V int32
	var a5, a6, a7, W, c, a8, a9, ba, bb, X, bc, H, bd, p, Y, Z int32
	var be, bf, bg, aa, j, bh, bi, I, J, ab, ac, ad, ae, af, q, k int32
	var ag, bj, bk, e, ah, ai, aj, ak, al, am, z, r, an, bl, bm, bn int32
	var bo, f, bp, ao, bq, ap, br, bs, aq, A, ar, as, bt, K, bu, s int32
	var at, au, bv, bw, bx, av, aw, ax, d, by, bz, L, N, ay, az, aA int32
	var aB, l, t, aC, aD, aE, aF, aG, aH, aI, i, aJ, B, aK, aL, aM int32
	var bA, bB, bC, bD, aN, aO, aP, g, C, aQ, aR, aS, u int32
	var bE int64
	_, _, _ = aZ, a4, bD
	O = 0
	aT = m.G0
	b = aT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aU = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	if l3 == O {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 48879
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 107899
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, y+107279, b+16)
	a = m.M
b:
	aS = m.G1
	Fn8953(m, aS+48859, 597, aS+1770)
	a = m.M
	u = 0
d:
	m.G0 = b + 112
	return u
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		u = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		u = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		u = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = g
	goto d
e:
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
	aP = m.G1
	Fn8953(m, aP+48859, 598, aP+1770)
	a = m.M
	g = 0
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	bA = m.G1
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, bA+68239, b)
	a = m.M
	goto e
p:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		g = B
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		g = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = B
	goto c
a:
	aJ = m.G1
	Fn8953(m, aJ+48859, i, aJ+1770)
	a = m.M
	B = 0
	goto p
f:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G32
	if by == bz {
		goto A
	}
	l = 0
	t = d
	aC = b + 84
	aD = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aE = Fn8941(m, t, aC, aD)
	a = m.M
	if l == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if aE != 0 {
		B = aE
		goto p
	}
	i = 600
	goto a
h:
	ax = m.G1
	Fn8953(m, ax+48859, 598, ax+1770)
	a = m.M
	g = 0
	goto c
i:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a9 != 0 {
		goto C
	}
	aM = a8 + 60025
	goto o
D:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto E
	}
	a5 = m.G20
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, V, a6)
	a = m.M
	if a7 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	W = Fn8951(m, G)
	a = m.M
	if W == 0 {
		goto h
	}
	c = W
	goto i
F:
	if h == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
j:
	R = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[137])))
	G = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[138])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a0, G, a1)
	a = m.M
	if o == 0 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		c = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	c = o
	goto i
l:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	x = w
	goto j
m:
	F = 0
	aV = m.G1
	aW = Fn9114(m, l3, l1+l2<<2, b+80, F, b+76, l2, D, aV+48879, F)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aW < F {
		goto F
	}
	if l2 != 0 {
		x = h
		goto j
	}
	if h != 0 {
		x = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 48879
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 107899
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+107279, b+48)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto m
C:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bb == 0 {
		aM = ba + 78206
		goto o
	}
	X = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[137])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[139])))
	bd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, H, bd)
	a = m.M
	if p == 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
	j = p
r:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G32
	if bh == bi {
		goto J
	}
	af = b + 80 | 4
	q = c
	k = 0
	ag = -2147483644
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	e = Fn8941(m, q, af, ag)
	a = m.M
	if k == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if e == 0 {
		goto h
	}
	z = 599
	r = m.G1
	an = 0
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	f = Fn8937(m, r+860232, an, bl, n, bm, bn, bo)
	a = m.M
	if f == an {
		i = z
		goto a
	}
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[143])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if ap == 0 {
		goto L
	}
	br = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, e, ao, f)
	a = m.M
	aq = br
M:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if aq < 0 {
		goto N
	}
	if 1073741823 < A {
		goto u
	}
	ar = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	as = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[137])))
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[144])))
	bu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bt, K, bu)
	a = m.M
	if s == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		d = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
	d = s
	goto f
I:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	be = m.G20
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, Z, bf)
	a = m.M
	if bg == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn8951(m, H)
	a = m.M
	if aa == 0 {
		goto e
	}
	j = aa
	goto r
J:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	af = b + 80
	q = I
	k = J
	ag = 5
	goto K
L:
	bs = m.Env.PyObject_SetAttr(m, e, ao, f)
	a = m.M
	aq = bs
	goto M
N:
	if 1073741823 < A {
		i = z
		goto a
	}
	aw = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		i = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = z
	goto a
O:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto w
	}
	bv = m.G20
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, au, bw)
	a = m.M
	if bx != 0 {
		goto S
	}
	i = 600
	goto a
w:
	av = Fn8951(m, K)
	a = m.M
	if av != 0 {
		d = av
		goto f
	}
	i = 600
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
A:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
T:
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
U:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	l = N
	t = L
	aC = b + 80
	aD = 3
	goto B
}
func Fn9476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, a6, b, C, D, E, X, F, Y, G, Z, H, aa, I, ab, a7 int32
	var a8, ac, a9, ad, ba, ae, g, bb, J, bc, K, bd, L, be, k, af int32
	var N, O, ag, P, ah, Q, ai, R, aj, bf, ak, bg, al, h, bh, am int32
	var an, bi, bj, bk, d, ao, l, S, T, U, V, ap, bl, aq, ar, f int32
	var bm, bn, as, at, au, av, c, aw, ax, ay, az, aA, bo, n, bp, bq int32
	var aB, br, o, aC, aD, i, aE, aF, aG, aH, aI, aJ, e, p, aK, aL int32
	var q, aM, aN, r, aO, aP, s, aQ, aR, t, aS, aT, u, v, bs, bt int32
	var bu, w, aU, aV, x, aW, aX, y, aY, aZ, z, a0, a1, A, a2, a3 int32
	var a4, j int32
	var a5, bv, bw, bx, W int64
	_, _, _, _ = bh, bk, bm, bu
	B = 0
	a6 = m.G0
	b = a6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	C = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == B {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 98377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	bh = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto A
	}
	am = h + 7868
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 4 {
		goto C
	}
	an = 5
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+107279, b)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a4 = m.G1
	Fn9297(m, a4+98372, 155, a4+3054)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 98377
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29282
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+107279, b+32)
	a = m.M
	goto f
a:
	ao = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[148])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[149])))
	if ap < 1 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bl != 28 {
		goto v
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[149]))) = ar
	f = *(*int32)(unsafe.Add(a, uint32(aq+994404+ar<<2)+1592))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(f))) = W
	bm = m.Env.PyObject_Init(m, f, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ay + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
J:
	bo = m.G2
	n = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	o = Fn9460(m, bp, bo+5350, bq, c, aB, aB, br)
	a = m.M
	if o == 0 {
		i = c
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		e = o
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = c
		aJ = o
		goto w
	}
	e = o
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		j = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		j = e
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = e
	goto c
p:
	switch l2 + -4 {
	case 0:
		N = B
		goto x
	case 1:
		goto K
	default:
		goto z
	}
q:
	a7 = m.G1
	a8 = Fn9448(m, l3, l1+l2<<2, b+64, b+96, l2, D, a7+98377)
	a = m.M
	if a8 < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac != 0 {
		g = ac
		goto L
	}
	a9 = m.G14
	ad = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ad {
		goto M
	}
	ba = m.G14
	*(*int32)(unsafe.Add(a, uint32(ba))) = ad + 1
M:
	ae = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	g = ae
L:
	if 3 < uint32(l2) {
		d = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bb != 0 {
		goto N
	}
	u = l2
	goto d
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto q
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto r
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto s
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto t
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	goto u
N:
	J = l2 + 1
	if J == 4 {
		d = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if bc == 0 {
		u = J
		goto d
	}
	K = l2 + 2
	if K == 4 {
		d = g
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bd == 0 {
		u = K
		goto d
	}
	L = l2 + 3
	if L == 4 {
		d = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if be == 0 {
		u = L
		goto d
	}
	d = g
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if N != 0 {
		d = N
		goto a
	}
	bf = m.G14
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto X
	}
	bg = m.G14
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
X:
	al = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	d = al
	goto a
K:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	N = k
	goto x
A:
	am = h + 8549
	goto B
C:
	an = 4
	goto D
w:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	e = aJ
	goto e
k:
	aE = m.G1
	Fn9297(m, aE+98372, 155, aE+3054)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		e = 0
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	aH = 0
	if aG != 0 {
		e = aH
		goto e
	}
	aI = i
	aJ = aH
	goto w
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+152))
	as = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if as != 0 {
		c = as
		goto E
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		goto k
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
	goto k
}
func Fn9514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aX, b, W, t, X, F, Y, G, Z, H, aa, aY, aZ, I, ab int32
	var J, ac, K, ad, u, a0, a1, a2, a3, a4, ae, af, L, N, a5, O int32
	var P, j, k, a6, a7, a8, a9, ag, ah, v, l, Q, R, ai, ba, aj int32
	var ak, n, bb, bc, al, am, an, ao, ap, c, aq, ar, bd, be, bf, bg int32
	var as, at, bh, au, S, bi, av, bj, bk, g, w, bl, aw, x, ax, T int32
	var ay, az, o, aA, bm, bn, aB, aC, aD, p, bo, bp, bq, br, d, bs int32
	var U, aE, q, aF, e, f, aG, i, h, aH, aI, y, aJ, aK, z, aL int32
	var aM, A, aN, aO, r, B, bt, bu, bv, C, aP, aQ, D, aR, aS, E int32
	var aT, aU, aV, s int32
	var bw, bx, aW int64
	_, _, _ = a2, bb, bv
	V = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == V {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	X = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 37767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29282
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+107279, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	aV = m.G1
	Fn9297(m, aV+37749, 402, aV+3054)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 37767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29282
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, B+107279, b+32)
	a = m.M
	goto c
y:
	r = k + 2
	goto b
z:
	r = k + 3
	goto b
A:
	r = l2 + N
	goto b
f:
	ah = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[156])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[157])))
	if ai < 1 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ba != 20 {
		goto p
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[157]))) = ak
	n = *(*int32)(unsafe.Add(a, uint32(aj+994404+ak<<2)+1700))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(n))) = aW
	bb = m.Env.PyObject_Init(m, n, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
D:
	bd = m.G26
	if l == bd {
		goto q
	}
	be = m.G14
	if l == be {
		goto q
	}
	bf = m.G5
	if l != bf {
		goto E
	}
q:
	bg = m.G26
	at = base.B2i32(l == bg)
F:
	if at == 0 {
		goto j
	}
	bh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[158])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if av == 0 {
		goto G
	}
	bj = m.T0[av].(func(*base.Module, int32, int32) int32)(m, S, au)
	a = m.M
	g = bj
H:
	w = 406
	if g == 0 {
		e = c
		f = w
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = Fn9494(m, bl, g, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		goto I
	}
	if 1073741823 < x {
		goto r
	}
	ax = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aB = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if aB != 0 {
		goto K
	}
	e = c
	f = 407
a:
	aG = m.G1
	Fn9297(m, aG+37749, f, aG+3054)
	a = m.M
	i = e
	h = 0
g:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		s = h
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		s = h
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = h
	goto e
u:
	ae = 3
	af = l2 & ae
	if af == ae {
		P = l2
		goto L
	}
	L = b + 80 + l2<<2
	N = 0
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a5 == 0 {
		goto A
	}
	O = N + 1
	if af^O != 3 {
		L = L + 4
		N = O
		goto M
	}
	P = l2 + O
L:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + P<<2
	k = P
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		r = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto O
	}
	r = k + 1
	goto b
v:
	a3 = m.G1
	a4 = Fn9448(m, l3, X, b+64, b+80, l2, t, a3+37767)
	a = m.M
	if a4 < 0 {
		goto c
	}
	goto u
m:
	if l2 != 3 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aY = m.G1
	aZ = Fn9448(m, l3, X, b+64, b+80, l2, t, aY+37767)
	a = m.M
	if aZ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto n
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto o
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto z
	}
	ag = k + 4
	if ag != 3 {
		j = j + 16
		k = ag
		goto N
	}
	goto f
p:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+152))
	al = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if al != 0 {
		c = al
		goto B
	}
	am = 402
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		e = an
		f = am
		goto a
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	e = ap
	f = am
	goto a
E:
	as = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= as {
		at = as
		goto F
	}
	e = c
	f = 405
	goto a
I:
	if 1073741823 < x {
		e = c
		f = w
		goto a
	}
	aF = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		e = c
		f = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = c
	f = w
	goto a
G:
	bk = m.Env.PyObject_GetAttr(m, S, au)
	a = m.M
	g = bk
	goto H
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	p = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	d = Fn9288(m, p+865820, 0, bo, c, bp, bq, br)
	a = m.M
	if d == 0 {
		e = c
		f = 409
		goto a
	}
	bs = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = U
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE + 1
V:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= q {
		i = c
		h = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		i = c
		h = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		i = c
		h = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = c
	h = d
	goto g
}
func Fn9668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, c, P, aT, d, aU, aV, aW, aX, Q int32
	var aY, R, z, S, A, B, T, U, C, V, aZ, h, W, D, E, X int32
	var a0, Y, F, f, a1, a2, a3, q, G, Z, H, aa, a4, ab, I, ac int32
	var a5, ad, i, J, a6, K, a7, ae, af, ag, r, ah, ai, a8, a9, ba int32
	var aj, bb, bc, bd, j, ak, al, be, am, an, s, ao, ap, k, aq, ar int32
	var bf, L, t, as, at, bg, bh, l, au, av, aw, ax, ay, bi, az, bj int32
	var bk, bl, bm, bn, u, bo, N, aA, aB, bp, bq, br, bs, v, aC, aD int32
	var bt, bu, bv, bw, aE, aF, bx, O, g, n, aG, aH, aI, by, bz, bA int32
	var bB, bC, bD, bE, bF, o, p, w, bG, x, aJ, aK, y, aL, aM, e int32
	_, _, _, _ = bd, bh, bC, bG
	aN = m.G0
	b = aN - 64
	m.G0 = b
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aP)
	if aO == 0 {
		goto y
	}
	aQ = m.G1
	aR = m.G34
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+58699)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
z:
	aT = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	if l1 == d {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aW&64 == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if -1 < Q {
		goto o
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aY&64 == 0 {
		goto o
	}
	R = 1
	if l1 == d {
		h = R
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= S {
		goto C
	}
	W = 0
D:
	K = W
p:
	if K == 0 {
		goto E
	}
A:
	a7 = Fn9671(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if 0 <= a7 {
		goto f
	}
a:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	aL = Fn9655(m, l0, y, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aL != 1 {
		goto F
	}
	e = aM
	goto b
f:
	bi = m.G5
	if l3 == bi {
		u = 0
		goto i
	}
	az = 0
	if l3 == az {
		u = az
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bk = m.G28
	if bj == bk {
		u = l3
		goto i
	}
	bl = m.G1
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+68548)
	a = m.M
	goto a
E:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[164])))
	if a9 != ba {
		goto G
	}
	aj = Fn9668(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	k = aj
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto H
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	e = k
	goto b
g:
	a6 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = a6
	goto p
o:
	if Q&67108864 == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto I
	}
	J = 0
s:
	K = J
	goto p
c:
	W = h
	goto D
B:
	C = l1
J:
	if C == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if V != d {
		C = V
		goto J
	}
	h = R
	goto c
C:
	A = z + 16
	B = S + -1
L:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	U = base.B2i32(T == d)
	if T == d {
		h = U
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto L
	}
	h = U
	goto c
K:
	aZ = m.G23
	h = base.B2i32(d == aZ)
	goto c
I:
	E = d + 16
	X = D
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a0 {
		goto N
	}
	Y = X + -1
	if Y != 0 {
		E = E + 4
		X = Y
		goto M
	}
	F = 0
O:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if -1 < a2 {
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a3&64 == 0 {
		goto d
	}
	q = 1
	if l1 == f {
		i = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if Z < 1 {
		goto d
	}
	H = G + 16
	aa = Z
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == f {
		i = q
		goto e
	}
	ab = aa + -1
	if ab == 0 {
		goto d
	}
	H = H + 4
	aa = ab
	goto Q
N:
	J = 1
	goto s
e:
	J = i
	goto s
R:
	i = 0
	goto e
d:
	ad = F + 1
	if ad != D {
		F = ad
		goto O
	}
	goto R
P:
	I = l1
S:
	if I == 0 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ac != f {
		I = ac
		goto S
	}
	i = q
	goto e
T:
	a5 = m.G23
	if f == a5 {
		i = q
		goto e
	}
	goto d
U:
	Fn9660(m, l0)
	a = m.M
	goto f
G:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[165])))
	bd = m.Env.PyObject_GetOptionalAttr(m, c, bc, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto V
	}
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
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto U
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	e = am
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto W
	}
	an = 1
X:
	s = Fn9636(m, j, b+32|4, an+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		k = s
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		k = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = s
	goto j
W:
	an = 2
	goto X
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bh = Fn9662(m, bg, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = Fn9655(m, l0, l, b+60)
	a = m.M
	if l == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == 1 {
		e = ay
		goto b
	}
	Fn9656(m, au, ay, 0)
	a = m.M
	e = ax
	goto b
i:
	bo = m.G5
	if l2 == bo {
		goto Y
	}
	N = l2
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if aB&1073741824 == 0 {
		goto aa
	}
	if N != 0 {
		goto ab
	}
	o = l1
	p = 0
	w = aA
m:
	m.Env.PyErr_SetObject(m, w, o)
	a = m.M
	if u == 0 {
		goto ac
	}
	bG = m.Env.PyException_SetTraceback(m, o, u)
	a = m.M
ac:
	if p == 0 {
		goto a
	}
	x = p
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
Y:
	N = 0
	goto Z
aa:
	if -1 < aB {
		goto u
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bs&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if aC&1073741824 == 0 {
		aE = aC
		goto v
	}
	aD = 0
	if v != l1 {
		goto af
	}
	o = l2
	p = aD
	w = l1
	goto m
ab:
	bp = m.G1
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.Env.PyErr_SetString(m, br, bp+62056)
	a = m.M
	goto a
u:
	bD = m.G1
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+48367)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if by&64 == 0 {
		goto ag
	}
	o = n
	p = n
	w = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	g = O
	goto n
v:
	if aE&67108864 == 0 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		g = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
	g = l2
	goto n
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	aE = bw
	goto v
ae:
	bu = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bu
	goto x
af:
	bt = m.Env.PyObject_IsSubclass(m, v, l1)
	a = m.M
	switch bt + 1 {
	case 0:
		goto a
	case 1:
		goto ai
	default:
		o = l2
		p = aD
		w = v
		goto m
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bx = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bx
	goto x
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, bz+97449, b)
	a = m.M
	x = n
	goto ad
F:
	Fn9656(m, aL, aM, 0)
	a = m.M
	e = y
	goto b
}
func Fn10314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, B, C, P, D, Q, E, aU, aV, R, aW, u, S int32
	var F, aX, v, aY, aZ, a0, w, T, U, x, V, G, H, W, a1, y int32
	var X, o, a2, Y, c, a3, Z, a4, l, a5, aa, ab, ac, a6, a7, a8 int32
	var z, ad, ae, af, a9, n, ag, ah, ai, ba, bb, aj, bc, ak, bd, be int32
	var d, bf, p, bg, bh, I, bi, bj, bk, al, g, bl, bm, bn, bo, bp int32
	var J, am, an, bq, q, ao, ap, br, K, aq, bs, bt, bu, ar, bv, as int32
	var bw, bx, e, by, bz, bA, bB, at, r, s, au, av, aw, ax, ay, az int32
	var bC, bD, aA, aB, aC, bE, aD, bF, aE, bG, bH, f, aF, aG, bI, bJ int32
	var aH, aI, L, aJ, aK, aL, h, aM, N, aN, i, j, aO, aP, k, A int32
	var aQ, aR, t int32
	var bK int64
	_, _, _ = a0, a5, a8
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bK = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto h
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 55741
	a5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aa = l + 7868
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 1 {
		goto D
	}
	ab = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	if l2 < 1 {
		goto F
	}
	ac = l + 29282
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, l+107279, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	af = m.G1
	Fn10121(m, af+55716, 724, af+1036)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
p:
	ag = 727
	if n == 0 {
		h = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ba = m.G5
	if n == ba {
		goto H
	}
	bb = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[171])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ak == 0 {
		goto I
	}
	bd = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	d = bd
J:
	if d == 0 {
		h = ag
		goto a
	}
	bf = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[172])))
	bg = m.G5
	if p != bg {
		goto K
	}
	bh = m.G5
	if d != bh {
		goto d
	}
	q = 1
e:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if q == 0 {
		goto L
	}
H:
	br = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[170])))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		i = c
		j = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[170])))
	i = c
	j = bt
f:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		k = j
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		k = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = k
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		t = k
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		t = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = k
	goto c
M:
	a9 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	n = a9
	goto p
g:
	a2 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[169])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Z == 0 {
		goto M
	}
	a4 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	n = a4
	goto p
m:
	switch l2 + -1 {
	case 0:
		G = 0
		goto s
	case 1:
		goto N
	default:
		goto A
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
n:
	E = 0
	aU = m.G1
	aV = Fn10222(m, l3, l1+l2<<2, b+56, E, b+72, l2, B, aU+55741, E)
	a = m.M
	if aV < E {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		F = R
		goto O
	}
	aW = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[168])))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	F = u
O:
	if l2 != 0 {
		o = F
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX != 0 {
		o = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 55741
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 107899
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+107279, b+32)
	a = m.M
	goto h
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto n
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto o
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if G != 0 {
		o = G
		goto g
	}
	a1 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[168])))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	o = y
	goto g
N:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	G = x
	goto s
B:
	aa = l + 8549
	goto C
D:
	ab = 1
	goto E
F:
	ac = l + 107899
	goto G
a:
	aM = m.G1
	Fn10121(m, aM+55716, h, aM+1036)
	a = m.M
	N = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == N {
		k = N
		goto j
	}
	i = aN
	j = N
	goto f
t:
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
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, bD, b+56, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if aA != 0 {
		i = c
		j = aA
		goto f
	}
	h = 730
	goto a
k:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		h = s
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = s
	goto a
L:
	bu = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[174])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if as == 0 {
		goto X
	}
	bw = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	e = bw
Y:
	if e != 0 {
		goto Z
	}
	h = 729
	goto a
I:
	be = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	d = be
	goto J
aa:
	bq = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(bq != 0)
	goto e
d:
	al = 727
	g = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if g == 0 {
		r = d
		s = al
		goto k
	}
	bl = m.G26
	if g == bl {
		goto w
	}
	bm = m.G14
	if g == bm {
		goto w
	}
	bn = m.G5
	if g != bn {
		goto ab
	}
w:
	bo = m.G26
	J = base.B2i32(g == bo)
ac:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if 0 <= J {
		q = J
		goto e
	}
	r = d
	s = al
	goto k
K:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G25
	if I == bi {
		goto d
	}
	bj = m.G27
	if I != bj {
		goto ad
	}
	if d != p {
		goto d
	}
	q = 1
	goto e
ad:
	bk = m.G33
	if I != bk {
		goto d
	}
	if d != p {
		goto aa
	}
	q = 1
	goto e
ab:
	bp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	J = bp
	goto ac
X:
	bx = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	e = bx
	goto Y
Z:
	by = m.G26
	if e == by {
		goto y
	}
	bz = m.G14
	if e == bz {
		goto y
	}
	bA = m.G5
	if e != bA {
		goto ae
	}
y:
	bB = m.G26
	aw = base.B2i32(e == bB)
	goto t
ae:
	at = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= at {
		aw = at
		goto t
	}
	r = e
	s = 729
	goto k
V:
	bE = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[169])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aE == 0 {
		goto af
	}
	bG = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	f = bG
ag:
	aF = 731
	if f == 0 {
		h = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aH = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	L = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		aK = L
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ
ai:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if aH != 0 {
		i = c
		j = aH
		goto f
	}
	h = aF
	goto a
af:
	bH = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	f = bH
	goto ag
}
func Fn10362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, p, a8, W, E, F, X, G, Y, H, Z, I, aa, J, ab int32
	var K, a9, ba, ac, bb, ad, bc, ae, f, af, q, ag, g, ah, bd, ai int32
	var be, aj, h, bf, L, bg, N, bh, O, r, ak, al, s, am, P, Q int32
	var R, an, S, ao, T, ap, bi, aq, bj, ar, as, t, at, au, bk, av int32
	var bl, aw, i, bm, ax, ay, bn, bo, bp, j, d, k, l, n, c, az int32
	var bq, br, u, aA, aB, aC, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, v, aQ, aR, w, aS, aT, U, x, bs, bt, bu, y int32
	var aU, aV, z, aW, aX, A, aY, aZ, B, a0, a1, C, a2, a3, D, a4 int32
	var a5, a6, o int32
	var V, bv, bw, bx int64
	_, _, _ = bm, bp, bu
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	p = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	bv = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8414
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 29282
	bm = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto C
	}
	ax = i + 7868
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 3 {
		goto E
	}
	ay = 5
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, i+107279, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a6 = m.G1
	Fn10121(m, a6+8387, 1395, a6+1036)
	a = m.M
	o = 0
c:
	m.G0 = b + 128
	return o
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 8414
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29282
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+107279, b+32)
	a = m.M
	goto d
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483642), int32(0))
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
	if u == 0 {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		e = aE
		goto v
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	e = aG
v:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if n == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		o = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		o = e
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = e
	goto c
n:
	O = 0
	switch l2 + -3 {
	case 0:
		P = O
		Q = O
		goto y
	case 1:
		al = O
		goto z
	case 2:
		goto I
	default:
		goto B
	}
o:
	K = 0
	a9 = m.G1
	ba = Fn10222(m, l3, l1+l2<<2, b+64, K, b+96, l2, E, a9+8414, K)
	a = m.M
	if ba < K {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		f = ac
		goto J
	}
	bb = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ad {
		goto K
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ad + 1
K:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	f = ae
J:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != 0 {
		g = af
		goto L
	}
	q = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	g = q
L:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah != 0 {
		h = ah
		goto N
	}
	bd = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ai {
		goto O
	}
	be = m.G14
	*(*int32)(unsafe.Add(a, uint32(be))) = ai + 1
O:
	aj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	h = aj
N:
	if 2 < uint32(l2) {
		j = g
		d = f
		k = h
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bf != 0 {
		goto P
	}
	U = l2
	goto j
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto r
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	goto s
P:
	L = l2 + 1
	if L == 3 {
		j = g
		d = f
		k = h
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bg == 0 {
		U = L
		goto j
	}
	N = l2 + 2
	if N == 3 {
		j = g
		d = f
		k = h
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bh == 0 {
		U = N
		goto j
	}
	j = g
	d = f
	k = h
	goto a
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	if Q != 0 {
		as = Q
		goto Y
	}
	bi = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < aq {
		goto Z
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = aq + 1
Z:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	as = ar
Y:
	if P != 0 {
		au = P
		goto aa
	}
	t = *(*int32)(unsafe.Add(a, uint32(W)+8))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	au = t
aa:
	bk = m.G14
	av = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < av {
		goto ac
	}
	bl = m.G14
	*(*int32)(unsafe.Add(a, uint32(bl))) = av + 1
ac:
	aw = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	j = au
	d = as
	k = aw
	goto a
z:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	P = al
	Q = s
	goto y
I:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	al = r
	goto z
C:
	ax = i + 8549
	goto D
E:
	ay = 3
	goto F
H:
	aH = m.G1
	Fn10121(m, aH+8387, 1398, aH+1036)
	a = m.M
	e = 0
	goto v
}
func Fn11032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bA, d, c, bB, bC, at, bD, bE, bF, s, au, bG, bH, bI, av, bJ int32
	var bK, aw, ax, F, bL, ay, G, az, aa, bM, bN, ab, b, w, j, bO int32
	var bP, aA, bQ, ac, aB, ad, aC, aD, ae, af, aE, aF, bR, bS, bT, aG int32
	var aH, aI, aJ, aK, ag, aL, H, aM, aN, bU, aO, ah, bV, aP, bW, bX int32
	var t, I, aQ, aR, bY, e, aS, aT, bZ, ai, b0, x, aU, aV, b1, b2 int32
	var b3, aW, g, b4, aX, b5, aY, b6, b7, f, y, aZ, a0, b8, a1, aj int32
	var b9, a2, ca, cb, u, cc, cd, z, A, a3, a4, ak, al, a5, a6, J int32
	var K, h, k, a7, v, a8, a9, ba, bb, bc, bd, am, ce, l, be, cf int32
	var cg, bf, bg, bh, bi, bj, bk, bl, bm, L, bn, bo, B, C, D, E int32
	var an, ao, ap, aq, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var bp, bq, n, o, p, q, r, br, bs, bt, bu, bv, bw, bx, by, i int32
	var ar, ch, bz, Z, as int32
	_ = bI
	bA = m.G0
	d = bA - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto D
	case 1:
		goto E
	default:
		as = 0
	}
p:
	m.G0 = d + 16
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10844(m, l0)
	a = m.M
	as = Z
	goto p
a:
	ar = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ch == ar {
		Z = ar
		goto c
	}
	bz = m.G1
	Fn11034(m)
	a = m.M
	Fn10833(m, bz+37302, i, bz+3421)
	a = m.M
	Z = ar
	goto c
d:
	if p == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if n == 0 {
		i = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		i = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		i = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
	goto a
q:
	bp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bp {
		n = T
		o = U
		p = W
		q = X
		r = Y
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bq
	if bq != 0 {
		n = T
		o = U
		p = W
		q = X
		r = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	n = T
	o = U
	p = W
	q = X
	r = Y
	goto d
i:
	if P == 0 {
		n = N
		o = O
		p = Q
		q = R
		r = S
		goto d
	}
	T = N
	U = O
	V = P
	W = Q
	X = R
	Y = S
	goto q
j:
	aq = 0
	N = aq
	O = an
	P = ao
	Q = aq
	R = aq
	S = ap
	goto i
k:
	j = ab
F:
	if w != 0 {
		goto G
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bP = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bO != bP {
		goto H
	}
	if aA <= j {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bQ+j<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aB < 1073741824 {
		aD = aB
		ae = ac
		goto r
	}
	af = ac
s:
	ag = j + 1
	aL = af
I:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	if H == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	bU = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[181])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aP == 0 {
		goto J
	}
	bW = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, ah, aO)
	a = m.M
	t = bW
K:
	I = 0
	if t != 0 {
		goto L
	}
	an = 121
	ao = b
	ap = I
	goto j
E:
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	if l2 == aa {
		goto M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = bN
	b = az
	w = bM
	goto k
D:
	bC = m.G5
	if l2 == bC {
		goto N
	}
	at = 119
	if l2 == 0 {
		i = at
		goto a
	}
	bD = m.G1
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+38944)
	a = m.M
	i = at
	goto a
N:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = au + 99089
		bG = m.G43
		bH = *(*int32)(unsafe.Add(a, uint32(bG)))
		bI = m.Env.PyErr_Format(m, bH, au+10711, d)
		a = m.M
		i = 120
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bJ = m.G11
	if av == bJ {
		goto O
	}
	bK = m.G13
	if av != bK {
		goto P
	}
O:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		ax = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	ax = 0
Q:
	ab = 0
	b = s
	w = ax
	goto k
P:
	F = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if F == 0 {
		i = 120
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bL)+112))
	if ay != 0 {
		ab = -1
		b = F
		w = ay
		goto k
	}
	G = 0
	T = G
	U = 120
	V = F
	W = G
	X = G
	Y = G
	goto q
M:
	an = 119
	ao = az
	ap = aa
	goto j
R:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
S:
	aT = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[182])))
	ai = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[183])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ai, b0)
	a = m.M
	if x == 0 {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		g = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	g = x
t:
	b4 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[184])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aY == 0 {
		goto U
	}
	b6 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	f = b6
V:
	y = 119
	if f == 0 {
		B = y
		C = e
		D = g
		E = I
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	b8 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[185])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if a2 == 0 {
		goto W
	}
	ca = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, aj, a1)
	a = m.M
	u = ca
X:
	if u != 0 {
		goto Y
	}
	N = f
	O = y
	P = b
	Q = e
	R = 0
	S = I
	goto i
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		Z = aI
		goto c
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	Z = aK
	goto c
G:
	aE = m.T0[w].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if aE != 0 {
		ag = j
		aL = aE
		goto I
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto e
	}
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = Fn10856(m, aF, bS)
	a = m.M
	if bT != 0 {
		goto Z
	}
	an = 120
	ao = b
	ap = 0
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
	af = ae
	goto s
H:
	if aA <= j {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		af = ad
		goto s
	}
	aD = aC
	ae = ad
	goto r
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
J:
	bX = m.Env.PyObject_GetAttr(m, ah, aO)
	a = m.M
	t = bX
	goto K
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bY = m.G5
	if t == bY {
		j = ag
		goto F
	}
	goto R
b:
	N = 0
	O = B
	P = b
	Q = C
	R = D
	S = E
	goto i
x:
	B = 119
	C = e
	D = 0
	E = I
	goto b
T:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aa
	}
	b1 = m.G20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aV, b2)
	a = m.M
	if b3 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aW = Fn10840(m, ai)
	a = m.M
	if aW == 0 {
		goto x
	}
	g = aW
	goto t
U:
	b7 = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	f = b7
	goto V
W:
	cb = m.Env.PyObject_GetAttr(m, aj, a1)
	a = m.M
	u = cb
	goto X
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = m.G32
	if cc == cd {
		goto ab
	}
	J = -2147483647
	K = d + 12
	h = 0
	k = f
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	a7 = 0
	v = Fn10825(m, k, K, J, a7)
	a = m.M
	if h == a7 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	am = 0
	if v != 0 {
		goto ac
	}
	B = y
	C = e
	D = am
	E = 0
	goto b
ab:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a3 + 1
ad:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a4 + 1
ae:
	ak = 2
	al = d + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		J = ak
		K = al
		h = A
		k = z
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		J = ak
		K = al
		h = A
		k = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	J = ak
	K = al
	h = A
	k = z
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	ce = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[186])))
	if l == 0 {
		B = y
		C = e
		D = am
		E = v
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be + 1
af:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[187])))
	bf = m.Env.PyObject_VectorcallMethod(m, cg, d+8, int32(-2147483647), l)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if bf == 0 {
		bm = 0
		B = y
		C = bm
		D = am
		E = bm
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = bf
	goto p
}
func Fn12106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, L, aV, s, N, A, O, B, P, aW, aX, C, Q, D, R int32
	var t, aY, aZ, a0, a1, a2, S, E, F, T, a3, U, V, G, n, o int32
	var a4, a5, a6, a7, W, a8, c, d, X, Y, a9, ba, bb, bc, Z, H int32
	var aa, k, l, ab, bd, be, ac, I, bf, ad, ae, bg, bh, bi, bj, bk int32
	var bl, bm, bn, af, ag, bo, e, h, ah, ai, aj, ak, al, am, bp, bq int32
	var f, an, J, ao, ap, aq, ar, as, at, br, au, av, u, K, aw, g int32
	var ax, ay, p, az, aA, aB, aC, aD, aE, aF, aG, aH, j, aI, i, v int32
	var aJ, aK, w, aL, aM, q, x, bs, bt, bu, y, aN, aO, z, aP, aQ int32
	var aR, r int32
	var bv, bw, bx, aS, aT int64
	var by, bz float64
	_, _ = a0, bu
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bv = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto m
	}
	N = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 17978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29282
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+107279, b)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aR = m.G1
	Fn11890(m, aR+17968, 181, aR+1278)
	a = m.M
	r = 0
g:
	m.G0 = b + 80
	return r
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 17978
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29282
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+107279, b+32)
	a = m.M
	goto e
A:
	q = n + 2
	goto c
B:
	q = n + 3
	goto c
h:
	a8 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[190])))
	if d == X {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G27
	if Y != a9 {
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = ba & 1
o:
	if H == 0 {
		goto E
	}
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		i = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
	i = c
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		r = i
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		r = i
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		r = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = i
	goto g
p:
	S = (2 - l2) & 3
	if S == 0 {
		G = l2
		goto F
	}
	E = l2
	F = b + 72 + l2<<2
	T = S
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a3 == 0 {
		q = E
		goto c
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		E = U
		F = F + 4
		T = V
		goto G
	}
	G = U
F:
	if uint32(l2+1) < 3 {
		goto h
	}
	n = G
	o = b + 72 + G<<2
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a4 == 0 {
		q = n
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a5 != 0 {
		goto I
	}
	q = n + 1
	goto c
x:
	a1 = m.G1
	a2 = Fn12076(m, l3, N, b+56, b+72, l2, s, a1+17978)
	a = m.M
	if a2 < 0 {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aW = m.G1
	aX = Fn12076(m, l3, N, b+56, b+72, l2, s, aW+17978)
	a = m.M
	if aX < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto n
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a6 == 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if a7 == 0 {
		goto B
	}
	W = n + 4
	if W != 2 {
		n = W
		o = o + 16
		goto H
	}
	goto h
a:
	aI = m.G1
	Fn11890(m, aI+17968, j, aI+1278)
	a = m.M
	i = 0
	goto b
E:
	k = 194
	l = m.Env.PyNumber_Invert(m, d)
	a = m.M
	if l == 0 {
		j = k
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G27
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[191])))
	if ab != bd {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I&1 == 0 {
		goto O
	}
	bf = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = bf
d:
	if e == 0 {
		goto q
	}
	h = Fn12107(m, l, e)
	a = m.M
	if h == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	f = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto k
	}
	J = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		ap = J
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if f == 0 {
		j = k
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
R:
	as = Fn12108(m, f, c)
	a = m.M
	if as < 0 {
		goto S
	}
	if as == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
U:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	u = f
	K = br
V:
	if 1073741823 < K {
		g = u
		goto l
	}
	aw = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		g = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
l:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p <= 1073741823 {
		goto W
	}
	i = g
	goto b
D:
	bb = m.G25
	if Y == bb {
		by = *(*float64)(unsafe.Add(a, uint32(d)+8))
		H = base.F64_eq(by, float64(0))
		goto o
	}
	bc = m.Env.PyObject_RichCompare(m, d, X, int32(2))
	a = m.M
	Z = Fn12105(m, bc)
	a = m.M
	if Z < 0 {
		j = 192
		goto a
	}
	H = Z
	goto o
X:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != 0 {
		goto Y
	}
	ag = af
Z:
	bo = m.Env.PyLong_FromLong(m, ag+-1)
	a = m.M
	e = bo
	goto d
N:
	bl = m.G25
	if ab != bl {
		goto aa
	}
	bz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bm = m.Env.PyFloat_FromDouble(m, base.F64_add(bz, float64(-1)))
	a = m.M
	e = bm
	goto d
O:
	ad = I & 2
	ae = int32(uint32(I) >> 3)
	if ae == 1 {
		goto X
	}
	if ae != 2 {
		goto ab
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	aS = bw<<30 | bx
	if ad != 0 {
		goto ac
	}
	aT = aS
ad:
	bg = m.Env.PyLong_FromLongLong(m, aT+-1)
	a = m.M
	e = bg
	goto d
ab:
	bh = m.G27
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	e = bk
	goto d
ac:
	aT = 0 - aS
	goto ad
aa:
	bn = m.Env.PyNumber_Subtract(m, d, ac)
	a = m.M
	e = bn
	goto d
Y:
	ag = 0 - af
	goto Z
u:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	j = k
	goto a
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if e == 0 {
		j = k
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		j = k
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		j = k
		goto a
	}
	aH = e
	goto u
S:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		j = k
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aH = c
		goto u
	}
	j = k
	goto a
T:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(au <= 1073741823) {
		g = c
		goto l
	}
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	u = c
	K = av
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	if p == 1073741823 {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = g
	goto b
}
