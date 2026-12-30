//go:build !arm64 && !amd64

package p109

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p108"
	"unsafe"
)

func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 11831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 99017
	bj = m.G26
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, z+98397, b)
	a = m.M
a:
	a7 = m.G1
	Fn508(m, a7+11815, 416, a7+2099)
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
	c = Fn492(m, u, at, au, av)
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
	bH = m.G11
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
	B = Fn680(m, f, i, aJ)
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
	Fn508(m, a4+11815, 419, a4+2099)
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
	bc = Fn641(m, l3, l1+l2<<2, b+56, G, b+52, l2, E, bb+11831, G)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 11831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 99017
	bd = m.G26
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, x+98397, b+32)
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
	bp = m.G8
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, Z, bq)
	a = m.M
	if br == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aa = Fn509(m, H)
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
	bu = m.G8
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
	ae = Fn509(m, I)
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
		bD = Fn660(m, e, g)
		a = m.M
		k = bD
		goto t
	}
X:
	bE = Fn661(m, e, g)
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
	bO = m.G12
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
	bK = m.G11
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
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bh, b, T, U, f, bi, H, I, V, W, X, bj, Y, bk, h int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, x, bl, bm, bn int32
	var d, bo, ak, bp, al, bq, br, l, am, an, ao, ap, aq, ar, as, at int32
	var au, av, bs, bt, aw, ax, ay, az, y, aA, aB, J, K, bu, aC, c int32
	var L, z, j, n, bv, bw, aD, bx, N, aE, O, aF, aG, P, Q, aH int32
	var aI, by, bz, bA, aJ, aK, aL, aM, aN, aO, e, aP, aQ, aR, bB, aS int32
	var bC, aT, bD, bE, i, R, A, bF, aU, bG, bH, aV, bI, bJ, bK, bL int32
	var S, aW, g, aX, aY, bM, bN, bO, bP, aZ, a0, a1, a2, a3, bQ, a4 int32
	var bR, a5, bS, a6, bT, bU, B, o, p, q, r, s, a7, C, D, t int32
	var u, a8, a9, k, E, ba, bb, bc, bd, F, bV, bW, bX, be, bf, bg int32
	var v int32
	var bY int64
	_, _ = bn, bX
	G = 0
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	T = 1
	if T < l2 {
		goto x
	}
	U = T
y:
	f = m.Env.PyTuple_FromArray(m, l1+4, U+-1)
	a = m.M
	if f == 0 {
		v = G
		goto d
	}
	bi = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto l
	}
	if l2 == 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
z:
	W = 1
	if l2 < W {
		goto B
	}
	X = W
C:
	bj = m.G1
	Y = 0
	bk = Fn1155(m, l3, l1+l2<<2, b+64, 0, b+76, X, H, bj+58764, Y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bk < Y {
		goto D
	}
	if 0 < l2 {
		d = h
		goto g
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto E
	}
	aa = l2
	ab = Z
F:
	if h == 0 {
		goto m
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto F
	}
	ae = ac
E:
	if uint32(l2+6) < 7 {
		d = h
		goto g
	}
	af = ae + -1
G:
	if h == 0 {
		goto m
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto G
	}
	d = h
g:
	bo = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[8])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if al == 0 {
		goto H
	}
	bq = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	l = bq
I:
	am = 170
	if l != 0 {
		goto J
	}
	aA = 0
	aB = am
K:
	J = 0
	o = J
	p = J
	q = J
	r = aA
	s = aB
b:
	Fn975(m, q)
	a = m.M
	Fn975(m, o)
	a = m.M
	Fn975(m, r)
	a = m.M
	a7 = m.G1
	Fn1009(m, a7+58671, s, a7+2354)
	a = m.M
	C = p
	D = 0
n:
	if C == 0 {
		k = D
		goto c
	}
	t = C
	u = D
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		k = u
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		k = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		v = k
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = k
d:
	m.G0 = b + 80
	return v
x:
	U = l2
	goto y
a:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bg = m.G1
	Fn1009(m, bg+58671, 169, bg+2354)
	a = m.M
	v = G
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 58764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 99017
	bV = m.G26
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, F+98397, b+32)
	a = m.M
	goto a
l:
	if l2 < 1 {
		goto L
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	d = w
	goto g
B:
	X = l2
	goto C
D:
	if h == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 58764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 99017
	bl = m.G26
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+98397, b)
	a = m.M
	goto a
H:
	br = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	l = br
	goto I
j:
	j = 0
	n = L
N:
	if z != 0 {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G22
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != bw {
		goto P
	}
	if aD <= n {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bx+n<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if aE < 1073741824 {
		aG = aE
		P = N
		goto p
	}
	Q = N
q:
	e = Q
	aP = n + 1
Q:
	if j == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bB = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[9])))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aT == 0 {
		goto R
	}
	bD = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, aS)
	a = m.M
	i = bD
S:
	R = 173
	A = 0
	if i != 0 {
		goto T
	}
	o = 0
	p = e
	q = c
	r = A
	s = R
	goto b
U:
	K = 0
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if aC == K {
		o = K
		p = K
		q = y
		r = az
		s = ay
		goto b
	}
	c = y
	L = -1
	z = aC
	goto j
J:
	an = 0
	ao = m.Env.PySequence_Contains(m, f, l)
	a = m.M
	if !(an <= ao) {
		ap = 0
		o = ap
		p = ap
		q = l
		r = an
		s = am
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao != 1 {
		goto V
	}
	as = m.G33
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		k = as
		goto c
	}
	au = m.G33
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	k = au
	goto c
V:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = m.G22
	if av == bs {
		goto W
	}
	bt = m.G16
	if av != bt {
		goto X
	}
W:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto Y
	}
	c = d
	L = 0
	z = 0
	goto j
X:
	ay = 172
	az = 0
	y = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if y != 0 {
		goto U
	}
	aA = az
	aB = ay
	goto K
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
	ax = 0
	c = d
	L = ax
	z = ax
	goto j
f:
	o = i
	p = e
	q = c
	r = B
	s = R
	goto b
Z:
	bQ = m.G33
	a4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < a4 {
		goto aa
	}
	bR = m.G33
	*(*int32)(unsafe.Add(a, uint32(bR))) = a4 + 1
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = m.G33
	if a5 <= 1073741823 {
		goto ab
	}
	t = e
	u = bS
	goto h
e:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aM = m.G34
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		C = j
		D = aM
		goto n
	}
	aO = m.G34
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	C = j
	D = aO
	goto n
O:
	aH = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aH != 0 {
		e = aH
		aP = n
		goto Q
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto e
	}
	by = m.G37
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn1033(m, aI, bz)
	a = m.M
	if bA != 0 {
		goto ac
	}
	aJ = 0
	o = aJ
	p = j
	q = c
	r = aJ
	s = 172
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
	Q = P
	goto q
P:
	if aD <= n {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		Q = O
		goto q
	}
	aG = aF
	P = O
	goto p
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
R:
	bE = m.Env.PyObject_GetAttr(m, e, aS)
	a = m.M
	i = bE
	goto S
T:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if aU == 0 {
		goto ad
	}
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+12836)
	a = m.M
	if bH != 0 {
		B = A
		goto f
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, i, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		g = aV
		goto t
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		B = A
		goto f
	}
	bJ = m.G1
	bK = m.G28
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+47128)
	a = m.M
	B = A
	goto f
t:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bM = m.G33
	if g == bM {
		goto v
	}
	bN = m.G34
	if g == bN {
		goto v
	}
	bO = m.G5
	if g != bO {
		goto ae
	}
v:
	bP = m.G33
	a1 = base.B2i32(g == bP)
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if a1 == 0 {
		j = e
		n = aP
		goto N
	}
	goto Z
ad:
	S = 0
	aW = m.Env.PyObject_Call(m, i, f, S)
	a = m.M
	if aW == S {
		B = S
		goto f
	}
	g = aW
	goto t
ae:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aZ <= a0 {
		a1 = a0
		goto af
	}
	o = aZ
	p = e
	q = c
	r = g
	s = R
	goto b
ab:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	bT = m.G33
	if a6 != 0 {
		t = e
		u = bT
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bU = m.G33
	t = e
	u = bU
	goto h
}
func Fn1213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aU, c, aV, H, I, X, J, aW, aX, t, A, aY, aZ, a0, B int32
	var Y, r, Z, f, C, a1, a2, a3, aa, ab, ac, a4, a5, ad, ae, af int32
	var ag, D, a6, ah, K, e, E, h, g, a7, a8, ai, a9, L, aj, N int32
	var ak, O, al, P, am, an, ba, bb, bc, ao, ap, aq, ar, as, at, F int32
	var d, au, av, bd, aw, be, ax, bf, bg, b, Q, u, bh, v, bi, bj int32
	var R, bk, bl, bm, bn, i, bo, bp, bq, br, bs, S, ay, az, aA, bt int32
	var w, bu, bv, T, bw, bx, by, j, bz, bA, bB, bC, bD, U, aB, aC int32
	var bE, x, aD, aE, aF, aG, bF, V, aH, bG, bH, k, l, n, aI, aJ int32
	var o, p, q, aK, aL, aM, aN, aO, aP, y, aQ, s, G, aR, aS, aT int32
	var z int32
	var bI int64
	_, _ = a0, a3
	W = 0
	aU = m.G0
	c = aU - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = W
	aV = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bI
	if l3 == W {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 21671
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 99017
	a1 = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, C+98397, c)
	a = m.M
b:
	aT = m.G1
	Fn1009(m, aT+21432, 363, aT+2354)
	a = m.M
	z = 0
f:
	m.G0 = c + 80
	return z
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if G == 0 {
		z = s
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		z = s
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		z = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	z = s
	goto f
e:
	aQ = m.G1
	Fn1009(m, aQ+21432, y, aQ+2354)
	a = m.M
	s = Z
	goto d
G:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = m.G22
	if ac == a4 {
		goto H
	}
	a5 = m.G16
	if ac != a5 {
		goto I
	}
H:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad <= 1073741823 {
		goto J
	}
	K = 0
	e = r
	E = 0
s:
	h = K
	g = 0
k:
	if E != 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G22
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 != a8 {
		goto L
	}
	if ai <= h {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a9+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if aj < 1073741824 {
		O = L
		al = aj
		goto t
	}
	P = L
u:
	F = h + 1
	d = P
M:
	if g == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bd = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ax == 0 {
		goto N
	}
	bf = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	b = bf
O:
	Q = 0
	u = 366
	if b == Q {
		k = d
		l = u
		n = Q
		goto a
	}
	bh = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[10])))
	bi = m.G5
	if v != bi {
		goto P
	}
	bj = m.G5
	if b != bj {
		goto h
	}
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bF <= V {
		goto Q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
R:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V + 1
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bG+V<<2))) = d
	h = F
	g = d
	goto k
S:
	if t == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	Z = 0
	f = m.Env.PyList_New(m, Z)
	a = m.M
	if f != 0 {
		goto G
	}
	y = 365
	goto e
q:
	if l2 != 1 {
		goto F
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	r = B
	goto o
r:
	J = 0
	aW = m.G1
	aX = Fn1155(m, l3, l1+l2<<2, c+64, J, c+76, l2, H, aW+21671, J)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aX < J {
		goto S
	}
	if l2 != 0 {
		r = t
		goto o
	}
	if t != 0 {
		r = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + 21671
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A + 99017
	aY = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, A+98397, c+32)
	a = m.M
	goto b
E:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	goto r
c:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if o == 0 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if q == 0 {
		y = p
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		y = p
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		y = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = p
	goto e
I:
	af = 365
	ag = 0
	D = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if D != 0 {
		goto V
	}
	o = 0
	p = af
	q = ag
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	ae = 0
	K = ae
	e = r
	E = ae
	goto s
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ah == 0 {
		o = D
		p = af
		q = ag
		goto c
	}
	K = -1
	e = D
	E = ah
	goto s
a:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		o = e
		p = l
		q = n
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		o = e
		p = l
		q = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = e
	p = l
	q = n
	goto c
w:
	k = d
	l = 365
	n = Q
	goto a
W:
	as = 365
	at = 0
	if g != 0 {
		k = g
		l = as
		n = at
		goto a
	}
	o = e
	p = as
	q = at
	goto c
g:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if g != 0 {
		goto X
	}
	s = f
	goto d
K:
	am = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if am != 0 {
		F = h
		d = am
		goto M
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto g
	}
	ba = m.G37
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = Fn1033(m, an, bb)
	a = m.M
	if bc == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
	P = O
	goto u
L:
	if ai <= h {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		P = N
		goto u
	}
	O = N
	al = ak
	goto t
X:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(aq <= 1073741823) {
		s = f
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		s = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = f
	goto d
N:
	bg = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	b = bg
	goto O
y:
	if aA != 0 {
		goto m
	}
	bt = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[11])))
	bu = m.G5
	if w != bu {
		goto Y
	}
	bv = m.G5
	if b != bv {
		goto i
	}
	x = 1
j:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
z:
	if x == 0 {
		h = F
		g = d
		goto k
	}
	goto n
h:
	i = m.Env.PyObject_RichCompare(m, b, v, int32(2))
	a = m.M
	if i != 0 {
		goto Z
	}
	k = d
	l = u
	n = b
	goto a
P:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = m.G12
	if R == bk {
		goto h
	}
	bl = m.G11
	if R != bl {
		goto aa
	}
	if b == v {
		goto m
	}
	goto h
aa:
	bm = m.G15
	if R != bm {
		goto h
	}
	if b == v {
		goto m
	}
	bn = m.Env.PyUnicode_Equal(m, b, v)
	a = m.M
	aA = base.B2i32(bn != 0)
	goto y
Z:
	bo = m.G33
	if i == bo {
		goto A
	}
	bp = m.G34
	if i == bp {
		goto A
	}
	bq = m.G5
	if i != bq {
		goto ab
	}
A:
	br = m.G33
	S = base.B2i32(i == br)
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if 0 <= S {
		aA = S
		goto y
	}
	k = d
	l = u
	n = b
	goto a
ab:
	bs = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	S = bs
	goto ac
ad:
	bE = m.Env.PyUnicode_Equal(m, b, w)
	a = m.M
	x = base.B2i32(bE != 0)
	goto j
i:
	j = m.Env.PyObject_RichCompare(m, b, w, int32(2))
	a = m.M
	if j != 0 {
		goto ae
	}
	k = d
	l = u
	n = b
	goto a
Y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = m.G12
	if T == bw {
		goto i
	}
	bx = m.G11
	if T != bx {
		goto af
	}
	if b != w {
		goto i
	}
	x = 1
	goto j
af:
	by = m.G15
	if T != by {
		goto i
	}
	if b != w {
		goto ad
	}
	x = 1
	goto j
ae:
	bz = m.G33
	if j == bz {
		goto C
	}
	bA = m.G34
	if j == bA {
		goto C
	}
	bB = m.G5
	if j != bB {
		goto ag
	}
C:
	bC = m.G33
	U = base.B2i32(j == bC)
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if 0 <= U {
		x = U
		goto j
	}
	k = d
	l = u
	n = b
	goto a
ag:
	bD = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	U = bD
	goto ah
Q:
	bH = m.Env.PyList_Append(m, f, d)
	a = m.M
	if bH == 0 {
		h = F
		g = d
		goto k
	}
	goto w
	goto w
}
func Fn2240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aP, b, aQ, u, v, C, aR, aS, i, l, aT, aU, aV, n, D int32
	var c, aW, E, aX, F, aY, o, aZ, a0, a1, G, H, a2, d, I, J int32
	var K, a3, a4, p, L, w, N, O, P, Q, R, S, a5, T, a6, U int32
	var a7, a8, e, V, W, a9, ba, j, X, x, Y, Z, aa, bb, bc, q int32
	var ab, ac, ad, ae, af, ag, bd, ah, be, ai, bf, bg, f, aj, ak, al int32
	var bh, bi, r, am, y, an, ao, ap, aq, ar, bj, as, bk, at, bl, bm int32
	var g, au, av, aw, bn, bo, s, ax, z, ay, az, aA, aB, aC, bp, aD int32
	var bq, aE, br, bs, bt, bu, aF, aG, aH, aI, A, aJ, aK, h, aL, k int32
	var aM, aN, aO, t int32
	var bv int64
	_, _ = aV, a1
	B = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	aQ = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == B {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, o+98397, b)
	a = m.M
b:
	aO = m.G1
	Fn2141(m, aO+57540, 71, aO+2327)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
k:
	I = 73
	if d == 0 {
		h = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
v:
	K = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, a4, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto e
	}
	w = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		O = w
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto e
	}
	O = N
w:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if p == 0 {
		h = I
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
x:
	a5 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[13])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if U == 0 {
		goto y
	}
	a7 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = a7
z:
	if e == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
A:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	j = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	x = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		Z = x
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
B:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if q != 0 {
		goto C
	}
	h = 74
a:
	aL = m.G1
	Fn2141(m, aL+57540, h, aL+2327)
	a = m.M
	k = 0
p:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		t = k
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = k
	goto d
D:
	a2 = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	d = a2
	goto k
E:
	if i == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
c:
	aW = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[13])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if F == 0 {
		goto D
	}
	aY = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	d = aY
	goto k
i:
	if l2 != 1 {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		c = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	c = n
	goto c
j:
	aR = m.G1
	aS = Fn2227(m, l3, l1+l2<<2, b+56, b+52, l2, u, aR+57573)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS < 0 {
		goto E
	}
	if l2 != 0 {
		c = i
		goto c
	}
	if i != 0 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 57573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	aT = m.G26
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, l+98397, b+32)
	a = m.M
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
y:
	a8 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = a8
	goto z
m:
	A = 74
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		h = A
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		h = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
	goto a
C:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bd = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[13])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ai == 0 {
		goto G
	}
	bf = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bf
H:
	aj = 75
	if f == 0 {
		h = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
I:
	al = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	r = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto g
	}
	y = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		ao = y
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto g
	}
	ao = an
J:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if r == 0 {
		h = aj
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bj = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[13])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if at == 0 {
		goto K
	}
	bl = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	g = bl
L:
	au = 76
	if g == 0 {
		h = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = av + 1
M:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	s = m.Env.PyObject_VectorcallMethod(m, bo, b+56, int32(-2147483647), aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto h
	}
	z = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		az = z
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto h
	}
	az = ay
N:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if s == 0 {
		h = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bp = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[19])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if aE == 0 {
		goto O
	}
	br = m.G33
	bs = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, br)
	a = m.M
	aF = bs
P:
	if 0 <= aF {
		goto Q
	}
	h = 77
	goto a
G:
	bg = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = bg
	goto H
K:
	bm = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	g = bm
	goto L
O:
	bt = m.G33
	bu = m.Env.PyObject_SetAttr(m, c, aD, bt)
	a = m.M
	aF = bu
	goto P
Q:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		k = aG
		goto p
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	k = aI
	goto p
}
func Fn2432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aS
	bW = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 6133
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 26280
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+98397, c)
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
	Fn2297(m, aQ+6113, 313, aQ+2516)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 6133
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 26280
	bT = m.G26
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, w+98397, c+32)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[22])))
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
	a7 = m.G33
	if d == a7 {
		goto t
	}
	a8 = m.G34
	if d == a8 {
		goto t
	}
	a9 = m.G5
	if d != a9 {
		goto D
	}
t:
	ba = m.G33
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
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[23])))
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
	bR = m.G34
	bS = m.G33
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
	aZ = Fn2386(m, l3, O, c+56, c+72, l2, t, aY+6133)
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
	aU = Fn2386(m, l3, O, c+56, c+72, l2, t, aT+6133)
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
	Fn2297(m, aH+6113, 316, aH+2516)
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
	be = m.G15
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
	bt = m.G15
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
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[24])))
	ao = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[25])))
	e = base.B2i32(bq == ao) | base.B2i32(ao == br)
	goto a
o:
	bp = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[24])))
	if b != am {
		goto Z
	}
	e = 1
	goto a
T:
	bo = m.Env.PyObject_RichCompare(m, b, ag, int32(2))
	a = m.M
	I = Fn2398(m, bo)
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
	au = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[25])))
	if b == au {
		e = 1
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = m.G15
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
	K = Fn2398(m, bD)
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
	aB = Fn2398(m, bQ)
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
func Fn2614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bO = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 26280
	bb = m.G26
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, D+98397, b)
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
	Fn2491(m, a6+82622, 145, a6+843)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 26280
	bL = m.G26
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, H+98397, b+32)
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
	bl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[28])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[29])))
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
	Fn2468(m, v)
	a = m.M
	Fn2468(m, x)
	a = m.M
	Fn2468(m, w)
	a = m.M
	Fn2468(m, y)
	a = m.M
	aW = m.G1
	Fn2491(m, aW+82622, z, aW+843)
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
	bf = Fn2580(m, l3, ad, b+56, Q, b+72, l2, C, be+82867, Q)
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
	ba = Fn2580(m, l3, ad, b+56, N, b+72, l2, C, a9+82867, N)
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
	bn = m.G8
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ap, bo)
	a = m.M
	if bp == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aq = Fn2498(m, U)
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
	E = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[30])))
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
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[31])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[31])))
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
	c = Fn2600(m, g, n)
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
	bz = m.G33
	if c == bz {
		goto u
	}
	bA = m.G34
	if c == bA {
		goto u
	}
	bB = m.G5
	if c != bB {
		goto W
	}
u:
	bC = m.G33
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
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[32])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[32])))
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
	i = Fn2600(m, h, p)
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
func Fn2947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bc, b, bd, L, N, ae, O, be, bf, g, A, bg, bh, bi, B int32
	var af, h, bj, bk, n, s, C, bl, bm, bn, ag, ah, ai, D, aj, bo int32
	var P, bp, t, ak, al, bq, br, bs, am, d, bt, an, bu, ao, bv, bw int32
	var c, ap, aq, ar, u, bx, by, Q, R, as, at, au, av, aw, o, v int32
	var ax, S, ay, az, aA, aB, aC, aD, T, w, aE, bz, U, bA, x, aF int32
	var aG, bB, bC, bD, aH, e, bE, aI, bF, aJ, bG, bH, f, V, aK, aL int32
	var bI, bJ, W, X, aM, aN, aO, aP, y, p, aQ, aR, aS, aT, aU, aV int32
	var aW, E, Y, Z, aa, ab, ac, aX, aY, aZ, F, G, H, I, J, a0 int32
	var a1, i, j, k, l, a2, a3, a4, a5, a6, a7, q, a8, r, K, a9 int32
	var ba, bb, z int32
	var bK int64
	_, _ = bi, bn
	ad = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bd = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == ad {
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
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 53667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 99017
	bl = m.G26
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+98397, b)
	a = m.M
a:
	bb = m.G1
	Fn2814(m, bb+53653, 99, bb+3024)
	a = m.M
	z = 0
c:
	m.G0 = b + 64
	return z
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		z = r
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		z = r
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		z = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = r
	goto c
b:
	a8 = m.G1
	Fn2814(m, a8+53653, q, a8+3024)
	a = m.M
	r = 0
	goto f
d:
	if k == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if i == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if l == 0 {
		q = j
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		q = j
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		q = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = j
	goto b
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		i = F
		j = H
		k = I
		l = J
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		i = F
		j = H
		k = I
		l = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = F
	j = H
	k = I
	l = J
	goto d
q:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aZ = 105
	if D == 0 {
		i = aa
		j = aZ
		k = ab
		l = ac
		goto d
	}
	F = aa
	G = D
	H = aZ
	I = ab
	J = ac
	goto p
i:
	aa = Y
	ab = 0
	ac = Z
	goto q
e:
	Y = 0
	Z = E
	goto i
D:
	aE = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[35])))
	bA = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, U, bA)
	a = m.M
	if x == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	e = x
s:
	bE = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[36])))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aJ == 0 {
		goto F
	}
	bG = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	f = bG
G:
	if f != 0 {
		goto H
	}
	V = 0
	F = V
	G = e
	H = 107
	I = V
	J = V
	goto p
I:
	ai = 0
	D = Fn2930(m, h, 1, ai)
	a = m.M
	if D == ai {
		E = n
		goto e
	}
	aj = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[35])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if t == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		d = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
	d = t
t:
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[36])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ao == 0 {
		goto K
	}
	bv = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	c = bv
L:
	if c == 0 {
		Y = d
		Z = n
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ar = 0
	u = Fn2930(m, h, 2, ar)
	a = m.M
	if u != 0 {
		goto M
	}
	Y = ar
	Z = c
	goto i
N:
	if g == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+87)))
	if bk&4 == 0 {
		goto D
	}
	n = 0
	s = Fn2930(m, h, n, n)
	a = m.M
	if s != 0 {
		goto I
	}
	q = 105
	goto b
n:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	h = B
	goto j
o:
	O = 0
	be = m.G1
	bf = Fn2916(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, be+53667, O)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < O {
		goto N
	}
	if l2 != 0 {
		h = g
		goto j
	}
	if g != 0 {
		h = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 53667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 99017
	bg = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+98397, b+32)
	a = m.M
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto o
J:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bq = m.G8
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, al, br)
	a = m.M
	if bs == 0 {
		E = n
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn2817(m, P)
	a = m.M
	if am == 0 {
		E = n
		goto e
	}
	d = am
	goto t
K:
	bw = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	c = bw
	goto L
M:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G32
	if bx == by {
		goto R
	}
	aw = b + 60
	o = 0
	v = c
	ax = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	S = Fn2806(m, v, aw, ax)
	a = m.M
	if o == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	T = 0
	if S == T {
		E = T
		goto e
	}
	w = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if w != 0 {
		goto T
	}
	aa = 0
	ab = S
	ac = T
	goto q
R:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
U:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
V:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aw = b + 56
	o = R
	v = Q
	ax = 2
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	r = w
	goto f
l:
	q = 107
	goto b
E:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto W
	}
	bB = m.G8
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aG, bC)
	a = m.M
	if bD == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aH = Fn2817(m, U)
	a = m.M
	if aH == 0 {
		goto l
	}
	e = aH
	goto s
F:
	bH = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	f = bH
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = m.G32
	if bI == bJ {
		goto X
	}
	y = f
	p = 0
	aQ = b + 60
	aR = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aS = Fn2806(m, y, aQ, aR)
	a = m.M
	if p == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if aS != 0 {
		r = aS
		goto f
	}
	goto l
X:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aM + 1
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aN {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	y = W
	p = X
	aQ = b + 56
	aR = 2
	goto Y
}
func Fn3008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, K, aV, z, A, L, B, N, C, aW, aX, O, aY, P, aZ int32
	var Q, D, a0, s, a1, a2, a3, t, R, S, u, T, E, F, U, a4 int32
	var V, a5, W, g, j, a6, a7, X, k, Y, Z, a8, a9, h, aa, ab int32
	var l, ba, ac, ad, ae, bb, bc, bd, v, af, ag, ah, ai, aj, be, G int32
	var bf, o, ak, al, bg, bh, bi, am, an, c, bj, ao, bk, ap, bl, bm int32
	var e, w, aq, bn, bo, H, I, ar, as, at, au, p, n, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, bp, bq, aE, aF, J, aG, aH, aI, q int32
	var aJ, aK, aL, i, aM, aN, aO, aP, f, x, aQ, aR, y, aS, aT, r int32
	var br int64
	_, _, _ = a3, ba, bd
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	br = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto g
	}
	if z == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 708
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	ac = l + 7019
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 1 {
		goto C
	}
	ad = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	if l2 < 1 {
		goto E
	}
	ae = l + 26280
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	bb = m.G26
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, l+98397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ah = m.G1
	Fn2814(m, ah+686, 866, ah+3024)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = f
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		r = f
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = f
	goto d
e:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		f = i
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		f = i
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = i
	goto a
q:
	i = 0
	goto e
G:
	if 1073741823 < w {
		goto r
	}
	aK = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aL = m.G1
	Fn2814(m, aL+686, 877, aL+3024)
	a = m.M
	goto q
b:
	aJ = m.G1
	Fn2814(m, aJ+686, q, aJ+3024)
	a = m.M
	goto q
j:
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[42])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ap == 0 {
		goto H
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = bl
I:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto G
	}
	if 1073741823 < w {
		goto s
	}
	aq = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G32
	if bn == bo {
		goto J
	}
	p = e
	n = 0
	av = X
	aw = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	d = Fn2806(m, p, av, aw)
	a = m.M
	if n == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aB = 877
	if d == 0 {
		q = aB
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
L:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aE = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483647), aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto l
	}
	J = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		aH = J
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG
M:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if aE != 0 {
		i = aE
		goto e
	}
	q = aB
	goto b
N:
	an = m.G1
	Fn2814(m, an+686, 872, an+3024)
	a = m.M
	f = 0
	goto a
O:
	if h != k {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		i = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	i = g
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[39])))
	X = b + 68
	k = Fn2806(m, a7, X, -2147483648)
	a = m.M
	if k == 0 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	h = m.Env.PyObject_VectorcallMethod(m, a9, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto u
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if h != 0 {
		goto O
	}
	q = 873
	goto b
m:
	switch l2 + -1 {
	case 0:
		E = 0
		goto v
	case 1:
		goto R
	default:
		goto z
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
n:
	C = 0
	aW = m.G1
	aX = Fn2916(m, l3, l1+l2<<2, b+64, C, b+56, l2, z, aW+708, C)
	a = m.M
	if aX < C {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O != 0 {
		D = O
		goto S
	}
	aY = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < P {
		goto T
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P + 1
T:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	D = Q
S:
	if l2 != 0 {
		g = D
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 != 0 {
		g = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 99017
	a1 = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+98397, b+32)
	a = m.M
	goto g
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto o
v:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	if E != 0 {
		g = E
		goto f
	}
	a4 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < V {
		goto X
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = V + 1
X:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	g = W
	goto f
R:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto v
A:
	ac = l + 7679
	goto B
C:
	ad = 1
	goto D
E:
	ae = l + 99017
	goto F
P:
	aj = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[35])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, be, G, bf)
	a = m.M
	if o == 0 {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	c = o
	goto j
Z:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto w
	}
	bg = m.G8
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, al, bh)
	a = m.M
	if bi != 0 {
		goto aa
	}
	q = 877
	goto b
w:
	am = Fn2817(m, G)
	a = m.M
	if am != 0 {
		c = am
		goto j
	}
	q = 877
	goto b
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
H:
	bm = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = bm
	goto I
J:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	p = H
	n = I
	av = b + 64
	aw = 2
	goto K
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, X, a3, F, G, Y, H, Z, I, a4, a5, aa, a6, ab, a7 int32
	var ac, J, a8, t, a9, ba, bb, u, ad, ae, v, af, K, L, ag, bc int32
	var ah, bd, ai, w, n, N, d, aj, O, be, bf, e, ak, al, o, bg int32
	var am, an, ao, bh, bi, bj, x, ap, aq, ar, as, bk, bl, at, au, av int32
	var y, bm, aw, bn, z, P, A, B, ax, C, c, p, j, f, bo, bp int32
	var ay, bq, Q, az, R, aA, S, aB, T, aC, aD, br, bs, bt, aE, aF int32
	var aG, aH, U, V, g, aI, aJ, aK, bu, bv, l, aL, aM, bw, W, bx int32
	var by, aN, aO, q, r, aP, aQ, h, i, aR, aS, aT, aU, aV, aW, aX int32
	var k, D, aY, aZ, E, a0, a1, s int32
	var bz int64
	_, _, _ = bb, bg, bj
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bz = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	if l3 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto h
	}
	if F == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 15922
	bg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	am = o + 7019
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto G
	}
	an = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto I
	}
	ao = o + 26280
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bh = m.G26
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, o+98397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	ar = m.G1
	Fn2814(m, ar+15900, 955, ar+3024)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		s = k
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		s = k
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		s = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = k
	goto e
c:
	aX = m.G1
	Fn2814(m, aX+15900, 971, aX+3024)
	a = m.M
	k = N
	goto b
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
	if i == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
K:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = m.G22
	if as == bk {
		goto L
	}
	bl = m.G16
	if as != bl {
		goto M
	}
L:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at <= 1073741823 {
		goto N
	}
	C = 0
	c = e
	p = 0
l:
	j = C
	f = 0
r:
	if p != 0 {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo != bp {
		goto P
	}
	if ay <= j {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bq+j<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if az < 1073741824 {
		S = Q
		aB = az
		goto s
	}
	T = Q
t:
	V = j + 1
	g = T
Q:
	if f == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l != 0 {
		goto S
	}
	q = g
	r = 0
v:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		h = c
		i = r
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		h = c
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = c
	i = r
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = 0
	d = m.Env.PyList_New(m, N)
	a = m.M
	if d == N {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
T:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	e = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), O)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if e != 0 {
		goto K
	}
	h = 0
	i = O
	goto a
n:
	switch l2 + -1 {
	case 0:
		K = 0
		goto x
	case 1:
		goto U
	default:
		goto D
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
o:
	I = 0
	a4 = m.G1
	a5 = Fn2916(m, l3, l1+l2<<2, b+56, I, b+72, l2, F, a4+15922, I)
	a = m.M
	if a5 < I {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa != 0 {
		J = aa
		goto V
	}
	a6 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ab {
		goto W
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = ab + 1
W:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	J = ac
V:
	if l2 != 0 {
		w = J
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 != 0 {
		w = J
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 15922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 99017
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+98397, b+32)
	a = m.M
	goto h
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto o
C:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if K != 0 {
		w = K
		goto g
	}
	bc = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ah {
		goto aa
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ah + 1
aa:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	w = ai
	goto g
U:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	K = v
	goto x
E:
	am = o + 7679
	goto F
G:
	an = 1
	goto H
I:
	ao = o + 99017
	goto J
y:
	if 1073741823 < P {
		C = z
		c = A
		p = B
		goto l
	}
	ax = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		C = z
		c = A
		p = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = z
	c = A
	p = B
	goto l
M:
	y = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if y != 0 {
		goto ac
	}
	h = 0
	i = e
	goto a
N:
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = 0
	z = av
	P = au
	A = e
	B = av
	goto y
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+112))
	if aw == 0 {
		h = y
		i = e
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	z = -1
	P = bn
	A = y
	B = aw
	goto y
z:
	q = g
	r = l
	goto v
ad:
	U = 0
	if f == U {
		h = c
		i = U
		goto a
	}
	q = f
	r = U
	goto v
f:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if f != 0 {
		goto ae
	}
	k = d
	goto b
O:
	aC = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aC != 0 {
		V = j
		g = aC
		goto Q
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto f
	}
	br = m.G37
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = Fn2838(m, aD, bs)
	a = m.M
	if bt == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(S))) = aB + 1
	T = S
	goto t
P:
	if ay <= j {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aA {
		T = R
		goto t
	}
	S = R
	aB = aA
	goto s
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(aG <= 1073741823) {
		k = d
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = d
	goto b
S:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(bw <= W) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = W + 1
		bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(bx+W<<2))) = l
		j = V
		f = g
		goto r
	}
	by = m.Env.PyList_Append(m, d, l)
	a = m.M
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
	if by == 0 {
		j = V
		f = g
		goto r
	}
	goto z
	goto z
}
func Fn3029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, a7, b, e, U, V, i, W, X, Y, a8, J, K, Z, aa, ab int32
	var a9, ba, ac, bb, ad, bc, ae, B, af, L, N, ag, bd, ah, ai, O int32
	var u, v, be, bf, bg, bh, aj, P, ak, bi, al, bj, am, q, w, an int32
	var bk, bl, ao, bm, ap, bn, C, bo, bp, bq, br, h, bs, aq, Q, bt int32
	var ar, bu, as, bv, bw, z, bx, at, au, by, av, bz, aw, bA, c, bB int32
	var ax, bC, ay, bD, bE, d, j, r, az, f, aA, aB, g, bF, aC, bG int32
	var bH, aD, bI, bJ, bK, bL, aE, D, aF, aG, aH, aI, aJ, aK, R, S int32
	var T, aL, k, l, n, o, p, aM, x, y, aN, aO, E, aP, aQ, F int32
	var aR, aS, aT, aU, aV, aW, aX, A, G, bM, bN, bO, H, aY, aZ, I int32
	var a0, a1, a2, a3, a4, a5, a6, s int32
	var bP int64
	_, _ = bq, bO
	t = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == t {
		s = t
		goto b
	}
	U = 1
	if U < l2 {
		goto y
	}
	V = U
z:
	i = m.Env.PyTuple_FromArray(m, l1+4, V+-1)
	a = m.M
	if i != 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		s = t
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X == 0 {
		aX = t
		goto m
	}
	s = t
b:
	m.G0 = b + 80
	return s
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a6 = m.G1
	Fn2814(m, a6+8994, 1137, a6+3024)
	a = m.M
	s = t
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 9065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 99017
	bM = m.G26
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, G+98397, b+32)
	a = m.M
	goto i
B:
	A = v + 2
	goto d
C:
	A = v + 3
	goto d
m:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = aX
	goto b
A:
	Y = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bP = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto i
	}
	if J == 0 {
		goto p
	}
	if l2 == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
D:
	aa = 1
	if l2 < aa {
		goto F
	}
	ab = aa
G:
	a9 = m.G1
	ba = Fn2916(m, l3, l1+l2<<2, b+56, e, b+72, ab, J, a9+9065, 1)
	a = m.M
	if ba < 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		B = ac
		goto H
	}
	bb = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ad {
		goto I
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ad + 1
I:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	B = ae
H:
	if 0 < l2 {
		q = B
		goto e
	}
	af = (1 - l2) & 3
	if af == 0 {
		O = l2
		goto J
	}
	L = l2
	N = b + 72 + l2<<2
	ag = af
K:
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if bd == 0 {
		A = L
		goto d
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto K
	}
	O = ah
J:
	if uint32(l2+2) < 3 {
		q = B
		goto e
	}
	u = b + 72 + O<<2
	v = O
L:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if be == 0 {
		A = v
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bf != 0 {
		goto M
	}
	A = v + 1
	goto d
y:
	V = l2
	goto z
f:
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		s = y
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		s = y
		goto b
	}
	aX = y
	goto m
a:
	Fn2790(m, l)
	a = m.M
	Fn2790(m, n)
	a = m.M
	Fn2790(m, o)
	a = m.M
	aM = m.G1
	Fn2814(m, aM+8994, p, aM+3024)
	a = m.M
	x = k
	y = 0
	goto f
l:
	aL = 0
	k = R
	l = aL
	n = S
	o = aL
	p = T
	goto a
g:
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[48])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto N
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	d = bD
O:
	j = 1140
	if d != 0 {
		goto P
	}
	R = c
	S = 0
	T = j
	goto l
s:
	bs = m.G5
	aq = 1139
	Q = 0
	if h == Q {
		R = bs
		S = Q
		T = aq
		goto l
	}
	bt = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[49])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if as == 0 {
		goto Q
	}
	bv = m.T0[as].(func(*base.Module, int32, int32) int32)(m, h, ar)
	a = m.M
	z = bv
R:
	bx = m.G5
	if z != 0 {
		goto S
	}
	k = bx
	l = h
	n = Q
	o = 0
	p = aq
	goto a
T:
	br = m.Env.PyObject_GetAttr(m, w, ao)
	a = m.M
	h = br
	goto s
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 9065
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 99017
	bo = m.G26
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, C+98397, b)
	a = m.M
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
V:
	bk = m.G5
	if q != bk {
		c = q
		goto g
	}
	bl = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[50])))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ap == 0 {
		goto T
	}
	bn = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, w, ao)
	a = m.M
	h = bn
	goto s
p:
	if l2 < 1 {
		goto U
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bi = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < al {
		goto X
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = al + 1
X:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	q = am
	goto e
F:
	ab = l2
	goto G
M:
	bg = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bh == 0 {
		goto C
	}
	aj = v + 4
	if aj != 1 {
		u = u + 16
		v = aj
		goto L
	}
	q = B
	goto e
Q:
	bw = m.Env.PyObject_GetAttr(m, h, ar)
	a = m.M
	z = bw
	goto R
S:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	by = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < av {
		c = z
		goto g
	}
	bz = m.G5
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = aw
	if aw != 0 {
		c = z
		goto g
	}
	bA = m.G5
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	c = z
	goto g
N:
	bE = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	d = bE
	goto O
P:
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r == 0 {
		R = c
		S = d
		T = j
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = w
	f = m.Env.PyNumber_Add(m, r, i)
	a = m.M
	if f == 0 {
		k = c
		l = r
		n = d
		o = 0
		p = j
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		k = c
		l = 0
		n = d
		o = f
		p = j
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if aC == 0 {
		goto Z
	}
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+12836)
	a = m.M
	if bH != 0 {
		k = c
		l = g
		n = d
		o = f
		p = j
		goto a
	}
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		D = aD
		goto v
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		k = c
		l = g
		n = d
		o = f
		p = j
		goto a
	}
	bJ = m.G1
	bK = m.G28
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+47128)
	a = m.M
	k = c
	l = g
	n = d
	o = f
	p = j
	goto a
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		x = c
		y = D
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		x = c
		y = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = c
	y = D
	goto f
Z:
	aE = m.Env.PyObject_Call(m, d, f, g)
	a = m.M
	if aE == 0 {
		k = c
		l = g
		n = d
		o = f
		p = j
		goto a
	}
	D = aE
	goto v
}
func Fn4089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4004(m, aZ+48532, 41, aZ+3083)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 48567
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 26280
	bw = m.G26
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, A+98397, b+32)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bz = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[52])))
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
	a3 = Fn4090(m, l3, l1+l2<<2, b+64, d, b+56, W, D, a2+48567, 1)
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
	m.Env.PyErr_SetString(m, be, bc+46945)
	a = m.M
d:
	aH = m.G1
	Fn4004(m, aH+48532, 62, aH+3083)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 48567
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 26280
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+98397, b)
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
	w = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[53])))
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[55])))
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
	bq = m.Env.Py_EnterRecursiveCall(m, bp+12836)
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
	bt = m.G28
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.Env.PyErr_SetString(m, bu, bs+47128)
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
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a3, b, a4, F, G, T, a5, a6, o, y, a7, a8, a9, z, U int32
	var A, V, ba, H, bb, r, W, B, bc, bd, be, X, Y, Z, bf, bg int32
	var bh, aa, k, bi, bj, I, J, ab, ac, ad, ae, p, af, s, ag, ah int32
	var c, ai, aj, ak, al, K, bk, am, bl, L, bm, t, an, ao, bn, bo int32
	var bp, ap, n, C, aq, D, ar, as, bq, N, br, u, at, au, bs, bt int32
	var bu, av, l, bv, bw, O, P, aw, ax, ay, az, v, aA, q, aB, aC int32
	var d, aD, aE, aF, aG, bx, by, bz, bA, aH, aI, aJ, aK, aL, Q, aM int32
	var aN, aO, aP, aQ, bB, R, bC, w, aR, aS, bD, bE, bF, aT, aU, e int32
	var f, g, aV, h, i, j, aW, aX, aY, aZ, E, a0, a1, a2, x int32
	var bG int64
	_, _ = a9, be
	S = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	a4 = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	if l3 == S {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 58811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 99017
	bc = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, B+98397, b)
	a = m.M
c:
	a2 = m.G1
	Fn4607(m, a2+58784, 329, a2+1913)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
b:
	if i == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if j == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		x = h
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		x = h
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = h
	goto d
a:
	aV = m.G1
	Fn4607(m, aV+58784, g, aV+1913)
	a = m.M
	h = 0
	i = e
	j = f
	goto b
n:
	aU = 0
	e = aU
	f = aU
	g = 330
	goto a
g:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = m.G32
	if bi == bj {
		goto B
	}
	p = 0
	af = b + 60
	s = k
	ag = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	ah = 0
	c = Fn4603(m, s, af, ag, ah)
	a = m.M
	if p == ah {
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
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	K = 0
	if c != 0 {
		goto D
	}
	e = 0
	f = K
	g = 330
	goto a
E:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto F
	}
	bf = m.G8
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, Z, bg)
	a = m.M
	if bh == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	aa = Fn4614(m, H)
	a = m.M
	if aa == 0 {
		goto n
	}
	k = aa
	goto g
G:
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
i:
	V = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[57])))
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[58])))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ba, H, bb)
	a = m.M
	if r == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		k = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 1
	k = r
	goto g
l:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	A = z
	goto i
m:
	a5 = m.G1
	a6 = Fn4873(m, l3, l1+l2<<2, b+56, b+52, l2, F, a5+58811)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto G
	}
	if l2 != 0 {
		A = o
		goto i
	}
	if o != 0 {
		A = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 58811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 99017
	a7 = m.G26
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, y+98397, b+32)
	a = m.M
	goto c
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto m
B:
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
K:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	p = J
	af = b + 56
	s = I
	ag = 2
	goto C
D:
	bk = m.G5
	if c == bk {
		goto q
	}
	am = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[57])))
	L = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[59])))
	bm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bl, L, bm)
	a = m.M
	if t == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		n = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	n = t
r:
	C = 0
	aq = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if aq < C {
		goto M
	}
	if 1073741823 < D {
		goto s
	}
	ar = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if aq != 1 {
		goto q
	}
	as = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[57])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if u == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		l = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	l = u
t:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = m.G32
	if bv == bw {
		goto O
	}
	v = l
	aA = b + 60
	q = 0
	aB = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aC = 0
	d = Fn4603(m, v, aA, aB, aC)
	a = m.M
	if q == aC {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if d == 0 {
		goto k
	}
	bx = m.G33
	if d == bx {
		goto v
	}
	by = m.G34
	if d == by {
		goto v
	}
	bz = m.G5
	if d != bz {
		goto Q
	}
v:
	bA = m.G33
	aN = base.B2i32(d == bA)
R:
	if aN == 0 {
		goto S
	}
	aO = 0
	aP = Fn4912(m, d, aO, aO)
	a = m.M
	if aP != 0 {
		h = aP
		i = c
		j = d
		goto b
	}
	e = c
	f = d
	g = 334
	goto a
k:
	e = c
	f = 0
	g = 332
	goto a
M:
	Q = 331
	if 1073741823 < D {
		e = c
		f = C
		g = Q
		goto a
	}
	aM = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		e = c
		f = C
		g = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = c
	f = C
	g = Q
	goto a
q:
	aI = 0
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		h = aJ
		i = c
		j = aI
		goto b
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	h = aL
	i = c
	j = aI
	goto b
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto w
	}
	bn = m.G8
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ao, bo)
	a = m.M
	if bp != 0 {
		goto T
	}
	e = c
	f = K
	g = 331
	goto a
w:
	ap = Fn4614(m, L)
	a = m.M
	if ap != 0 {
		n = ap
		goto r
	}
	e = c
	f = K
	g = 331
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
N:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto U
	}
	bs = m.G8
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, au, bt)
	a = m.M
	if bu == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	av = Fn4614(m, N)
	a = m.M
	if av == 0 {
		goto k
	}
	l = av
	goto t
O:
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
V:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ax {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
W:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	v = O
	aA = b + 56
	q = P
	aB = 2
	goto P
Q:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aH {
		aN = aH
		goto R
	}
	e = c
	f = d
	g = 333
	goto a
S:
	aQ = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[57])))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[61])))
	bC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bB, R, bC)
	a = m.M
	if w == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		h = w
		i = c
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
	h = w
	i = c
	j = d
	goto b
X:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto y
	}
	bD = m.G8
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aS, bE)
	a = m.M
	if bF != 0 {
		goto Y
	}
	e = c
	f = d
	g = 335
	goto a
y:
	aT = Fn4614(m, R)
	a = m.M
	if aT != 0 {
		h = aT
		i = c
		j = d
		goto b
	}
	e = c
	f = d
	g = 335
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
}
func Fn6394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aX, b, aY, H, I, X, aZ, a0, p, x, a1, a2, a3, y, Y int32
	var l, a4, Z, a5, aa, a6, z, a7, a8, a9, ab, ac, ba, g, bb, bc int32
	var bd, be, ad, ae, af, ag, ah, d, bf, ai, bg, aj, bh, bi, f, q int32
	var J, bj, ak, al, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, A int32
	var bv, B, K, am, c, an, L, t, u, bw, ao, ap, aq, N, bx, e int32
	var r, ar, as, by, C, D, O, h, P, at, bz, au, av, Q, bA, v int32
	var R, aw, bB, ax, ay, bC, az, E, F, S, aA, bD, aB, aC, bE, aD int32
	var bF, bG, bH, aE, aF, aG, bI, bJ, bK, aH, T, U, V, aI, aJ, aK int32
	var bL, bM, bN, aL, aM, i, j, n, k, aN, aO, aP, aQ, aR, aS, s int32
	var aT, o, G, aU, aV, aW, w int32
	var bO int64
	_, _ = a3, a9
	W = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	aY = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == W {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 17599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 99017
	a7 = m.G26
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, z+98397, b)
	a = m.M
a:
	aW = m.G1
	Fn6274(m, aW+17567, 199, aW+2582)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
q:
	if g != 0 {
		goto B
	}
	s = 200
b:
	aT = m.G1
	Fn6274(m, aT+17567, s, aT+2582)
	a = m.M
	o = 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		w = o
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		w = o
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		w = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = o
	goto d
C:
	ba = m.Env.PyObject_GetAttr(m, l, Z)
	a = m.M
	g = ba
	goto q
D:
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
h:
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[63])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if aa == 0 {
		goto C
	}
	a6 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	g = a6
	goto q
o:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	l = y
	goto h
p:
	aZ = m.G1
	a0 = Fn6379(m, l3, l1+l2<<2, b+64, b+76, l2, H, aZ+17599)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a0 < 0 {
		goto D
	}
	if l2 != 0 {
		l = p
		goto h
	}
	if p != 0 {
		l = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 17599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 99017
	a1 = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+98397, b+32)
	a = m.M
	goto a
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto p
B:
	bb = m.G33
	if g == bb {
		goto r
	}
	bc = m.G34
	if g == bc {
		goto r
	}
	bd = m.G5
	if g != bd {
		goto G
	}
r:
	be = m.G33
	af = base.B2i32(g == be)
H:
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
	d = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto I
	}
	if d != 0 {
		goto J
	}
	s = 201
	goto b
c:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if j == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		s = k
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		s = k
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		s = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = k
	goto b
f:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aK = 0
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[64])))
	bN = m.Env.PyDict_SetItem(m, d, bM, e)
	a = m.M
	if bN < aK {
		i = aK
		j = e
		n = d
		k = q
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		o = d
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		o = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = d
	goto e
j:
	i = 0
	j = T
	n = U
	k = V
	goto c
G:
	ad = 0
	ae = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ad <= ae {
		af = ae
		goto H
	}
	T = ad
	U = g
	V = 200
	goto j
v:
	T = 0
	U = d
	V = aH
	goto j
I:
	if d != 0 {
		goto K
	}
	s = 202
	goto b
J:
	bf = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[63])))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aj == 0 {
		goto L
	}
	bh = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	f = bh
M:
	q = 201
	if f == 0 {
		aH = q
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bj = m.G15
	if J != bj {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak <= 1073741823 {
		goto O
	}
	c = f
k:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[66])))
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[67])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = bw + 14
	ap = an<<25>>31 + int32(uint32(an)>>2)&7
	aq = 4
	if ap < aq {
		goto P
	}
	N = aq
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(L+360768+N<<2)))
	e = m.Env.PyUnicode_New(m, ao, bx)
	a = m.M
	if e != 0 {
		goto R
	}
	i = c
	j = 0
	n = d
	k = q
	goto c
L:
	bi = m.Env.PyObject_GetAttr(m, l, ai)
	a = m.M
	f = bi
	goto M
w:
	if 1073741823 < K {
		c = B
		goto k
	}
	am = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		c = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = B
	goto k
N:
	bk = m.G11
	if J != bk {
		goto S
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = bn
x:
	if A == 0 {
		T = f
		U = d
		V = q
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	B = A
	K = bv
	goto w
O:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	B = f
	K = al
	goto w
S:
	bo = m.G12
	if J == bo {
		bp = m.G12
		bq = *(*int32)(unsafe.Add(a, uint32(bp)+44))
		br = m.T0[bq].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		A = br
		goto x
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[68])))
	bu = m.Env.PyObject_Format(m, f, bt)
	a = m.M
	A = bu
	goto x
R:
	r = N >> 1
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ar&32 == 0 {
		goto T
	}
	if ar&64 != 0 {
		goto U
	}
	as = 28
V:
	C = e + as
W:
	D = int32(base.Ui32(int32(2147483647)) >> (uint(r) % 32))
	if D < ao {
		goto g
	}
	O = int32(1) << (uint(r) % 32)
	h = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if h == 0 {
		goto l
	}
	if D < h {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if P&32 == 0 {
		goto X
	}
	if P&64 != 0 {
		goto Y
	}
	at = 28
Z:
	au = u + at
aa:
	if int32(uint32(P)>>2)&7 != O {
		goto ab
	}
	av = h << (uint(r) % 32)
	if av == 0 {
		goto l
	}
	base.MemoryCopy(m, C, au, av)
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		E = h
		goto y
	}
	if D-v < h {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R&32 == 0 {
		goto ac
	}
	if R&64 != 0 {
		goto ad
	}
	aw = 28
ae:
	ax = c + aw
af:
	if int32(uint32(R)>>2)&7 == O {
		goto ag
	}
	ay = 0
	bC = m.Env.PyUnicode_CopyCharacters(m, e, h, c, ay, v)
	a = m.M
	if ay <= bC {
		goto m
	}
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aE <= 1073741823 {
		goto ah
	}
	i = c
	j = 0
	n = d
	k = q
	goto c
P:
	N = ap
	goto Q
T:
	by = *(*int32)(unsafe.Add(a, uint32(e)+28))
	C = by
	goto W
U:
	as = 20
	goto V
g:
	bF = m.G1
	bG = m.G35
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+51833)
	a = m.M
	goto n
X:
	bz = *(*int32)(unsafe.Add(a, uint32(u)+28))
	au = bz
	goto aa
Y:
	at = 20
	goto Z
ab:
	Q = 0
	bA = m.Env.PyUnicode_CopyCharacters(m, e, Q, u, Q, h)
	a = m.M
	if bA < Q {
		goto n
	}
	goto l
y:
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if F == 0 {
		goto f
	}
	if D-F < E {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if S&32 == 0 {
		goto ai
	}
	if S&64 != 0 {
		goto aj
	}
	aA = 28
ak:
	aB = t + aA
al:
	if int32(uint32(S)>>2)&7 == O {
		goto am
	}
	aC = 0
	bE = m.Env.PyUnicode_CopyCharacters(m, e, E, t, aC, F)
	a = m.M
	if bE < aC {
		goto n
	}
	goto f
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = bB
	goto af
ad:
	aw = 20
	goto ae
m:
	E = v + h
	goto y
ag:
	az = v << (uint(r) % 32)
	if az == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(C)+int64(h<<(uint(r)%32))), ax, az)
	goto m
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aB = bD
	goto al
aj:
	aA = 20
	goto ak
am:
	aD = F << (uint(r) % 32)
	if aD == 0 {
		goto f
	}
	base.MemoryCopy(m, int32(int64(C)+int64(E<<(uint(r)%32))), aB, aD)
	goto f
ah:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		i = c
		j = 0
		n = d
		k = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	j = 0
	n = d
	k = q
	goto c
K:
	aG = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[64])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[65])))
	bK = m.Env.PyDict_SetItem(m, d, bI, bJ)
	a = m.M
	if -1 < bK {
		o = d
		goto e
	}
	aH = 202
	goto v
}
func Fn6906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, K, aY, A, L, aZ, a0, N, a1, O, a2, P, Q, R, S int32
	var a3, a4, a5, a6, a7, B, a8, a9, ba, bb, u, T, U, V, bc, C int32
	var bd, p, W, X, be, bf, bg, Y, g, bh, bi, D, E, Z, aa, ab int32
	var ac, ad, ae, q, n, F, c, af, ag, ah, ai, bj, bk, aj, bl, ak int32
	var bm, bn, o, al, am, bo, an, bp, G, bq, r, ao, ap, br, bs, bt int32
	var aq, ar, bu, H, bv, s, as, at, bw, bx, by, au, v, bz, bA, bB int32
	var h, bC, bD, I, J, av, aw, ax, ay, az, i, f, aA, bE, l, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, w, aL, aM, d, e, aN, j int32
	var k, aO, aP, x, aQ, aR, y, aS, aT, z, aU, aV, aW, t int32
	var bF int64
	_, _, _ = a7, bb, bB
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bF = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	L = 0
	aZ = m.G1
	a0 = Fn6895(m, l3, l1+l2<<2, b+64, b+56, L, A, aZ+44186)
	a = m.M
	if a0 < L {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N != 0 {
		Q = N
		goto z
	}
	a1 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < O {
		goto A
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = O + 1
A:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	Q = P
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R != 0 {
		goto B
	}
	S = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 44186
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G26
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, S+88246, b+48)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	aW = m.G1
	Fn6819(m, aW+44163, 197, aW+2739)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
c:
	if j == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = k
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		t = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = k
	goto d
a:
	aN = m.G1
	Fn6819(m, aN+44163, e, aN+2739)
	a = m.M
	j = d
	k = 0
	goto c
h:
	d = 0
	e = 200
	goto a
i:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = m.G32
	if bC == bD {
		goto C
	}
	az = b + 64 | 4
	i = h
	f = 0
	aA = -2147483648
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bE = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[72])))
	if l == 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aB + 1
F:
	aC = m.Env.PyObject_Vectorcall(m, i, az, aA, l)
	a = m.M
	if f == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if aC != 0 {
		j = c
		k = aC
		goto c
	}
	d = c
	e = 203
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 44186
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 26280
	bz = m.G26
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, v+98397, b+16)
	a = m.M
	goto b
B:
	V = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[73])))
	C = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, C, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		g = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
	g = p
p:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G32
	if bh == bi {
		goto H
	}
	ad = -2147483648
	ae = b + 68
	q = g
	n = 0
I:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c = Fn6813(m, q, ae, ad, F)
	a = m.M
	if n == F {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if c == 0 {
		goto h
	}
	bj = m.G5
	if c == bj {
		goto r
	}
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[75])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ak == 0 {
		goto J
	}
	bm = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	o = bm
K:
	if o != 0 {
		goto L
	}
	d = c
	e = 201
	goto a
y:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
l:
	if l2 != 0 {
		goto m
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 44186
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, B+88246, b)
	a = m.M
	goto b
G:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto M
	}
	be = m.G8
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, X, bf)
	a = m.M
	if bg == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Y = Fn6821(m, C)
	a = m.M
	if Y == 0 {
		goto h
	}
	g = Y
	goto p
H:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ad = 1
	ae = b + 64
	q = D
	n = E
	goto I
P:
	ar = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[73])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[76])))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, H, bv)
	a = m.M
	if s == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		h = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	h = s
	goto i
r:
	an = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[73])))
	G = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[77])))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bp, G, bq)
	a = m.M
	if r == 0 {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		j = c
		k = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
	j = c
	k = r
	goto c
J:
	bn = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	o = bn
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	bo = m.G5
	if o != bo {
		goto P
	}
	goto r
R:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto u
	}
	br = m.G8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ap, bs)
	a = m.M
	if bt != 0 {
		goto S
	}
	d = c
	e = 202
	goto a
u:
	aq = Fn6821(m, G)
	a = m.M
	if aq != 0 {
		j = c
		k = aq
		goto c
	}
	d = c
	e = 202
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Q:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto v
	}
	bw = m.G8
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, at, bx)
	a = m.M
	if by != 0 {
		goto T
	}
	d = c
	e = 203
	goto a
v:
	au = Fn6821(m, H)
	a = m.M
	if au != 0 {
		h = au
		goto i
	}
	d = c
	e = 203
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
C:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
V:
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
	az = b + 64
	i = I
	f = J
	aA = 1
	goto D
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	w = 203
	if f == 0 {
		d = c
		e = w
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		d = c
		e = w
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		d = c
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = w
	goto a
}
func Fn7075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[79])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 12242
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 26280
	aR = m.G26
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+98397, b)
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
	Fn6945(m, aN+12132, 69, aN+2772)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 12242
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 26280
	bp = m.G26
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, x+98397, b+32)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[80])))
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
	a3 = m.G33
	if c == a3 {
		goto s
	}
	a4 = m.G34
	if c == a4 {
		goto s
	}
	a5 = m.G5
	if c != a5 {
		goto H
	}
s:
	a6 = m.G33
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
	aV = Fn7076(m, l3, T, b+64, b+80, l2, s, aU+12242)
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
	aQ = Fn7076(m, l3, T, b+64, b+80, l2, s, aP+12242)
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
	Fn6945(m, ax+12132, k, ax+2772)
	a = m.M
	u = 0
	goto l
G:
	ah = m.G1
	Fn6945(m, ah+12132, 70, ah+2772)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[81])))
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
	l = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[82])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[83])))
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
	bf = m.G33
	if g == bf {
		goto x
	}
	bg = m.G34
	if g == bg {
		goto x
	}
	bh = m.G5
	if g != bh {
		goto ac
	}
x:
	bi = m.G33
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
	bc = m.G12
	if L == bc {
		goto h
	}
	bd = m.G11
	if L != bd {
		goto ae
	}
	if d != l {
		goto h
	}
	n = 1
	goto i
ae:
	be = m.G15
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
func Fn7084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bJ = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 47248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 99017
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, A+98397, b)
	a = m.M
b:
	aK = m.G1
	Fn6945(m, aK+47224, 85, aK+2772)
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
	Fn6945(m, aL+47224, o, aL+2772)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
	l = Fn6944(m, a3, Z, -2147483647)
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
	aV = Fn7076(m, l3, l1+l2<<2, b+56, b+52, l2, E, aU+47248)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 47248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 99017
	aW = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, y+98397, b+32)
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
	aE = m.G34
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		aH = aE
		goto L
	}
	aG = m.G34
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
	ab = Fn7085(m, h, l)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	q = Fn6944(m, a5, Z, -2147483647)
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
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[86])))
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
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[87])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[88])))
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
	bh = m.G33
	if f == bh {
		goto w
	}
	bi = m.G34
	if f == bi {
		goto w
	}
	bj = m.G5
	if f != bj {
		goto V
	}
w:
	bk = m.G33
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
	be = m.G12
	if H == be {
		goto f
	}
	bf = m.G11
	if H != bf {
		goto X
	}
	if d != t {
		goto f
	}
	u = 1
	goto g
X:
	bg = m.G15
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[89])))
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
	v = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[90])))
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
	av = m.G33
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		ay = av
		goto ac
	}
	ax = m.G33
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
	bx = m.G33
	if g == bx {
		goto A
	}
	by = m.G34
	if g == by {
		goto A
	}
	bz = m.G5
	if g != bz {
		goto ae
	}
A:
	bA = m.G33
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
	bu = m.G12
	if K == bu {
		goto h
	}
	bv = m.G11
	if K != bv {
		goto ag
	}
	if e != v {
		goto h
	}
	w = 1
	goto i
ag:
	bw = m.G15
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
func Fn7451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aZ, b, a0, C, D, Q, a1, a2, i, u, a3, a4, a5, v, R int32
	var h, S, a6, E, a7, p, T, w, a8, a9, ba, U, V, W, bb, bc int32
	var bd, X, Y, d, be, Z, bf, aa, bg, bh, f, x, ab, bi, bj, F int32
	var G, ac, ad, ae, af, q, ag, l, ah, H, j, ai, aj, ak, al, bk int32
	var am, bl, an, bm, bn, ao, ap, aq, ar, bo, I, bp, r, as, at, bq int32
	var br, bs, au, av, aw, e, bt, ax, bu, ay, bv, bw, g, y, az, bx int32
	var by, J, K, aA, aB, aC, aD, s, aE, n, aF, L, k, aG, aH, aI int32
	var aJ, bz, aK, bA, aL, bB, bC, aM, aN, aO, aP, aQ, aR, aS, aT, z int32
	var A, aU, aV, N, O, c, aW, o, B, aX, aY, t int32
	var bD int64
	_, _ = a5, ba
	P = 0
	aZ = m.G0
	b = aZ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == P {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 99017
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+98397, b)
	a = m.M
b:
	Y = m.G1
	Fn7271(m, Y+74275, 98, Y+1091)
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
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		t = o
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = o
	goto c
a:
	aW = m.G1
	Fn7271(m, aW+74275, c, aW+1091)
	a = m.M
	o = 0
	goto d
e:
	be = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[94])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aa == 0 {
		goto z
	}
	bg = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = bg
A:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto B
	}
	if 1073741823 < x {
		goto m
	}
	ab = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bj = m.G32
	if bi == bj {
		goto C
	}
	q = f
	ag = b + 60
	l = 0
	ah = -2147483648
D:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	j = Fn7264(m, q, ag, ah, H)
	a = m.M
	if l == H {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if j != 0 {
		goto E
	}
	c = 99
	goto a
F:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto o
	}
	bb = m.G8
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, W, bc)
	a = m.M
	if bd != 0 {
		goto G
	}
	c = 99
	goto a
H:
	if i == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	S = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[92])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[93])))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a6, E, a7)
	a = m.M
	if p == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		d = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = T + 1
	d = p
	goto e
k:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	h = v
	goto g
l:
	a1 = m.G1
	a2 = Fn7424(m, l3, l1+l2<<2, b+56, b+52, l2, C, a1+77850)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a2 < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 99017
	a3 = m.G26
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+98397, b+32)
	a = m.M
	goto b
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto l
o:
	X = Fn7274(m, E)
	a = m.M
	if X != 0 {
		d = X
		goto e
	}
	c = 99
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
z:
	bh = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	f = bh
	goto A
h:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = N
	goto a
p:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		c = z
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		c = z
		goto a
	}
	N = z
	O = A
	goto h
i:
	bt = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[96])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ay == 0 {
		goto K
	}
	bv = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	g = bv
L:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto M
	}
	if 1073741823 < y {
		goto q
	}
	az = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	by = m.G32
	if bx == by {
		goto N
	}
	s = g
	aE = b + 60
	n = 0
	aF = -2147483648
O:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	k = Fn7264(m, s, aE, aF, L)
	a = m.M
	if n == L {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if k != 0 {
		goto P
	}
	c = 100
	goto a
B:
	if x <= 1073741823 {
		goto Q
	}
	c = 99
	goto a
C:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	q = F
	ag = b + 56
	l = G
	ah = 1
	goto D
E:
	bk = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[95])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if an == 0 {
		goto T
	}
	bm = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, h, am, j)
	a = m.M
	ao = bm
U:
	if 0 <= ao {
		goto V
	}
	z = 99
	A = j
	goto p
T:
	bn = m.Env.PyObject_SetAttr(m, h, am, j)
	a = m.M
	ao = bn
	goto U
V:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	ar = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[92])))
	I = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[93])))
	bp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bo, I, bp)
	a = m.M
	if r == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		e = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	e = r
	goto i
W:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto u
	}
	bq = m.G8
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, at, br)
	a = m.M
	if bs != 0 {
		goto X
	}
	c = 100
	goto a
u:
	au = Fn7274(m, I)
	a = m.M
	if au != 0 {
		e = au
		goto i
	}
	c = 100
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Q:
	av = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 99
	if av != 0 {
		c = aw
		goto a
	}
	N = aw
	O = d
	goto h
K:
	bw = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	g = bw
	goto L
M:
	if y <= 1073741823 {
		goto Y
	}
	c = 100
	goto a
N:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB + 1
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	s = J
	aE = b + 56
	n = K
	aF = 1
	goto O
P:
	bz = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[97])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bA)+76))
	if aL == 0 {
		goto ab
	}
	bB = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, h, aK, k)
	a = m.M
	aM = bB
ac:
	if 0 <= aM {
		goto ad
	}
	z = 100
	A = k
	goto p
ab:
	bC = m.Env.PyObject_SetAttr(m, h, aK, k)
	a = m.M
	aM = bC
	goto ac
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		o = aP
		goto d
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	o = aR
	goto d
Y:
	aS = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 100
	if aS == 0 {
		N = aT
		O = e
		goto h
	}
	c = aT
	goto a
}
func Fn7834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7837(m)
	a = m.M
	Fn7660(m, bi+34517, y, bi+1735)
	a = m.M
	H = ab
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7671(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 89567
	bo = m.G50
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, ag+9653, b)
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
	bs = m.G37
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn7667(m, aj, bt)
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
	V = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[98])))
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
	bw = m.G11
	if bv == bw {
		Q = z
		goto v
	}
	al = 0
	bx = Fn7827(m, b+44)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 41538
		bA = m.G9
		bB = *(*int32)(unsafe.Add(a, uint32(bA)))
		bC = m.Env.PyErr_Format(m, bB, ap+59457, b+16)
		a = m.M
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if aq == 0 {
		ar = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 52301
		bD = m.G9
		bE = *(*int32)(unsafe.Add(a, uint32(bD)))
		bF = m.Env.PyErr_Format(m, bE, ar+59457, b+32)
		a = m.M
		goto a
	}
	bG = m.G5
	if aq == bG {
		bH = m.G1
		bI = m.G26
		bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
		m.Env.PyErr_SetString(m, bJ, bH+62618)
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
	bQ = m.G11
	bR = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[99])))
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
	S = Fn7830(m, A)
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
	bX = m.G12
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
	bT = m.G11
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
	U = Fn7830(m, B)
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
func Fn8185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bE = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 43338
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 99017
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, y+98397, b+16)
	a = m.M
b:
	aS = m.G1
	Fn7935(m, aS+43318, 597, aS+1860)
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
	Fn7935(m, aP+43318, 598, aP+1860)
	a = m.M
	g = 0
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	bA = m.G1
	bB = m.G9
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, bA+59457, b)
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
	Fn7935(m, aJ+43318, i, aJ+1860)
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
	aE = Fn7923(m, t, aC, aD)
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
	Fn7935(m, ax+43318, 598, ax+1860)
	a = m.M
	g = 0
	goto c
i:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a9 != 0 {
		goto C
	}
	aM = a8 + 52601
	goto o
D:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto E
	}
	a5 = m.G8
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, V, a6)
	a = m.M
	if a7 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	W = Fn7933(m, G)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[101])))
	G = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[102])))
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
	aW = Fn8095(m, l3, l1+l2<<2, b+80, F, b+76, l2, D, aV+43338, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 43338
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 99017
	aX = m.G26
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+98397, b+48)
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
		aM = ba + 68681
		goto o
	}
	X = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[101])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[103])))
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
	e = Fn7923(m, q, af, ag)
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
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	f = Fn7919(m, r+815496, an, bl, n, bm, bn, bo)
	a = m.M
	if f == an {
		i = z
		goto a
	}
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[107])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[101])))
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[108])))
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
	be = m.G8
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, Z, bf)
	a = m.M
	if bg == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn7933(m, H)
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
	bv = m.G8
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, au, bw)
	a = m.M
	if bx != 0 {
		goto S
	}
	i = 600
	goto a
w:
	av = Fn7933(m, K)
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
func Fn8456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 89016
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 26280
	bh = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto A
	}
	am = h + 7019
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 4 {
		goto C
	}
	an = 5
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, h+98397, b)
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
	Fn8278(m, a4+89011, 155, a4+3209)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 89016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 26280
	bs = m.G26
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, v+98397, b+32)
	a = m.M
	goto f
a:
	ao = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[112])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[113])))
	if ap < 1 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bl != 28 {
		goto v
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[113]))) = ar
	f = *(*int32)(unsafe.Add(a, uint32(aq+947236+ar<<2)+1592))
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
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	o = Fn8440(m, bp, bo+4511, bq, c, aB, aB, br)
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
	a8 = Fn8428(m, l3, l1+l2<<2, b+64, b+96, l2, D, a7+89016)
	a = m.M
	if a8 < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac != 0 {
		g = ac
		goto L
	}
	a9 = m.G34
	ad = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ad {
		goto M
	}
	ba = m.G34
	*(*int32)(unsafe.Add(a, uint32(ba))) = ad + 1
M:
	ae = m.G34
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
	bf = m.G34
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto X
	}
	bg = m.G34
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
X:
	al = m.G34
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
	am = h + 7679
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
	Fn8278(m, aE+89011, 155, aE+3209)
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
func Fn8482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, a3, b, A, B, C, R, D, S, E, T, F, U, G, V, a4 int32
	var a5, W, a6, X, a7, Y, g, Z, a8, aa, a9, ab, h, ba, H, bb int32
	var I, bc, l, ac, ad, n, ae, J, K, L, af, N, ag, O, ah, bd int32
	var ai, be, aj, P, bf, ak, bg, al, i, bh, am, an, bi, bj, bk, d int32
	var e, bl, ao, ap, aq, c, bm, ar, bn, bo, as, at, bp, au, bq, av int32
	var br, bs, aw, bt, ax, bu, ay, bv, bw, az, bx, aA, by, aB, bz, bA int32
	var aC, aD, aE, aF, o, aG, f, p, aH, aI, q, aJ, aK, r, aL, aM int32
	var s, aN, aO, t, aP, aQ, Q, u, bB, bC, bD, v, aR, aS, w, aT int32
	var aU, x, aV, aW, y, aX, aY, z, aZ, a0, a1, j int32
	var a2, bE, bF, bG int64
	_, _, _ = bh, bk, bD
	k = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	A = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == k {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 26280
	bh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	am = i + 7019
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 3 {
		goto B
	}
	an = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, i+98397, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a1 = m.G1
	Fn8278(m, a1+76884, 347, a1+3209)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	bB = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, u+98397, b+32)
	a = m.M
	goto d
a:
	bl = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[121])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ar == 0 {
		goto D
	}
	bn = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, aq)
	a = m.M
	as = bn
E:
	at = 0
	if at <= as {
		goto F
	}
	o = 348
j:
	aG = m.G1
	Fn8278(m, aG+76884, o, aG+3209)
	a = m.M
	f = at
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		j = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		j = f
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = f
	goto c
o:
	switch l2 + -3 {
	case 0:
		J = k
		K = 0
		goto v
	case 1:
		ad = k
		goto w
	case 2:
		goto G
	default:
		goto y
	}
p:
	a4 = m.G1
	a5 = Fn8428(m, l3, l1+l2<<2, b+64, b+96, l2, B, a4+77850)
	a = m.M
	if a5 < 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		g = W
		goto H
	}
	a6 = m.G34
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < X {
		goto I
	}
	a7 = m.G34
	*(*int32)(unsafe.Add(a, uint32(a7))) = X + 1
I:
	Y = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	g = Y
H:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		h = Z
		goto J
	}
	a8 = m.G34
	aa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aa {
		goto K
	}
	a9 = m.G34
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa + 1
K:
	ab = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	h = ab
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
	Q = l2
	goto i
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	H = l2 + 1
	if H == 3 {
		d = h
		e = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if bb == 0 {
		Q = H
		goto i
	}
	I = l2 + 2
	if I == 3 {
		d = h
		e = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+I<<2)))
	if bc == 0 {
		Q = I
		goto i
	}
	d = h
	e = g
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	if K != 0 {
		P = K
		goto U
	}
	bd = m.G34
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ai {
		goto V
	}
	be = m.G34
	*(*int32)(unsafe.Add(a, uint32(be))) = ai + 1
V:
	aj = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	P = aj
U:
	if J != 0 {
		d = J
		e = P
		goto a
	}
	bf = m.G34
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto W
	}
	bg = m.G34
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
W:
	al = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	d = al
	e = P
	goto a
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	J = ad
	K = n
	goto v
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	ad = l
	goto w
z:
	am = i + 7679
	goto A
B:
	an = 3
	goto C
D:
	bo = m.Env.PyObject_SetAttr(m, c, ao, aq)
	a = m.M
	as = bo
	goto E
F:
	bp = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[122])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if av == 0 {
		goto Z
	}
	br = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, ap)
	a = m.M
	aw = br
aa:
	if 0 <= aw {
		goto ab
	}
	o = 349
	goto j
Z:
	bs = m.Env.PyObject_SetAttr(m, c, au, ap)
	a = m.M
	aw = bs
	goto aa
ab:
	bt = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[123])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if ay == 0 {
		goto ac
	}
	bv = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, e)
	a = m.M
	az = bv
ad:
	if 0 <= az {
		goto ae
	}
	o = 350
	goto j
ac:
	bw = m.Env.PyObject_SetAttr(m, c, ax, e)
	a = m.M
	az = bw
	goto ad
ae:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[124])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aB == 0 {
		goto af
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, d)
	a = m.M
	aC = bz
ag:
	if 0 <= aC {
		goto ah
	}
	o = 351
	goto j
af:
	bA = m.Env.PyObject_SetAttr(m, c, aA, d)
	a = m.M
	aC = bA
	goto ag
ah:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		f = aD
		goto u
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	f = aF
	goto u
}
func Fn9224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, L, aW, N, z, A, O, B, P, C, aX, aY, Q, p, R int32
	var D, aZ, q, a0, a1, a2, r, S, T, s, U, E, t, V, u, W int32
	var F, a3, i, j, a4, a5, d, a6, X, a7, a8, a9, k, ba, Y, Z int32
	var aa, bb, bc, bd, v, ab, ac, ad, ae, be, w, af, ag, ah, l, ai int32
	var aj, ak, bf, G, bg, n, al, am, bh, bi, bj, an, e, bk, ao, bl int32
	var ap, bm, bn, c, x, aq, H, ar, I, bo, h, as, bp, bq, f, at int32
	var au, av, aw, ax, ay, az, br, bs, aA, aB, J, aC, aD, aE, K, aF int32
	var aG, aH, aI, aJ, aK, y, aL, aM, aN, aO, aP, aQ, g, aR, aS, aT int32
	var aU, o int32
	var bt int64
	_, _, _, _ = a2, a9, ba, bd
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	L = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bt = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 23700
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	Y = k + 7019
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto C
	}
	Z = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto E
	}
	aa = k + 26280
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	bb = m.G26
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, k+98397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	ad = m.G1
	Fn9099(m, ad+23688, 244, ad+1117)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
b:
	if j == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if i == 0 {
		o = g
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		o = g
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = g
	goto d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aQ = m.G1
	Fn9099(m, aQ+23688, 255, aQ+1117)
	a = m.M
	g = 0
	goto b
G:
	aN = m.G1
	Fn9099(m, aN+23688, 255, aN+1117)
	a = m.M
	g = 0
	goto b
H:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < ae {
		goto I
	}
	be = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[131])))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		l = w
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
	l = w
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ak = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[128])))
	G = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[129])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if n == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		e = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	e = n
q:
	bk = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[130])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ap == 0 {
		goto K
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	c = bm
L:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto M
	}
	if 1073741823 < x {
		goto r
	}
	aq = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		I = H
		goto N
	}
	ar = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	I = ar
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bo = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[132])))
	if h == 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
P:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[133])))
	f = m.Env.PyObject_VectorcallMethod(m, bq, b+72, int32(-2147483647), h)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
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
	if f == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aA = m.Env.PyObject_VectorcallMethod(m, bs, b+72, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto h
	}
	J = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		aD = J
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC
R:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if aA == 0 {
		goto a
	}
	y = aA
S:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		g = y
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		g = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = y
	goto b
v:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[127])))
	d = m.Env.PyBytes_Join(m, a5, j)
	a = m.M
	if d == 0 {
		goto G
	}
	a6 = m.G5
	if d != a6 {
		goto H
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 64987
	a7 = m.G4
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, X+98657, b+32)
	a = m.M
	goto m
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = F
	j = a3
	goto v
j:
	switch l2 + -1 {
	case 0:
		E = 0
		goto w
	case 1:
		goto T
	default:
		goto z
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
k:
	C = 0
	aX = m.G1
	aY = Fn9199(m, l3, l1+l2<<2, b+72, C, b+88, l2, z, aX+23700, C)
	a = m.M
	if aY < C {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q != 0 {
		D = Q
		goto U
	}
	p = *(*int32)(unsafe.Add(a, uint32(N)+8))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	D = p
U:
	if l2 != 0 {
		F = D
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ != 0 {
		F = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 23700
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 99017
	a0 = m.G26
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+98397, b+48)
	a = m.M
	goto e
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto k
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	goto l
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	if E != 0 {
		i = E
		j = t
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(N)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	F = u
	goto i
T:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	E = s
	goto w
A:
	Y = k + 7679
	goto B
C:
	Z = 1
	goto D
E:
	aa = k + 99017
	goto F
I:
	ag = 0
	ah = m.Env.PyUnicode_DecodeLatin1(m, d+16, ae, ag)
	a = m.M
	if ah == ag {
		goto m
	}
	l = ah
	goto o
a:
	aK = m.G1
	Fn9099(m, aK+23688, 256, aK+1117)
	a = m.M
	y = 0
	goto S
J:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto ab
	}
	bh = m.G8
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, am, bi)
	a = m.M
	if bj == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	an = Fn9102(m, G)
	a = m.M
	if an == 0 {
		goto a
	}
	e = an
	goto q
K:
	bn = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	c = bn
	goto L
x:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto a
M:
	if 1073741823 < x {
		goto a
	}
	aI = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto a
	}
	aJ = e
	goto x
O:
	if 1073741823 < I {
		goto a
	}
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aG = K
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF
ac:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH == 0 {
		aJ = c
		goto x
	}
	goto a
	goto a
}
func Fn9339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	bv = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 7537
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 26280
	bm = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto C
	}
	ax = i + 7019
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	if l2 < 3 {
		goto E
	}
	ay = 5
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, i+98397, b)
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
	Fn9099(m, a6+7510, 1395, a6+1117)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 7537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 26280
	bs = m.G26
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+98397, b+32)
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[139])))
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
	ba = Fn9199(m, l3, l1+l2<<2, b+64, K, b+96, l2, E, a9+7537, K)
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
	bd = m.G34
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ai {
		goto O
	}
	be = m.G34
	*(*int32)(unsafe.Add(a, uint32(be))) = ai + 1
O:
	aj = m.G34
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
	bk = m.G34
	av = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < av {
		goto ac
	}
	bl = m.G34
	*(*int32)(unsafe.Add(a, uint32(bl))) = av + 1
ac:
	aw = m.G34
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
	ax = i + 7679
	goto D
E:
	ay = 3
	goto F
H:
	aH = m.G1
	Fn9099(m, aH+7510, 1398, aH+1117)
	a = m.M
	e = 0
	goto v
}
func Fn10089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bj, b, d, bk, bl, aa, bm, bn, bo, q, ab, bp, bq, br, z, bs int32
	var bt, ac, ad, A, bu, ae, af, B, ag, ah, ai, bv, r, N, o, bw int32
	var aj, bx, O, ak, P, al, am, Q, R, an, w, S, ao, ap, by, bz int32
	var bA, x, aq, ar, as, at, au, av, e, aw, ax, C, ay, az, bB, aA int32
	var aB, bC, bD, bE, bF, f, aC, D, bG, bH, c, aD, T, aE, aF, aG int32
	var aH, bI, s, aI, bJ, bK, bL, aJ, aK, bM, bN, aL, g, aM, aN, E int32
	var aO, aP, bO, bP, y, aQ, U, aR, aS, aT, bQ, bR, t, aU, bS, bT int32
	var h, aV, aW, aX, aY, aZ, a0, a1, a2, a3, V, bU, bV, a4, a5, W int32
	var a6, a7, a8, F, G, a9, j, k, l, n, H, I, J, K, ba, bb int32
	var u, v, i, bc, X, bd, be, bf, bg, bh, p, Y, bW, bi, L, Z int32
	_, _, _ = br, bE, bL
	bj = m.G0
	b = bj - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bk {
	case 0:
		goto y
	case 1:
		goto z
	default:
		Z = 0
	}
m:
	m.G0 = b + 48
	return Z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9820(m, l0)
	a = m.M
	Z = L
	goto m
a:
	Y = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW == Y {
		L = Y
		goto c
	}
	bi = m.G1
	Fn10009(m)
	a = m.M
	Fn9809(m, bi+34517, p, bi+3661)
	a = m.M
	L = Y
	goto c
d:
	if i == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto e
	}
	X = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		be = X
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto e
	}
	be = bd
A:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if u == 0 {
		p = v
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		p = v
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		p = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = v
	goto a
n:
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		u = H
		v = I
		i = K
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		u = H
		v = I
		i = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = H
	v = I
	i = K
	goto d
b:
	if l == 0 {
		u = j
		v = k
		i = n
		goto d
	}
	H = j
	I = k
	J = l
	K = n
	goto n
f:
	a9 = 0
	j = a9
	k = F
	l = G
	n = a9
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	if C == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if aA != 0 {
		goto B
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 36901
	bC = m.G9
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, aB+59457, b+16)
	a = m.M
	F = 653
	G = e
	goto f
g:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		L = as
		goto c
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	L = au
	goto c
q:
	ao = m.T0[S].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if ao != 0 {
		av = an
		e = w
		aw = ao
		ax = S
		goto o
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		x = w
		goto g
	}
	by = m.G37
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn9832(m, ap, bz)
	a = m.M
	if bA != 0 {
		goto C
	}
	F = 657
	G = w
	goto f
i:
	bw = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if N != bw {
		goto D
	}
	if aj <= r {
		x = o
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bx+r<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if ak < 1073741824 {
		am = ak
		Q = O
		goto r
	}
	R = O
s:
	av = r + 1
	e = o
	aw = R
	ax = 0
	goto o
z:
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	if l2 != 0 {
		goto E
	}
	j = ag
	k = 656
	l = B
	n = 0
	goto b
y:
	bl = m.G5
	if l2 == bl {
		goto F
	}
	aa = 656
	if l2 == 0 {
		p = aa
		goto a
	}
	bm = m.G1
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.Env.PyErr_SetString(m, bo, bm+35711)
	a = m.M
	p = aa
	goto a
F:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == 0 {
		ab = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ab + 89567
		bp = m.G50
		bq = *(*int32)(unsafe.Add(a, uint32(bp)))
		br = m.Env.PyErr_Format(m, bq, ab+9653, b)
		a = m.M
		p = 657
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bs = m.G22
	if z == bs {
		goto G
	}
	bt = m.G16
	if z != bt {
		goto H
	}
G:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		r = ac
		N = z
		o = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
	r = ac
	N = z
	o = q
	goto i
H:
	A = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if A == 0 {
		p = 657
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if ae != 0 {
		an = -1
		w = A
		S = ae
		goto q
	}
	af = 0
	H = af
	I = 657
	J = A
	K = af
	goto n
E:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ai != 0 {
		an = ah
		w = B
		S = ai
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	r = ah
	N = bv
	o = B
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
	R = Q
	goto s
D:
	if aj <= r {
		x = o
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(o+r<<2+16)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		R = P
		goto s
	}
	am = al
	Q = P
	goto r
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	x = w
	goto g
B:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = m.Env.PyNumber_TrueDivide(m, aA, bF)
	a = m.M
	if f == 0 {
		F = 653
		G = e
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
I:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bH, b+36, int32(-2147483647), D)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto j
	}
	T = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		aF = T
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE
J:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		j = D
		k = 654
		l = e
		n = 0
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
K:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if s == 0 {
		aI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 52513
		bJ = m.G9
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bL = m.Env.PyErr_Format(m, bK, aI+59457, b+32)
		a = m.M
		j = D
		k = 655
		l = e
		n = c
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ + 1
L:
	aK = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	aL = 0
	g = m.Env.PyObject_VectorcallMethod(m, bN, b+36, int32(-2147483646), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	E = 655
	if g == 0 {
		j = aL
		k = E
		l = e
		n = c
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
M:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	y = m.Env.PyObject_VectorcallMethod(m, bP, b+36, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto k
	}
	U = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		aS = U
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR
N:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if y == 0 {
		j = 0
		k = E
		l = e
		n = c
		goto b
	}
	bQ = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	bR = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[143])))
	if t == 0 {
		j = y
		k = E
		l = e
		n = c
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aU + 1
O:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[144])))
	h = m.Env.PyObject_VectorcallMethod(m, bT, b+36, int32(-2147483646), t)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if h == 0 {
		F = E
		G = e
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
P:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	a4 = m.Env.PyObject_VectorcallMethod(m, bV, b+36, int32(-2147483647), V)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto l
	}
	W = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		a7 = W
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6
Q:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if a4 == 0 {
		j = 0
		k = 656
		l = e
		n = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	Fn9831(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Z = a4
	goto m
}
func Fn10152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aU, b, aV, C, D, O, E, aW, aX, g, v, aY, aZ, a0, w int32
	var P, k, Q, a1, F, a2, l, R, x, a3, a4, a5, S, T, U, a6 int32
	var a7, a8, V, d, W, a9, G, ba, n, X, Y, bb, bc, bd, Z, c int32
	var be, aa, bf, ab, bg, bh, h, bi, bj, H, I, ac, ad, ae, af, o int32
	var i, ag, ah, ai, p, aj, ak, al, am, an, ao, ap, aq, y, J, bk int32
	var bl, bm, ar, as, bn, bo, e, at, au, av, aw, q, z, ax, r, ay int32
	var bp, bq, br, bs, j, az, aA, A, K, bt, bu, bv, aB, aC, bw, bx int32
	var L, aD, aE, aF, aG, aH, s, aI, aJ, aK, aL, t, aM, aN, aO, aP int32
	var aQ, f, B, aR, aS, aT, u int32
	var by int64
	_, _ = a0, a5
	N = 0
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aV = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == N {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 68562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 99017
	a3 = m.G26
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+98397, b)
	a = m.M
a:
	aT = m.G1
	Fn9809(m, aT+68543, 1200, aT+3661)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		u = f
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		u = f
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		u = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = f
	goto c
d:
	f = 0
	goto b
m:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if t == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	aQ = m.G1
	Fn9809(m, aQ+68543, 1201, aQ+3661)
	a = m.M
	goto d
f:
	t = 0
	goto m
o:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if j == 0 {
		f = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		f = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		f = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = s
	goto b
q:
	aH = m.G1
	Fn9809(m, aH+68543, aG, aH+3661)
	a = m.M
	s = 0
	goto o
g:
	aF = m.G1
	Fn9809(m, aF+68543, 1201, aF+3661)
	a = m.M
	goto d
h:
	W = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[147])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[149])))
	ba = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a9, G, ba)
	a = m.M
	if n == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		c = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
	c = n
r:
	be = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[150])))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ab == 0 {
		goto E
	}
	bg = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, k, aa)
	a = m.M
	h = bg
F:
	if h == 0 {
		t = c
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G32
	if bi == bj {
		goto G
	}
	o = c
	i = 0
	ag = b + 68
	ah = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ai = 0
	p = Fn9801(m, o, ag, ah, ai)
	a = m.M
	if i == ai {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = b + 68
	aq = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[151])))
	J = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[152])))
	if J != bk {
		goto I
	}
	ar = 24
J:
	as = *(*int32)(unsafe.Add(a, uint32(y+ar)))
	if as == 0 {
		goto u
	}
	bn = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, ap, -2147483646, 0)
	a = m.M
	e = bn
K:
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
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if e == 0 {
		goto g
	}
	q = m.Env.PySet_New(m, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		goto L
	}
	if 1073741823 < z {
		goto x
	}
	ax = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	r = m.G1
	ay = 0
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153])))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154])))
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	j = Fn9800(m, r+845280, ay, bp, ay, bq, br, bs)
	a = m.M
	if j != 0 {
		goto M
	}
	aG = 1203
	goto q
N:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto O
	}
	a6 = m.G8
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, U, a7)
	a = m.M
	if a8 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	V = Fn9816(m, F)
	a = m.M
	if V == 0 {
		goto g
	}
	d = V
	goto h
P:
	if g == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a1, F, a2)
	a = m.M
	if l == 0 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto h
k:
	if l2 != 1 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	k = w
	goto j
l:
	E = 0
	aW = m.G1
	aX = Fn9997(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aW+68562, E)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX < E {
		goto P
	}
	if l2 != 0 {
		k = g
		goto j
	}
	if g != 0 {
		k = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 68562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 99017
	aY = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+98397, b+32)
	a = m.M
	goto a
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto S
	}
	bb = m.G8
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Y, bc)
	a = m.M
	if bd == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	Z = Fn9816(m, G)
	a = m.M
	if Z == 0 {
		goto f
	}
	c = Z
	goto r
E:
	bh = m.Env.PyObject_GetAttr(m, k, aa)
	a = m.M
	h = bh
	goto F
G:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
T:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
U:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto y
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	o = H
	i = I
	ag = b + 64
	ah = 2
	goto H
u:
	bo = m.Env.PyObject_VectorcallDict(m, y, ap, int32(-2147483646), int32(0))
	a = m.M
	e = bo
	goto K
I:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bl&8 == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ar = bm
	goto J
L:
	if 1073741823 < z {
		goto z
	}
	aD = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aE = m.G1
	Fn9809(m, aE+68543, 1201, aE+3661)
	a = m.M
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	az = b + 68
	aA = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[156])))
	K = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[152])))
	if K != bt {
		goto V
	}
	aB = 24
W:
	aC = *(*int32)(unsafe.Add(a, uint32(A+aB)))
	if aC == 0 {
		goto A
	}
	bw = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, az, -2147483646, 0)
	a = m.M
	L = bw
X:
	if L != 0 {
		s = L
		goto o
	}
	aG = 1206
	goto q
A:
	bx = m.Env.PyObject_VectorcallDict(m, A, az, int32(-2147483646), int32(0))
	a = m.M
	L = bx
	goto X
V:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bu&8 == 0 {
		goto A
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)+28))
	aB = bv
	goto W
}
func Fn10407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, B, b, C, l, n, p, D, E, d, g, F, G, H, h, q int32
	var c, I, r, J, s, K, i, L, N, O, t, u, P, e, j, v int32
	var w, x, f, y, z, A, k int32
	var Q int64
	_, _ = H, O
	o = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	C = m.G1
	Q = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	if l3 == o {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 54940
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 99017
	L = m.G26
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, i+98397, b)
	a = m.M
a:
	A = m.G1
	Fn10341(m, A+54533, 54, A+977)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	j = Fn10403(m, e, 1)
	a = m.M
	if j == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		f = j
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = f
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	P = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	e = P
	goto g
l:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[158])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(J)+72))
	if s == 0 {
		goto k
	}
	K = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	e = K
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto b
f:
	D = m.G1
	E = Fn10396(m, l3, l1+l2<<2, b+64, b+76, l2, l, D+54940)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 54940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 99017
	F = m.G26
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98397, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10325(m, e)
	a = m.M
	x = m.G1
	Fn10341(m, x+54533, 56, x+977)
	a = m.M
	f = 0
	goto d
}
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aW, b, aX, H, I, S, J, aY, aZ, l, B, a0, a1, a2, C int32
	var T, s, U, D, V, a3, W, X, t, a4, E, a5, a6, a7, Y, Z int32
	var a8, aa, ab, ac, ad, ae, af, c, ag, ah, a9, K, ba, u, ai, aj int32
	var bb, bc, bd, ak, h, be, al, bf, am, bg, bh, i, F, an, bi, bj int32
	var L, N, ao, ap, aq, ar, o, v, as, at, bk, g, au, av, aw, ax int32
	var p, f, ay, bl, bm, bn, az, bo, bp, bq, w, br, bs, bt, bu, q int32
	var x, bv, bw, O, P, aA, aB, aC, aD, aE, y, r, aF, j, aG, aH int32
	var aI, aJ, aK, aL, z, aM, aN, aO, aP, Q, aQ, d, e, aR, k, n int32
	var aS, aT, G, aU, aV, A int32
	var bx int64
	_, _, _ = a2, a4, a7
	R = 0
	aW = m.G0
	b = aW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aX = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	if l3 == R {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 50684
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 99017
	a5 = m.G26
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, E+98397, b)
	a = m.M
b:
	af = m.G1
	Fn10432(m, af+50654, 122, af+1820)
	a = m.M
	A = 0
d:
	m.G0 = b + 64
	return A
c:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		A = k
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		A = k
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		A = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = k
	goto d
a:
	aR = m.G1
	Fn10432(m, aR+50654, d, aR+1820)
	a = m.M
	k = 0
	n = e
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
z:
	ah = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[162])))
	K = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[163])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, a9, K, ba)
	a = m.M
	if u == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		h = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	h = u
n:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[164])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if am == 0 {
		goto B
	}
	bg = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, al)
	a = m.M
	i = bg
C:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto D
	}
	if 1073741823 < F {
		goto o
	}
	an = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = m.G32
	if bi == bj {
		goto E
	}
	o = 0
	v = i
	as = b + 60
	at = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	g = Fn10431(m, v, as, at)
	a = m.M
	if o == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	p = 131
	if g == 0 {
		d = p
		e = c
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto e
	}
	ay = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[165])))
	bm = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[166])))
	bn = m.Env.PyDict_SetItem(m, f, bl, bm)
	a = m.M
	if bn < 0 {
		goto e
	}
	az = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[167])))
	bp = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[166])))
	bq = m.Env.PyDict_SetItem(m, f, bo, bp)
	a = m.M
	if bq < 0 {
		goto e
	}
	w = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[168])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[169])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[162])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[170])))
	q = Fn10429(m, w+850656, br, c, bs, bt, bu)
	a = m.M
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = f
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	if x == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = m.G32
	if bv == bw {
		goto G
	}
	aE = b + 60
	y = g
	r = 0
	aF = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	j = Fn10431(m, y, aE, aF)
	a = m.M
	if r == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if j == 0 {
		d = p
		e = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= z {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	if z == 1073741823 {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		k = j
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = j
	n = c
	goto c
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+152))
	aa = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if aa != 0 {
		c = aa
		goto m
	}
	ab = 122
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		d = ab
		e = ac
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	d = ab
	e = ae
	goto a
I:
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
i:
	U = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[160])))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
	if V < 1 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if a3 != 12 {
		goto s
	}
	W = m.G1
	X = V + -1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[161]))) = X
	t = *(*int32)(unsafe.Add(a, uint32(W+983476+X<<2)+516))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	a4 = m.Env.PyObject_Init(m, t, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	c = t
	goto m
j:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	s = C
	goto i
k:
	J = 0
	aY = m.G1
	aZ = Fn10493(m, l3, l1+l2<<2, b+56, J, b+52, l2, H, aY+50684, J)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ < J {
		goto I
	}
	if l2 != 0 {
		s = l
		goto i
	}
	if l != 0 {
		s = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 50684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 99017
	a0 = m.G26
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, B+98397, b+32)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto k
A:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto t
	}
	bb = m.G8
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, aj, bc)
	a = m.M
	if bd != 0 {
		goto L
	}
	d = 131
	e = c
	goto a
t:
	ak = Fn10439(m, K)
	a = m.M
	if ak != 0 {
		h = ak
		goto n
	}
	d = 131
	e = c
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
B:
	bh = m.Env.PyObject_GetAttr(m, h, al)
	a = m.M
	i = bh
	goto C
D:
	Q = 131
	if 1073741823 < F {
		d = Q
		e = c
		goto a
	}
	aQ = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		d = Q
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = Q
	e = c
	goto a
E:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
M:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
N:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	o = N
	v = L
	as = b + 56
	at = 2
	goto F
e:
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
	if f == 0 {
		d = p
		e = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		d = p
		e = c
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		d = p
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = p
	e = c
	goto a
G:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
O:
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
P:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aE = b + 56
	y = O
	r = P
	aF = 2
	goto H
}
func Fn11280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, Q, aV, q, R, G, S, H, T, aW, aX, I, U, J, V int32
	var r, aY, aZ, a0, a1, a2, W, K, L, X, a3, Y, Z, N, h, i int32
	var a4, a5, a6, a7, aa, f, a8, a9, ba, s, ab, ac, ad, ae, t, O int32
	var bb, bc, bd, af, ag, be, bf, d, ah, ai, aj, ak, bg, bh, al, c int32
	var am, P, an, ao, ap, bi, u, aq, bj, bk, bl, bm, ar, as, at, au int32
	var av, bn, aw, bo, ax, bp, bq, e, br, bs, bt, bu, ay, bv, bw, az int32
	var j, v, aA, aB, aC, aD, w, k, aE, aF, aG, aH, l, n, aI, x int32
	var y, z, A, aJ, aK, g, B, aL, aM, C, aN, aO, o, D, bx, by int32
	var bz, E, aP, aQ, F, aR, aS, aT, p int32
	var bA int64
	_, _ = a0, bz
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 26280
	aY = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+98397, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aT = m.G1
	Fn10864(m, aT+82481, 2009, aT+1359)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 26280
	bx = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, D+98397, b+32)
	a = m.M
	goto c
z:
	o = h + 2
	goto a
A:
	o = h + 3
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto B
	}
	a8 = m.G1
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+46945)
	a = m.M
	l = 0
	n = 2010
g:
	aI = m.G1
	Fn10864(m, aI+82481, n, aI+1359)
	a = m.M
	x = 0
	y = l
o:
	if y == 0 {
		g = x
		goto j
	}
	z = x
	A = y
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		g = z
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		g = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = z
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		p = g
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		p = g
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = g
	goto e
p:
	W = (2 - l2) & 3
	if W == 0 {
		N = l2
		goto D
	}
	K = l2
	L = b + 56 + l2<<2
	X = W
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a3 == 0 {
		o = K
		goto a
	}
	Y = K + 1
	Z = X + -1
	if Z != 0 {
		K = Y
		L = L + 4
		X = Z
		goto E
	}
	N = Y
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = N
	i = b + 56 + N<<2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a4 == 0 {
		o = h
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a5 != 0 {
		goto G
	}
	o = h + 1
	goto a
w:
	a1 = m.G1
	a2 = Fn11049(m, l3, R, b+64, b+56, l2, q, a1+82867)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aW = m.G1
	aX = Fn11049(m, l3, R, b+64, b+56, l2, q, aW+82867)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto n
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a6 == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a7 == 0 {
		goto A
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto F
	}
	goto f
B:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
L:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[173])))
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[174])))
	if O != bb {
		goto M
	}
	af = 24
N:
	ag = *(*int32)(unsafe.Add(a, uint32(t+af)))
	if ag == 0 {
		goto q
	}
	be = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ad, -2147483646, 0)
	a = m.M
	d = be
O:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aj = 2010
	if d != 0 {
		goto P
	}
	l = 0
	n = aj
	goto g
q:
	bf = m.Env.PyObject_VectorcallDict(m, t, ad, int32(-2147483646), int32(0))
	a = m.M
	d = bf
	goto O
M:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bc&8 == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)+28))
	af = bd
	goto N
P:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	al = 0
	c = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483646), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto l
	}
	P = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		ao = P
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto l
	}
	ao = an
R:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		l = al
		n = aj
		goto g
	}
	bi = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[176])))
	if c != u {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
T:
	z = u
	A = c
	goto C
S:
	bj = m.G33
	if c == bj {
		goto s
	}
	bk = m.G34
	if c == bk {
		goto s
	}
	bl = m.G5
	if c != bl {
		goto U
	}
s:
	bm = m.G33
	as = base.B2i32(c == bm)
V:
	if as != 0 {
		goto W
	}
	at = m.G34
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		w = at
		goto h
	}
	av = m.G34
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	x = av
	y = c
	goto o
U:
	ar = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ar {
		as = ar
		goto V
	}
	l = c
	n = 2013
	goto g
b:
	l = c
	n = 2015
	goto g
t:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
h:
	x = w
	y = c
	goto o
W:
	bn = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[177])))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ax == 0 {
		goto X
	}
	bp = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, s, aw)
	a = m.M
	e = bp
Y:
	if e == 0 {
		goto b
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[177])))
	bt = m.Env.PyObject_GetOptionalAttr(m, ac, bs, b+64)
	a = m.M
	if bt != 0 {
		goto Z
	}
	bu = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ay {
		goto aa
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay + 1
aa:
	bw = m.G5
	j = bw
ab:
	v = Fn11151(m, e, j)
	a = m.M
	if v == 0 {
		k = j
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		w = v
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		w = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = v
	goto h
X:
	bq = m.Env.PyObject_GetAttr(m, s, aw)
	a = m.M
	e = bq
	goto Y
Z:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az != 0 {
		j = az
		goto ab
	}
	k = 0
	goto t
}
func Fn11807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bV = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[178])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 24359
	bk = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	if -1 < l2 {
		goto E
	}
	aj = k + 7679
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if -1 < l2 {
		goto G
	}
	ak = k + 26280
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bl = m.G26
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, k+98397, b)
	a = m.M
a:
	bf = m.G1
	Fn11639(m, bf+24338, 1951, bf+3007)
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
	c = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[179])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 19215
	bq = m.G4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, ar+98657, b+32)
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
	Fn11639(m, a8+24338, O, a8+3007)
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
	bj = Fn11735(m, l3, l1+l2<<2, b+56, b+64, l2, R, bi+24359)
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
	aj = k + 7019
	goto F
G:
	ak = k + 99017
	goto H
J:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G23
	bv = m.G1
	if at == bu {
		goto P
	}
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[180])))
	bw = m.G18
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
	bA = Fn11804(m, h, aE, b+76, b+68, b+72, aD)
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
	bD = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, bC+62991, b+48)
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
	bx = m.G16
	if aA == bx {
		goto x
	}
	by = m.G22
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[181])))
	d = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, l, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ab = 1953
	if d == 0 {
		u = ab
		goto d
	}
	bI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[182])))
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
	bO = m.G33
	if g == bO {
		goto A
	}
	bP = m.G34
	if g == bP {
		goto A
	}
	bQ = m.G5
	if g != bQ {
		goto ac
	}
A:
	bR = m.G33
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
	bL = m.G12
	if ac == bL {
		goto f
	}
	bM = m.G11
	if ac != bM {
		goto ae
	}
	if d != s {
		goto f
	}
	t = 1
	goto g
ae:
	bN = m.G15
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
func Fn12355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 36930
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 26280
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+98397, b)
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
	Fn12298(m, aQ+36908, 116, aQ+3591)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 36930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 26280
	bp = m.G26
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+98397, b+32)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[185])))
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[186])))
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
	bd = m.G32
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
	c = Fn12293(m, o, ai, aj)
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
	be = m.G33
	if c == be {
		goto p
	}
	bf = m.G34
	if c == bf {
		goto p
	}
	bg = m.G5
	if c != bg {
		goto E
	}
p:
	bh = m.G33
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
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[185])))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[187])))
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
	bo = m.G32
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
	g = Fn12293(m, q, aC, aB)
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
	aZ = Fn12337(m, l3, Q, b+56, b+72, l2, u, aY+36930)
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
	aU = Fn12337(m, l3, Q, b+56, b+72, l2, u, aT+36930)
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
	Fn12298(m, aH+36908, 117, aH+3591)
	a = m.M
	d = 0
	goto b
B:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	a9 = m.G8
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ac, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn12295(m, I)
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
	bk = m.G8
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, at, bl)
	a = m.M
	if bm == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	au = Fn12295(m, L)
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
