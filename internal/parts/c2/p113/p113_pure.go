//go:build !arm64 && !amd64

package p113

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p112"
	"unsafe"
)

func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	bM = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 4968
	bc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ad = j + 6745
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
	af = j + 27635
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, j+124861, b)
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
	Fn996(m, ai+4934, 29, ai+4083)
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
	Fn996(m, aT+4934, h, aT+4083)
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
	aO = Fn986(m, q, aM, aN)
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
	bJ = m.Env.PyErr_Format(m, bI, bG+65850, b+32)
	a = m.M
	h = 33
	goto a
t:
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7])))
	L = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8])))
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
	Fn996(m, ax+4934, 31, ax+4083)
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
	Fn996(m, aw+4934, 31, aw+4083)
	a = m.M
	g = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	I = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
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
	i = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[2])))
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
	a5 = Fn1095(m, l3, l1+l2<<2, b+80, b+72, l2, B, a4+4968)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 4968
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 125320
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+124861, b+48)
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
	ad = j + 7219
	goto F
G:
	ae = 1
	goto H
I:
	af = j + 125320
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
	at = Fn1097(m, bx)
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
	aH = Fn999(m, L)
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
func Fn3625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bg, b, bh, I, J, Z, K, bi, bj, r, B, bk, bl, bm, C int32
	var aa, c, ab, s, bn, L, t, bo, ac, N, D, bp, bq, br, ad, ae int32
	var af, O, ag, bs, x, g, h, bt, ah, bu, ai, bv, bw, v, aj, bx int32
	var by, bz, ak, al, E, am, an, ao, ap, aq, ar, P, as, bA, at, bB int32
	var bC, d, y, Q, au, av, bD, aw, bE, ax, bF, bG, f, bH, ay, bI int32
	var az, bJ, bK, w, aA, aB, bL, bM, u, aC, aD, aE, aF, aG, aH, bN int32
	var aI, bO, aJ, bP, bQ, aK, aL, aM, aN, bR, aO, bS, aP, bT, bU, R int32
	var S, aQ, aR, T, aS, aT, U, aU, aV, aW, V, i, j, k, l, F int32
	var aX, aY, e, n, o, z, G, aZ, a0, H, a1, a2, a3, a4, a5, W int32
	var a6, a7, a8, a9, ba, bb, X, bc, p, q, bd, be, bf, A int32
	var bV int64
	_, _ = bm, br
	Y = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	bh = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	if l3 == Y {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 61084
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125320
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, D+124861, b)
	a = m.M
a:
	bf = m.G1
	Fn3457(m, bf+61067, 222, bf+4472)
	a = m.M
	A = 0
c:
	m.G0 = b + 80
	return A
p:
	bt = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[10])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ai == 0 {
		goto B
	}
	bv = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	v = bv
C:
	if v != 0 {
		goto D
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	bx = m.G4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn3456(m, s, by)
	a = m.M
	if bz != 0 {
		goto E
	}
	Fn3459(m, s, g, x, h)
	a = m.M
	ak = 0
	e = ak
	n = ak
	o = aj
	z = 226
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if e == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto e
	}
	W = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		a7 = W
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6
F:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if n == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	bb = m.G1
	Fn3457(m, bb+61067, z, bb+4472)
	a = m.M
	X = 0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bc == X {
		A = X
		goto c
	}
	p = bc
	q = X
b:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		A = q
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		A = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	A = q
	goto c
G:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
I:
	bs = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	x = t
	g = O
	h = bs
	goto p
J:
	if r == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
k:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(s)+92))
	L = bn
K:
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if t == 0 {
		goto L
	}
	bo = m.G5
	if t != bo {
		goto G
	}
L:
	ac = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ac != 0 {
		L = ac
		goto K
	}
	N = 0
	x = N
	g = N
	h = N
	goto p
n:
	if l2 != 1 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto k
o:
	K = 0
	bi = m.G1
	bj = Fn3584(m, l3, l1+l2<<2, b+56, K, b+52, l2, I, bi+61084, K)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj < K {
		goto J
	}
	if l2 != 0 {
		c = r
		goto k
	}
	if r != 0 {
		c = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 61084
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125320
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, B+124861, b+32)
	a = m.M
	goto a
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto o
B:
	bw = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	v = bw
	goto C
E:
	P = m.G1
	Fn3457(m, P+61067, 226, P+4472)
	a = m.M
	Fn3458(m, s, b+76, b+72, b+68)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[11])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if at == 0 {
		goto O
	}
	bB = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	d = bB
P:
	y = 228
	Q = 0
	if d != 0 {
		goto Q
	}
	au = 0
	i = au
	j = au
	k = Q
	l = y
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, s, g, x, h)
	a = m.M
	if F == 0 {
		e = i
		n = j
		o = k
		z = l
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		e = i
		n = j
		o = k
		z = l
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		e = i
		n = j
		o = k
		z = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = i
	n = j
	o = k
	z = l
	goto d
D:
	al = *(*int32)(unsafe.Add(a, uint32(s)+92))
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = x
	if E == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		p = c
		q = v
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		p = c
		q = v
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		p = c
		q = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = c
	q = v
	goto b
O:
	bC = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	d = bC
	goto P
Q:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
R:
	bD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[12])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ax == 0 {
		goto S
	}
	bF = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	f = bF
T:
	if f != 0 {
		goto U
	}
	i = d
	j = 0
	k = Q
	l = y
	goto f
S:
	bG = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	f = bG
	goto T
U:
	bH = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[13])))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if az == 0 {
		goto V
	}
	bJ = m.T0[az].(func(*base.Module, int32, int32) int32)(m, f, ay)
	a = m.M
	w = bJ
W:
	if w == 0 {
		i = d
		j = f
		k = Q
		l = y
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bM, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if u == 0 {
		aW = y
		goto u
	}
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[10])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+76))
	if aJ == 0 {
		goto X
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, u)
	a = m.M
	aK = bP
Y:
	aL = 0
	if aL <= aK {
		goto Z
	}
	i = 0
	j = aL
	k = u
	l = y
	goto f
V:
	bK = m.Env.PyObject_GetAttr(m, f, ay)
	a = m.M
	w = bK
	goto W
u:
	V = 0
	i = V
	j = V
	k = V
	l = aW
	goto f
X:
	bQ = m.Env.PyObject_SetAttr(m, c, aI, u)
	a = m.M
	aK = bQ
	goto Y
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	bR = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[10])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aP == 0 {
		goto aa
	}
	bT = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	R = bT
ab:
	if R != 0 {
		goto ac
	}
	aW = 229
	goto u
aa:
	bU = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	R = bU
	goto ab
ac:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	Fn3459(m, s, g, x, h)
	a = m.M
	p = c
	q = R
	goto b
}
func Fn3682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bi, b, bj, Q, R, ab, S, bk, bl, l, z, bm, bn, bo, A int32
	var ac, f, bp, ad, bq, ae, br, B, bs, bt, bu, af, ag, bv, n, ah int32
	var bw, T, bx, t, ai, aj, by, bz, bA, ak, p, al, am, an, ao, bB int32
	var C, bC, ap, bD, bE, d, aq, bF, bG, ar, as, at, D, bH, au, bI int32
	var E, U, F, G, av, c, H, u, i, o, bJ, bK, aw, bL, V, ax int32
	var W, ay, X, az, Y, aA, aB, bM, bN, bO, aC, aD, aE, aF, aG, e int32
	var aH, aI, aJ, aK, aL, bP, bQ, h, aM, aN, aO, bR, bS, bT, bU, aP int32
	var aQ, aR, aS, bV, aT, bW, aU, bX, aV, bY, bZ, b0, aW, b1, b2, g int32
	var aX, aY, b3, b4, aZ, a0, a1, Z, a2, a3, a4, a5, a6, a7, q, v int32
	var w, x, a8, a9, I, J, K, ba, bb, j, k, bc, L, N, r, O int32
	var bd, be, s, P, bf, bg, bh, y int32
	var b5 int64
	_, _ = bo, bu
	aa = 0
	bi = m.G0
	b = bi - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bj = m.G1
	b5 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	if l3 == aa {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 59489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 125320
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, B+124861, b)
	a = m.M
b:
	bh = m.G1
	Fn3457(m, bh+59472, 511, bh+4472)
	a = m.M
	y = 0
c:
	m.G0 = b + 64
	return y
m:
	if n != 0 {
		goto G
	}
	j = 0
	k = 514
a:
	bc = m.G1
	Fn3457(m, bc+59472, k, bc+4472)
	a = m.M
	L = j
	N = 0
n:
	if L == 0 {
		s = N
		goto o
	}
	r = L
	O = N
f:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = O
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		y = s
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		y = s
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		y = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	y = s
	goto c
H:
	bv = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	n = bv
	goto m
I:
	if l == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	bp = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ae == 0 {
		goto H
	}
	br = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	n = br
	goto m
k:
	if l2 != 1 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	f = A
	goto g
l:
	S = 0
	bk = m.G1
	bl = Fn3584(m, l3, l1+l2<<2, b+56, S, b+52, l2, Q, bk+59489, S)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bl < S {
		goto I
	}
	if l2 != 0 {
		f = l
		goto g
	}
	if l != 0 {
		f = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 59489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+124861, b+32)
	a = m.M
	goto b
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto l
G:
	ah = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[15])))
	T = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bw, T, bx)
	a = m.M
	if t == 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		p = t
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	p = t
q:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if n != p {
		goto M
	}
	bC = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[17])))
	if C == 0 {
		goto N
	}
	bD = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	d = bD
O:
	if d != 0 {
		goto P
	}
	j = 0
	k = 516
	goto a
t:
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		j = J
		k = K
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		j = J
		k = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	j = J
	k = K
	goto a
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if v == 0 {
		j = w
		k = x
		goto a
	}
	I = v
	J = w
	K = x
	goto t
v:
	q = a5
	v = 0
	w = a6
	x = a7
	goto d
w:
	a5 = n
	a6 = 0
	a7 = 514
	goto v
L:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Q
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, aj, bz)
	a = m.M
	if bA == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ak = Fn3476(m, T)
	a = m.M
	if ak == 0 {
		goto w
	}
	p = ak
	goto q
M:
	b0 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[12])))
	if C == 0 {
		goto R
	}
	b1 = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f, aW)
	a = m.M
	g = b1
S:
	aX = 520
	if g != 0 {
		goto T
	}
	j = 0
	k = aX
	goto a
N:
	bE = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	d = bE
	goto O
P:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G14
	if aq == bF {
		goto U
	}
	bG = m.G13
	if aq != bG {
		goto V
	}
U:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar <= 1073741823 {
		goto W
	}
	c = d
	H = 0
	u = 0
h:
	i = 0
	o = H
X:
	if u != 0 {
		goto Y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G14
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ != bK {
		goto Z
	}
	if aw <= o {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bL+o<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if ax < 1073741824 {
		X = V
		az = ax
		goto x
	}
	Y = V
y:
	e = Y
	aH = o + 1
aa:
	if i == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
ab:
	aL = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	h = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aO = 517
	if h != 0 {
		goto ac
	}
	q = c
	v = 0
	w = e
	x = aO
	goto d
A:
	if 1073741823 < U {
		c = E
		H = F
		u = G
		goto h
	}
	av = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		c = E
		H = F
		u = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = E
	H = F
	u = G
	goto h
V:
	D = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if D != 0 {
		goto ad
	}
	I = d
	J = 0
	K = 516
	goto t
W:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	at = 0
	E = d
	U = as
	F = at
	G = at
	goto A
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bH)+112))
	if au == 0 {
		q = D
		v = d
		w = 0
		x = 516
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D
	U = bI
	F = -1
	G = au
	goto A
ae:
	bV = m.G18
	aT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aT {
		goto af
	}
	bW = m.G18
	*(*int32)(unsafe.Add(a, uint32(bW))) = aT + 1
af:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = m.G18
	if aU <= 1073741823 {
		goto ag
	}
	r = e
	O = bX
	goto f
e:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		L = i
		N = aE
		goto n
	}
	aG = m.G17
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	L = i
	N = aG
	goto n
Y:
	aA = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aA != 0 {
		e = aA
		aH = o
		goto aa
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto e
	}
	bM = m.G25
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = Fn3495(m, aB, bN)
	a = m.M
	if bO != 0 {
		goto ah
	}
	a5 = c
	a6 = i
	a7 = 516
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
	Y = X
	goto y
Z:
	if aw <= o {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16+o<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		Y = W
		goto y
	}
	X = W
	az = ay
	goto x
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ac:
	bR = m.G18
	if h == bR {
		goto C
	}
	bS = m.G17
	if h == bS {
		goto C
	}
	bT = m.G5
	if h != bT {
		goto ai
	}
C:
	bU = m.G18
	aQ = base.B2i32(h == bU)
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if aQ == 0 {
		i = e
		o = aH
		goto X
	}
	goto ae
ai:
	aP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aP {
		aQ = aP
		goto aj
	}
	q = c
	v = h
	w = e
	x = aO
	goto d
ag:
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	bY = m.G18
	if aV != 0 {
		r = e
		O = bY
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bZ = m.G18
	r = e
	O = bZ
	goto f
R:
	b2 = m.Env.PyObject_GetAttr(m, f, aW)
	a = m.M
	g = b2
	goto S
T:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aZ = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483646), aZ)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto j
	}
	Z = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		a3 = Z
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2
al:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if a0 != 0 {
		s = a0
		goto o
	}
	j = aZ
	k = aX
	goto a
}
func Fn4273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 109905
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 125320
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, x+124861, c)
	a = m.M
a:
	aQ = m.G1
	Fn4121(m, aQ+109898, 422, aQ+3506)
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
	Fn4106(m, r)
	a = m.M
	Fn4106(m, p)
	a = m.M
	Fn4106(m, s)
	a = m.M
	aJ = m.G1
	Fn4121(m, aJ+109898, q, aJ+3506)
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
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[22])))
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
	aU = Fn4214(m, l3, l1+l2<<2, c+64, c+60, l2, D, aT+109905)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 109905
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u + 125320
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124861, c+32)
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
	ac = Fn4274(m, b, a6)
	a = m.M
	if ac < 0 {
		goto k
	}
	if ac != 0 {
		goto e
	}
	a7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[24])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[23])))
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
	n = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[25])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[23])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[26])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[27])))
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
	B = Fn4261(m, c+64, 3, b0+b1+1, at<<(uint(au)%32)>>(uint(av)%32)+int32(uint32(at)>>(uint(aw)%32))&ax|(as<<(uint(au)%32)>>(uint(av)%32)+int32(uint32(as)>>(uint(aw)%32))&ax))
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[26])))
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
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aW, b, aX, A, B, H, aY, aZ, j, r, a0, a1, a2, s, I int32
	var c, J, K, a3, a4, f, L, N, O, P, Q, a5, a6, a7, a8, a9 int32
	var t, ba, bb, bc, R, S, bd, be, d, T, U, V, W, bf, bg, o int32
	var X, C, Y, Z, aa, ab, D, bh, bi, g, ac, ad, ae, af, ag, ah int32
	var bj, bk, bl, bm, bn, bo, bp, e, ai, aj, ak, al, bq, br, am, p int32
	var an, E, ao, ap, aq, ar, as, bs, bt, at, h, au, av, bu, bv, aw int32
	var u, ax, bw, bx, by, bz, ay, v, az, aA, aB, aC, aD, aE, aF, w int32
	var x, y, aG, aH, aI, aJ, F, k, l, n, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, i, z, aU, aV, q int32
	var bA int64
	_, _, _, _ = a2, a9, bc, bn
	G = 0
	aW = m.G0
	b = aW - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	aX = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	if l3 == G {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 52439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125320
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+124861, b+32)
	a = m.M
a:
	aQ = m.G1
	Fn4121(m, aQ+52421, 1664, aQ+3506)
	a = m.M
	q = 0
c:
	m.G0 = b + 112
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if z == 0 {
		q = i
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		q = i
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = i
	goto c
n:
	i = 0
	goto b
o:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aT = m.G1
	Fn4121(m, aT+52421, 1665, aT+3506)
	a = m.M
	goto n
f:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if n == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if k == 0 {
		i = l
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		i = l
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		i = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = l
	goto b
r:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aJ = m.G1
	Fn4121(m, aJ+52421, 1666, aJ+3506)
	a = m.M
	F = 0
	k = F
	l = F
	n = F
	goto f
d:
	aG = m.G1
	Fn4121(m, aG+52421, y, aG+3506)
	a = m.M
	k = w
	l = 0
	n = x
	goto f
h:
	w = h
	x = p
	y = 1668
	goto d
t:
	k = h
	l = aF
	n = p
	goto f
u:
	aE = m.G1
	Fn4121(m, aE+52421, 1665, aE+3506)
	a = m.M
	goto n
D:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[30])))
	d = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, be)
	a = m.M
	if d == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto v
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
E:
	W = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	o = m.Env.PyObject_VectorcallMethod(m, bg, b+96, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto i
	}
	C = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		Z = C
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y
F:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if o == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
G:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bi, b+96, int32(-2147483647), D)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto w
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ae = 1666
	if g != 0 {
		goto H
	}
	w = 0
	x = D
	y = ae
	goto d
I:
	if j == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
J:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a4, b+96, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if f == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if P == 0 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q != 0 {
		goto D
	}
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = m.G1
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, a6+65850, b)
	a = m.M
	goto o
l:
	if l2 != 1 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	c = s
	goto j
m:
	aY = m.G1
	aZ = Fn4214(m, l3, l1+l2<<2, b+96, b+92, l2, A, aY+52439)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aZ < 0 {
		goto I
	}
	if l2 != 0 {
		c = j
		goto j
	}
	if j != 0 {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 52439
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 125320
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, r+124861, b+64)
	a = m.M
	goto a
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	goto m
H:
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if ag == 0 {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah != 0 {
		goto O
	}
N:
	bj = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = m.G1
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, bk+65850, b+16)
	a = m.M
	goto r
O:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[30])))
	e = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, bp)
	a = m.M
	if e == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto y
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
P:
	al = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	am = 0
	p = m.Env.PyObject_VectorcallMethod(m, br, b+96, int32(-2147483646), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto k
	}
	E = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ap = E
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ar = 0
	if p == ar {
		w = ar
		x = am
		y = ae
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	at = 0
	h = m.Env.PyObject_VectorcallMethod(m, bt, b+96, int32(-2147483645), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if h == 0 {
		w = at
		x = p
		y = 1667
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G14
	if bu != bv {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw <= u {
		goto A
	}
	if u <= aw>>1 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bw+u<<2))) = h
e:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		aF = aB
		goto t
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	aF = aD
	goto t
S:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ay = 0
	v = m.Env.PyObject_VectorcallMethod(m, bz, b+96, int32(-2147483646), ay)
	a = m.M
	if v == ay {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
A:
	bx = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= bx {
		goto e
	}
	goto h
	goto h
}
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aX, b, aY, H, I, R, aZ, a0, n, y, a1, a2, a3, z, S int32
	var c, a4, T, a5, U, a6, A, a7, a8, a9, V, W, ba, f, X, bb int32
	var bc, Y, bd, Z, be, bf, bg, bh, h, aa, ab, bi, ac, bj, ad, bk int32
	var bl, e, bm, bn, ae, bo, af, bp, bq, br, bs, d, B, ag, bt, bu int32
	var bv, bw, ah, bx, J, by, t, ai, aj, bz, bA, bB, ak, al, bC, bD int32
	var g, am, an, bE, bF, ao, C, ap, bG, bH, bI, bJ, D, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, i, bK, bL, K, L, aA, aB, aC, aD int32
	var s, u, aE, aF, bM, bN, v, aG, aH, aI, aJ, E, N, aK, aL, j int32
	var k, aM, O, w, F, aN, aO, aP, P, o, p, aQ, aR, q, r, aS int32
	var aT, l, G, aU, aV, aW, x int32
	var bO int64
	_, _ = a3, a9
	Q = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aY = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == Q {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 52375
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 125320
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+124861, b)
	a = m.M
b:
	aW = m.G1
	Fn4121(m, aW+52357, 1671, aW+3506)
	a = m.M
	x = 0
c:
	m.G0 = b + 80
	return x
l:
	if f != 0 {
		goto C
	}
	X = m.G1
	Fn4121(m, X+52357, 1672, X+3506)
	a = m.M
	l = 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = l
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		x = l
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		x = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = l
	goto c
D:
	ba = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	f = ba
	goto l
E:
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
g:
	a4 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[35])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if U == 0 {
		goto D
	}
	a6 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	f = a6
	goto l
j:
	if l2 != 1 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto g
k:
	aZ = m.G1
	a0 = Fn4214(m, l3, l1+l2<<2, b+64, b+60, l2, H, aZ+52375)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a0 < 0 {
		goto E
	}
	if l2 != 0 {
		c = n
		goto g
	}
	if n != 0 {
		c = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 52375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+124861, b+32)
	a = m.M
	goto b
A:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto k
C:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bc = m.G14
	if bb != bc {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Y <= bd>>1 {
		goto I
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be+Z<<2)))
	h = bf
m:
	if h != 0 {
		goto J
	}
	O = 1672
	w = f
	F = 0
n:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	aP = m.G1
	Fn4121(m, aP+52357, O, aP+3506)
	a = m.M
	P = 0
	if h == P {
		q = F
		r = P
		goto h
	}
	o = F
	p = P
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		q = o
		r = p
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		q = o
		r = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = o
	r = p
h:
	if q == 0 {
		l = r
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		l = r
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		l = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto d
H:
	bh = Fn4335(m, f)
	a = m.M
	h = bh
	goto m
I:
	bg = Fn4334(m, f)
	a = m.M
	h = bg
	goto m
J:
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
	bi = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[35])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ad == 0 {
		goto K
	}
	bk = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	e = bk
L:
	if e != 0 {
		goto M
	}
	j = 1673
	k = 0
a:
	aM = m.G1
	Fn4121(m, aM+52357, j, aM+3506)
	a = m.M
	o = k
	p = 0
	goto e
K:
	bl = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	e = bl
	goto L
M:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G14
	if bm != bn {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ae <= bo>>1 {
		goto O
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+af<<2)))
	d = bq
q:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto P
	}
	if 1073741823 < B {
		goto r
	}
	ag = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bu = m.G27
	if bt != bu {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G27
	if bv == bw {
		goto R
	}
Q:
	ah = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bx, J, by)
	a = m.M
	if t == 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		i = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai + 1
	i = t
s:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = m.G12
	if bK == bL {
		goto T
	}
	s = 0
	u = i
	aE = b + 68
	aF = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	v = Fn4130(m, u, aE, aF)
	a = m.M
	if s == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	E = 1675
	if v == 0 {
		j = E
		k = d
		goto a
	}
	N = 0
	Fn4169(m, v, N, N, N)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		j = E
		k = d
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		j = E
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = E
	k = d
	goto a
N:
	bs = Fn4335(m, e)
	a = m.M
	d = bs
	goto q
O:
	br = Fn4334(m, e)
	a = m.M
	d = br
	goto q
P:
	if 1073741823 < B {
		goto u
	}
	ax = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ay = m.G1
	Fn4121(m, ay+52357, 1673, ay+3506)
	a = m.M
	az = 0
	o = az
	p = az
	goto e
R:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bD, b+64, int32(-2147483645), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if g != 0 {
		goto W
	}
	j = 1676
	k = d
	goto a
S:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto w
	}
	bz = m.G22
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aj, bA)
	a = m.M
	if bB != 0 {
		goto X
	}
	j = 1675
	k = d
	goto a
w:
	ak = Fn4134(m, J)
	a = m.M
	if ak != 0 {
		i = ak
		goto s
	}
	j = 1675
	k = d
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
W:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G14
	if bE != bF {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao <= C {
		goto x
	}
	if C <= ao>>1 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bG+C<<2))) = g
f:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto y
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		o = d
		p = au
		goto e
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	o = d
	p = aw
	goto e
Y:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, bJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	if D != 0 {
		goto aa
	}
	O = 1676
	w = g
	F = d
	goto n
x:
	bH = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= bH {
		goto f
	}
	O = 1676
	w = g
	F = d
	goto n
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto f
T:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + 1
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	s = L
	u = K
	aE = b + 64
	aF = 2
	goto U
}
func Fn4430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 72488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 125320
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, s+124861, b)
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
	Fn4121(m, ay+72481, 1904, ay+3506)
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
	Fn4121(m, aZ+72481, h, aZ+3506)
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
	g = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[45])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[36])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[44])))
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
	q = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[42])))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	bs = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[43])))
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
	bd = Fn4214(m, l3, l1+l2<<2, b+96, b+64, l2, D, bc+72488)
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
	l = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[42])))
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
	n = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 72488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, o+124861, b+32)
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
	aA = Fn4134(m, P)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[46])))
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
func Fn5971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, V, bc, w, W, G, X, H, Y, bd, be, I, Z, J, aa int32
	var x, bf, bg, bh, bi, bj, ab, K, L, ac, bk, ad, ae, N, q, r int32
	var bl, bm, bn, bo, af, bp, ag, bq, f, br, ah, bs, bt, c, ai, bu int32
	var O, bv, s, aj, ak, bw, bx, by, al, g, bz, am, bA, an, bB, bC int32
	var h, P, ao, ap, bD, aq, bE, ar, bF, bG, y, as, at, i, au, bH int32
	var bI, Q, d, av, aw, bJ, bK, ax, ay, az, bL, z, R, aA, o, e int32
	var aB, aC, aD, aE, bM, aF, bN, bO, S, aG, bP, bQ, bR, bS, aH, aI int32
	var A, aJ, aK, aL, aM, aN, T, U, aO, aP, aQ, aR, aS, j, k, l int32
	var n, aT, aU, aV, aW, aX, aY, aZ, a0, t, a1, p, B, a2, a3, C int32
	var a4, a5, u, D, bT, bU, bV, E, a6, a7, F, a8, a9, ba, v int32
	var bW int64
	_, _ = bh, bV
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bW = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 113940
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+124861, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	ba = m.G1
	Fn5700(m, ba+113889, 493, ba+3818)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 113940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+124861, b+32)
	a = m.M
	goto c
H:
	u = q + 2
	goto a
I:
	u = q + 3
	goto a
f:
	bp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[49])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ah == 0 {
		goto J
	}
	bs = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bs
K:
	if c != 0 {
		goto L
	}
	t = 493
g:
	a1 = m.G1
	Fn5700(m, a1+113889, t, a1+3818)
	a = m.M
	p = 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		v = p
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		v = p
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = p
	goto e
q:
	ab = (2 - l2) & 3
	if ab == 0 {
		N = l2
		goto M
	}
	K = l2
	L = b + 72 + l2<<2
	ac = ab
N:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if bk == 0 {
		u = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		K = ad
		L = L + 4
		ac = ae
		goto N
	}
	N = ad
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = N
	r = b + 72 + N<<2
O:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if bl == 0 {
		u = q
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bm != 0 {
		goto P
	}
	u = q + 1
	goto a
E:
	bi = m.G1
	bj = Fn5903(m, l3, W, b+56, b+72, l2, w, bi+113940)
	a = m.M
	if bj < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bd = m.G1
	be = Fn5903(m, l3, W, b+56, b+72, l2, w, bd+113940)
	a = m.M
	if be < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
P:
	bn = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bn == 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bo == 0 {
		goto I
	}
	af = q + 4
	if af != 2 {
		q = af
		r = r + 16
		goto O
	}
	goto f
J:
	bt = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bt
	goto K
L:
	ai = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[50])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[51])))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, O, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		g = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	g = s
r:
	bz = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[52])))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if an == 0 {
		goto V
	}
	bB = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	h = bB
W:
	P = 494
	if h == 0 {
		aO = g
		aP = P
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[53])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ar == 0 {
		goto X
	}
	bF = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	y = bF
Y:
	if y != 0 {
		goto Z
	}
	aQ = h
	aR = 0
	aS = P
aa:
	j = aQ
	k = aR
	l = 0
	n = aS
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if l == 0 {
		t = n
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		t = n
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		t = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = n
	goto g
s:
	aQ = 0
	aR = aO
	aS = aP
	goto aa
v:
	aO = 0
	aP = 494
	goto s
U:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ab
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ak, bx)
	a = m.M
	if by == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	al = Fn5703(m, O)
	a = m.M
	if al == 0 {
		goto v
	}
	g = al
	goto r
V:
	bC = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	h = bC
	goto W
X:
	bG = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	y = bG
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		aN = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Q = 0
	d = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483646), Q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if d != 0 {
		goto ad
	}
	j = i
	k = 0
	l = Q
	n = P
	goto b
m:
	j = T
	k = U
	l = 0
	n = 493
	goto b
x:
	T = 0
	U = aN
	goto m
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G13
	if bJ != bK {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto af
	}
	o = d
n:
	e = m.Env.PyNumber_Add(m, i, o)
	a = m.M
	if e != 0 {
		goto ag
	}
	j = i
	k = 0
	l = o
	n = 493
	goto b
z:
	if 1073741823 < R {
		o = z
		goto n
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		o = z
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = z
	goto n
ae:
	az = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if az != 0 {
		goto ah
	}
	j = i
	k = d
	l = Q
	n = 493
	goto b
af:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	z = d
	R = ay
	goto z
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	z = az
	R = bL
	goto z
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+64))
	if aF == 0 {
		goto ai
	}
	bN = m.G1
	bO = m.Env.Py_EnterRecursiveCall(m, bN+12782)
	a = m.M
	if bO != 0 {
		aN = e
		goto x
	}
	S = 0
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, e, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		A = aG
		goto C
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		T = S
		U = e
		goto m
	}
	bQ = m.G1
	bR = m.G20
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+51519)
	a = m.M
	T = S
	U = e
	goto m
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto D
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		p = A
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		p = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto i
ai:
	aH = 0
	aI = m.Env.PyObject_Call(m, c, e, aH)
	a = m.M
	if aI != 0 {
		A = aI
		goto C
	}
	j = 0
	k = e
	l = aH
	n = 493
	goto b
}
func Fn5972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, V, bc, w, W, G, X, H, Y, bd, be, I, Z, J, aa int32
	var x, bf, bg, bh, bi, bj, ab, K, L, ac, bk, ad, ae, N, q, r int32
	var bl, bm, bn, bo, af, bp, ag, bq, f, br, ah, bs, bt, c, ai, bu int32
	var O, bv, s, aj, ak, bw, bx, by, al, g, bz, am, bA, an, bB, bC int32
	var h, P, ao, ap, bD, aq, bE, ar, bF, bG, y, as, at, i, au, bH int32
	var bI, Q, d, av, aw, bJ, bK, ax, ay, az, bL, z, R, aA, o, e int32
	var aB, aC, aD, aE, bM, aF, bN, bO, S, aG, bP, bQ, bR, bS, aH, aI int32
	var A, aJ, aK, aL, aM, aN, T, U, aO, aP, aQ, aR, aS, j, k, l int32
	var n, aT, aU, aV, aW, aX, aY, aZ, a0, t, a1, p, B, a2, a3, C int32
	var a4, a5, u, D, bT, bU, bV, E, a6, a7, F, a8, a9, ba, v int32
	var bW int64
	_, _ = bh, bV
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bW = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 113111
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+124861, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	ba = m.G1
	Fn5700(m, ba+113060, 496, ba+3818)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 113111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 27635
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+124861, b+32)
	a = m.M
	goto c
H:
	u = q + 2
	goto a
I:
	u = q + 3
	goto a
f:
	bp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[49])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ah == 0 {
		goto J
	}
	bs = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	c = bs
K:
	if c != 0 {
		goto L
	}
	t = 496
g:
	a1 = m.G1
	Fn5700(m, a1+113060, t, a1+3818)
	a = m.M
	p = 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		v = p
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		v = p
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = p
	goto e
q:
	ab = (2 - l2) & 3
	if ab == 0 {
		N = l2
		goto M
	}
	K = l2
	L = b + 72 + l2<<2
	ac = ab
N:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if bk == 0 {
		u = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		K = ad
		L = L + 4
		ac = ae
		goto N
	}
	N = ad
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = N
	r = b + 72 + N<<2
O:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if bl == 0 {
		u = q
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bm != 0 {
		goto P
	}
	u = q + 1
	goto a
E:
	bi = m.G1
	bj = Fn5903(m, l3, W, b+56, b+72, l2, w, bi+113111)
	a = m.M
	if bj < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	bd = m.G1
	be = Fn5903(m, l3, W, b+56, b+72, l2, w, bd+113111)
	a = m.M
	if be < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto p
P:
	bn = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bn == 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bo == 0 {
		goto I
	}
	af = q + 4
	if af != 2 {
		q = af
		r = r + 16
		goto O
	}
	goto f
J:
	bt = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	c = bt
	goto K
L:
	ai = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[50])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[51])))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, O, bv)
	a = m.M
	if s == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		g = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	g = s
r:
	bz = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[52])))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if an == 0 {
		goto V
	}
	bB = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	h = bB
W:
	P = 497
	if h == 0 {
		aO = g
		aP = P
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[55])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ar == 0 {
		goto X
	}
	bF = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	y = bF
Y:
	if y != 0 {
		goto Z
	}
	aQ = h
	aR = 0
	aS = P
aa:
	j = aQ
	k = aR
	l = 0
	n = aS
b:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if l == 0 {
		t = n
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		t = n
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		t = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = n
	goto g
s:
	aQ = 0
	aR = aO
	aS = aP
	goto aa
v:
	aO = 0
	aP = 497
	goto s
U:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto ab
	}
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ak, bx)
	a = m.M
	if by == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	al = Fn5703(m, O)
	a = m.M
	if al == 0 {
		goto v
	}
	g = al
	goto r
V:
	bC = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	h = bC
	goto W
X:
	bG = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	y = bG
	goto Y
Z:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		aN = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Q = 0
	d = m.Env.PyObject_VectorcallMethod(m, bI, b+56, int32(-2147483646), Q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if d != 0 {
		goto ad
	}
	j = i
	k = 0
	l = Q
	n = P
	goto b
m:
	j = T
	k = U
	l = 0
	n = 496
	goto b
x:
	T = 0
	U = aN
	goto m
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G13
	if bJ != bK {
		goto ae
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto af
	}
	o = d
n:
	e = m.Env.PyNumber_Add(m, i, o)
	a = m.M
	if e != 0 {
		goto ag
	}
	j = i
	k = 0
	l = o
	n = 496
	goto b
z:
	if 1073741823 < R {
		o = z
		goto n
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		o = z
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = z
	goto n
ae:
	az = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if az != 0 {
		goto ah
	}
	j = i
	k = d
	l = Q
	n = 496
	goto b
af:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	z = d
	R = ay
	goto z
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	z = az
	R = bL
	goto z
ag:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+64))
	if aF == 0 {
		goto ai
	}
	bN = m.G1
	bO = m.Env.Py_EnterRecursiveCall(m, bN+12782)
	a = m.M
	if bO != 0 {
		aN = e
		goto x
	}
	S = 0
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, e, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		A = aG
		goto C
	}
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP != 0 {
		T = S
		U = e
		goto m
	}
	bQ = m.G1
	bR = m.G20
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.Env.PyErr_SetString(m, bS, bQ+51519)
	a = m.M
	T = S
	U = e
	goto m
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto D
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		p = A
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		p = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	goto i
ai:
	aH = 0
	aI = m.Env.PyObject_Call(m, c, e, aH)
	a = m.M
	if aI != 0 {
		A = aI
		goto C
	}
	j = 0
	k = e
	l = aH
	n = 496
	goto b
}
func Fn7007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6899(m, l0)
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
	Fn7001(m)
	a = m.M
	Fn6885(m, bO+35888, 60, bO+2570)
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
	cI = Fn7000(m)
	a = m.M
	if cI != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	bA = m.G1
	if n != 0 {
		goto M
	}
	bB = 27635
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA + bB
	cJ = m.G9
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bA+53039, b+48)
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
	cB = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[56])))
	cC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cD = m.G27
	if cC == cD {
		j = N
		goto P
	}
	bk = Fn7008(m, N, cB)
	a = m.M
	if bk == 0 {
		goto w
	}
	j = bk
P:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[57])))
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
	O = Fn7005(m, b+68, 3, cG+cH+1, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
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
	b6 = Fn6911(m, aG, b5)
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
	m.Env.PyErr_SetString(m, bU, bS+36591)
	a = m.M
	goto a
V:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = au + 117444
		bV = m.G41
		bW = *(*int32)(unsafe.Add(a, uint32(bV)))
		bX = m.Env.PyErr_Format(m, bW, au+9038, b)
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
	cd = m.Env.PyErr_Format(m, cc, ca+124945, b+16)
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
	aW = 27635
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + aW
	ce = m.G9
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aV+53039, b+32)
	a = m.M
	R = al
	goto e
ac:
	aW = 125320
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
	cj = Fn6999(m, ci)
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[56])))
	cy = m.Env.PyObject_Format(m, i, cx)
	a = m.M
	e = cy
	goto i
M:
	bB = 125320
	goto N
}
func Fn7425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bT = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 16263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27635
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, A+124861, b)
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
	Fn7353(m, be+16237, 102, be+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 16263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27635
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+124861, b+32)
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
	bn = Fn7404(m, l3, ah, b+64, S, b+80, l2, z, bm+16263, S)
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
	bi = Fn7404(m, l3, ah, b+64, P, b+80, l2, z, bh+16263, P)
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
	bD = Fn7418(m, f, bC)
	a = m.M
	if bD != 0 {
		goto V
	}
	Fn7419(m, f, d, s, c)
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
	Fn7353(m, a4+16237, w, a4+2057)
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
	Fn7353(m, ab+16237, 104, ab+2057)
	a = m.M
	Fn7426(m, f, b+64, b+92, b+88)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[60])))
	g = Fn7342(m, bE)
	a = m.M
	if g != 0 {
		goto Y
	}
	u = 0
	v = D
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn7419(m, f, d, s, c)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[61])))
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
	Fn7419(m, f, d, s, c)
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
	Fn7422(m, bM, bN, bO, bP)
	a = m.M
	Fn7419(m, f, d, s, c)
	a = m.M
	w = 108
	goto h
}
func Fn7604(m *base.Module, l0 int32, l1 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[63])))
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
	Fn7487(m, bm+37288, u, bm+1676)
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
	Q = Fn7494(m, P)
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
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
	s = Fn7484(m, z, az, aA)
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
	bF = Fn7585(m, p, k)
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
	Fn7487(m, I+37288, 186, I+1676)
	a = m.M
	Fn7586(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[65])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 188
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12782)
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
	W = Fn7494(m, V)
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
	aY = Fn7494(m, ac)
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
	Fn7520(m, B, t, t, t)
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
	m.Env.PyErr_SetString(m, bZ, bX+51519)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn7605(m *base.Module, l0 int32, l1 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[66])))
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
	Fn7487(m, bm+37233, u, bm+1676)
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
	Q = Fn7494(m, P)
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[66])))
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
	s = Fn7484(m, z, az, aA)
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
	bF = Fn7585(m, p, k)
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
	Fn7487(m, I+37233, 196, I+1676)
	a = m.M
	Fn7586(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[67])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 198
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12782)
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
	W = Fn7494(m, V)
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
	aY = Fn7494(m, ac)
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
	Fn7520(m, B, t, t, t)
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
	m.Env.PyErr_SetString(m, bZ, bX+51519)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn7606(m *base.Module, l0 int32, l1 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[68])))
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
	Fn7487(m, bm+38121, u, bm+1676)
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
	Q = Fn7494(m, P)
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[68])))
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
	s = Fn7484(m, z, az, aA)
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
	bF = Fn7585(m, p, k)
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
	Fn7487(m, I+38121, 211, I+1676)
	a = m.M
	Fn7586(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[69])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 213
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12782)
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
	W = Fn7494(m, V)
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
	aY = Fn7494(m, ac)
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
	Fn7520(m, B, t, t, t)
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
	m.Env.PyErr_SetString(m, bZ, bX+51519)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn7607(m *base.Module, l0 int32, l1 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[70])))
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
	Fn7487(m, bm+38066, u, bm+1676)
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
	Q = Fn7494(m, P)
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[70])))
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
	s = Fn7484(m, z, az, aA)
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
	bF = Fn7585(m, p, k)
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
	Fn7487(m, I+38066, 226, I+1676)
	a = m.M
	Fn7586(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[71])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 228
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12782)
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
	W = Fn7494(m, V)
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
	aY = Fn7494(m, ac)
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
	Fn7520(m, B, t, t, t)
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
	m.Env.PyErr_SetString(m, bZ, bX+51519)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn8049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bB = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[74])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+124861, b)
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
	Fn7921(m, aZ+93993, 39, aZ+2740)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, t+124861, b+32)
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
	af = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[75])))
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
	Fn7921(m, aE+93993, i, aE+2740)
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
	a8 = Fn8050(m, l3, P, b+64, b+96, l2, p, a7+94045)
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
	a3 = Fn8050(m, l3, P, b+64, b+96, l2, p, a2+94045)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[76])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[77])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[78])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[79])))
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
func Fn8996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, ai, bv, aj, bw, ak, bx, by, e, bz, al int32
	var bA, am, bB, bC, j, an, ao, bD, bE, v, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR, aS, f, w, aT int32
	var aU, x, aV, aW, r, y, bF, bG, bH, z, aX, aY, A, aZ, a0, a1 int32
	var s int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 75538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a1 = m.G1
	Fn8765(m, a1+75498, 1042, a1+3787)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 75538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+124861, b+32)
	a = m.M
	goto d
E:
	r = g + 2
	goto b
F:
	r = g + 3
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	W = m.Env.PySequence_Contains(m, p, bh)
	a = m.M
	if W < V {
		goto i
	}
	if W != 0 {
		goto G
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		goto i
	}
	q = X
H:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto I
	}
	aM = 1052
J:
	aN = m.G1
	Fn8765(m, aN+75498, aM, aN+3787)
	a = m.M
	n = 0
	o = d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if o == 0 {
		f = n
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		f = n
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = f
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		s = f
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = f
	goto f
o:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 56 + l2<<2
	R = Q
L:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		r = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto L
	}
	H = S
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 56 + H<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc == 0 {
		r = g
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bd != 0 {
		goto N
	}
	r = g + 1
	goto b
B:
	a9 = m.G1
	ba = Fn8903(m, l3, K, b+64, b+56, l2, t, a9+75538)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto o
k:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn8903(m, l3, K, b+64, b+56, l2, t, a4+75538)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
N:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bf == 0 {
		goto F
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto M
	}
	goto g
i:
	aS = m.G1
	Fn8765(m, aS+75498, 1051, aS+3787)
	a = m.M
	f = V
	goto c
p:
	n = d
	o = d
	goto m
a:
	aL = m.G1
	Fn8765(m, aL+75498, k, aL+3787)
	a = m.M
	n = 0
	o = l
	goto m
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	k = aJ
	l = aK
	goto a
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF <= 1073741823 {
		goto T
	}
	k = aB
	l = d
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aE = m.G1
	Fn8765(m, aE+75498, 1051, aE+3787)
	a = m.M
	f = 0
	goto c
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
V:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = m.G16
	bj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[82])))
	if Z == bi {
		goto W
	}
	bk = m.G35
	if Z != bk {
		goto X
	}
W:
	bl = Fn8924(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if ab == 0 {
		goto i
	}
	q = ab
	goto H
X:
	bm = m.Env.PyObject_GetItem(m, p, aa)
	a = m.M
	i = bm
	goto Y
I:
	ag = 0
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[84])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[85])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto u
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[86])))
	bu = m.Env.PyDict_SetItem(m, d, bt, q)
	a = m.M
	if bu < 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bv = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[87])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto aa
	}
	bx = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bx
ab:
	if e == 0 {
		goto v
	}
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[85])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto ac
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bB
ad:
	if j == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483644), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if v != 0 {
		goto ae
	}
	aM = 1053
	goto J
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aB = 1053
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1052
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1052
	I = 0
	if ax == I {
		aI = d
		aJ = ay
		aK = I
		goto q
	}
	k = ay
	l = I
	goto a
aa:
	by = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = by
	goto ab
ac:
	bC = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bC
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto A
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto p
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1053
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = e
	aJ = aH
	aK = d
	goto q
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, ai, bv, aj, bw, ak, bx, by, e, bz, al int32
	var bA, am, bB, bC, j, an, ao, bD, bE, v, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR, aS, f, w, aT int32
	var aU, x, aV, aW, r, y, bF, bG, bH, z, aX, aY, A, aZ, a0, a1 int32
	var s int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 82487
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a1 = m.G1
	Fn8765(m, a1+82447, 1056, a1+3787)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 82487
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+124861, b+32)
	a = m.M
	goto d
E:
	r = g + 2
	goto b
F:
	r = g + 3
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	W = m.Env.PySequence_Contains(m, p, bh)
	a = m.M
	if W < V {
		goto i
	}
	if W != 0 {
		goto G
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		goto i
	}
	q = X
H:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto I
	}
	aM = 1066
J:
	aN = m.G1
	Fn8765(m, aN+82447, aM, aN+3787)
	a = m.M
	n = 0
	o = d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if o == 0 {
		f = n
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		f = n
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = f
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		s = f
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = f
	goto f
o:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 56 + l2<<2
	R = Q
L:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		r = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto L
	}
	H = S
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 56 + H<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc == 0 {
		r = g
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bd != 0 {
		goto N
	}
	r = g + 1
	goto b
B:
	a9 = m.G1
	ba = Fn8903(m, l3, K, b+64, b+56, l2, t, a9+82487)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto o
k:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn8903(m, l3, K, b+64, b+56, l2, t, a4+82487)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
N:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bf == 0 {
		goto F
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto M
	}
	goto g
i:
	aS = m.G1
	Fn8765(m, aS+82447, 1065, aS+3787)
	a = m.M
	f = V
	goto c
p:
	n = d
	o = d
	goto m
a:
	aL = m.G1
	Fn8765(m, aL+82447, k, aL+3787)
	a = m.M
	n = 0
	o = l
	goto m
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	k = aJ
	l = aK
	goto a
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF <= 1073741823 {
		goto T
	}
	k = aB
	l = d
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aE = m.G1
	Fn8765(m, aE+82447, 1065, aE+3787)
	a = m.M
	f = 0
	goto c
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
V:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = m.G16
	bj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[82])))
	if Z == bi {
		goto W
	}
	bk = m.G35
	if Z != bk {
		goto X
	}
W:
	bl = Fn8924(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if ab == 0 {
		goto i
	}
	q = ab
	goto H
X:
	bm = m.Env.PyObject_GetItem(m, p, aa)
	a = m.M
	i = bm
	goto Y
I:
	ag = 0
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[84])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[85])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto u
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[86])))
	bu = m.Env.PyDict_SetItem(m, d, bt, q)
	a = m.M
	if bu < 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bv = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[87])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto aa
	}
	bx = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bx
ab:
	if e == 0 {
		goto v
	}
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[85])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto ac
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bB
ad:
	if j == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483644), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if v != 0 {
		goto ae
	}
	aM = 1067
	goto J
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aB = 1067
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1066
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1066
	I = 0
	if ax == I {
		aI = d
		aJ = ay
		aK = I
		goto q
	}
	k = ay
	l = I
	goto a
aa:
	by = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = by
	goto ab
ac:
	bC = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bC
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto A
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto p
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1067
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = e
	aJ = aH
	aK = d
	goto q
}
func Fn9007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, J, a3, t, K, B, L, C, N, a4, a5, D, O, E, P int32
	var u, a6, a7, a8, a9, ba, Q, F, G, R, bb, S, T, H, g, h int32
	var bc, bd, be, bf, U, bg, c, V, p, bh, W, X, Y, Z, bi, bj int32
	var aa, bk, bl, bm, i, bn, bo, ab, ac, ad, ae, af, q, d, ag, ah int32
	var bp, bq, br, bs, bt, bu, ai, bv, aj, bw, ak, bx, by, e, bz, al int32
	var bA, am, bB, bC, j, an, ao, bD, bE, v, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, I, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, k, l, aL, aM, aN, n, o, aO, aP, aQ, aR, aS, f, w, aT int32
	var aU, x, aV, aW, r, y, bF, bG, bH, z, aX, aY, A, aZ, a0, a1 int32
	var s int32
	var bI int64
	_, _ = a8, bH
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	bI = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 78073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	a1 = m.G1
	Fn8765(m, a1+78033, 1155, a1+3787)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 78073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, y+124861, b+32)
	a = m.M
	goto d
E:
	r = g + 2
	goto b
F:
	r = g + 3
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	W = m.Env.PySequence_Contains(m, p, bh)
	a = m.M
	if W < V {
		goto i
	}
	if W != 0 {
		goto G
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		goto i
	}
	q = X
H:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto I
	}
	aM = 1165
J:
	aN = m.G1
	Fn8765(m, aN+78033, aM, aN+3787)
	a = m.M
	n = 0
	o = d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if o == 0 {
		f = n
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		f = n
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = n
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = f
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		s = f
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = f
	goto f
o:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 56 + l2<<2
	R = Q
L:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		r = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto L
	}
	H = S
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 56 + H<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc == 0 {
		r = g
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bd != 0 {
		goto N
	}
	r = g + 1
	goto b
B:
	a9 = m.G1
	ba = Fn8903(m, l3, K, b+64, b+56, l2, t, a9+78073)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto o
k:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn8903(m, l3, K, b+64, b+56, l2, t, a4+78073)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
N:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bf == 0 {
		goto F
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto M
	}
	goto g
i:
	aS = m.G1
	Fn8765(m, aS+78033, 1164, aS+3787)
	a = m.M
	f = V
	goto c
p:
	n = d
	o = d
	goto m
a:
	aL = m.G1
	Fn8765(m, aL+78033, k, aL+3787)
	a = m.M
	n = 0
	o = l
	goto m
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	k = aJ
	l = aK
	goto a
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF <= 1073741823 {
		goto T
	}
	k = aB
	l = d
	goto a
U:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aE = m.G1
	Fn8765(m, aE+78033, 1164, aE+3787)
	a = m.M
	f = 0
	goto c
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
V:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = m.G16
	bj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[82])))
	if Z == bi {
		goto W
	}
	bk = m.G35
	if Z != bk {
		goto X
	}
W:
	bl = Fn8924(m, p, aa)
	a = m.M
	i = bl
Y:
	if i == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if ab == 0 {
		goto i
	}
	q = ab
	goto H
X:
	bm = m.Env.PyObject_GetItem(m, p, aa)
	a = m.M
	i = bm
	goto Y
I:
	ag = 0
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[84])))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[85])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < ag {
		goto u
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[86])))
	bu = m.Env.PyDict_SetItem(m, d, bt, q)
	a = m.M
	if bu < 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Z:
	bv = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[87])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto aa
	}
	bx = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bx
ab:
	if e == 0 {
		goto v
	}
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[85])))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto ac
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, e, al)
	a = m.M
	j = bB
ad:
	if j == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bE, b+64, int32(-2147483644), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if v != 0 {
		goto ae
	}
	aM = 1166
	goto J
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aB = 1166
	if e != 0 {
		goto S
	}
	k = aB
	l = d
	goto a
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		k = 1165
		l = ag
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = 1165
	I = 0
	if ax == I {
		aI = d
		aJ = ay
		aK = I
		goto q
	}
	k = ay
	l = I
	goto a
aa:
	by = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = by
	goto ab
ac:
	bC = m.Env.PyObject_GetAttr(m, e, al)
	a = m.M
	j = bC
	goto ad
ae:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto A
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	goto p
T:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 1166
	if aG != 0 {
		k = aH
		l = d
		goto a
	}
	aI = e
	aJ = aH
	aK = d
	goto q
}
func Fn9013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, t, U, E, V, F, W, a4, a5, G, X, H, Y int32
	var u, a6, a7, a8, a9, ba, Z, I, J, aa, bb, ab, ac, K, k, l int32
	var bc, bd, be, bf, ad, bg, ae, f, c, bh, af, bi, bj, e, L, bk int32
	var p, bl, bm, N, bn, bo, bp, g, bq, br, bs, bt, bu, O, ag, ah int32
	var ai, bv, q, aj, ak, al, am, bw, bx, d, an, ao, P, ap, aq, by int32
	var bz, bA, bB, ar, bC, Q, as, at, au, bD, bE, av, aw, ax, n, ay int32
	var az, bF, bG, aA, bH, bI, bJ, o, bK, bL, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, v, w, aK, aL, aM, aN, aO, aP, h, i, aQ, R, S int32
	var x, y, aR, aS, j, z, aT, aU, A, aV, aW, r, B, bM, bN, bO int32
	var C, aX, aY, D, aZ, a0, a1, s int32
	var bP int64
	_, _ = a8, bO
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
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
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 82855
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a1 = m.G1
	Fn8765(m, a1+82815, 1259, a1+3787)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 82855
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27635
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+124861, b+32)
	a = m.M
	goto c
D:
	r = k + 2
	goto b
E:
	r = k + 3
	goto b
f:
	bg = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if af == 0 {
		goto F
	}
	bi = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bi
G:
	L = 1268
	if e != 0 {
		goto H
	}
	h = 0
	i = L
a:
	aQ = m.G1
	Fn8765(m, aQ+82815, i, aQ+3787)
	a = m.M
	R = h
	S = 0
I:
	if R == 0 {
		j = S
		goto j
	}
	x = R
	y = S
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		j = y
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		j = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = j
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		s = j
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		s = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = j
	goto e
n:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto K
	}
	I = l2
	J = b + 72 + l2<<2
	aa = Z
L:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		r = I
		goto b
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto L
	}
	K = ab
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 72 + K<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc == 0 {
		r = k
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bd != 0 {
		goto N
	}
	r = k + 1
	goto b
A:
	a9 = m.G1
	ba = Fn8903(m, l3, U, b+56, b+72, l2, t, a9+82855)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn8903(m, l3, U, b+56, b+72, l2, t, a4+82855)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto m
N:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if be == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bf == 0 {
		goto E
	}
	ad = k + 4
	if ad != 2 {
		k = ad
		l = l + 16
		goto M
	}
	goto f
F:
	bj = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bj
	goto G
H:
	bk = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[90])))
	bl = m.G5
	if p != bl {
		goto S
	}
	bm = m.G5
	if e != bm {
		goto g
	}
	q = 1
h:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if q != 0 {
		goto T
	}
	n = 0
U:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G16
	bG = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[91])))
	if az == bF {
		goto W
	}
	bH = m.G35
	if az != bH {
		goto X
	}
W:
	bI = Fn8924(m, f, aA)
	a = m.M
	o = bI
Y:
	if o == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if aB == 0 {
		goto aa
	}
	R = n
	S = aB
	goto I
r:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = aN
	i = aP
	goto a
s:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		h = v
		i = L
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	aM = 1268
	if aL != 0 {
		h = v
		i = aM
		goto a
	}
	aN = v
	aO = w
	aP = aM
	goto r
t:
	v = aJ
	w = e
	goto s
ab:
	bv = m.Env.PyUnicode_Equal(m, e, p)
	a = m.M
	q = base.B2i32(bv != 0)
	goto h
g:
	g = m.Env.PyObject_RichCompare(m, e, p, int32(2))
	a = m.M
	if g != 0 {
		goto ac
	}
	aJ = 0
	goto t
S:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G10
	if N == bn {
		goto g
	}
	bo = m.G26
	if N != bo {
		goto ad
	}
	if e != p {
		goto g
	}
	q = 1
	goto h
ad:
	bp = m.G27
	if N != bp {
		goto g
	}
	if e != p {
		goto ab
	}
	q = 1
	goto h
ac:
	bq = m.G18
	if g == bq {
		goto u
	}
	br = m.G17
	if g == br {
		goto u
	}
	bs = m.G5
	if g != bs {
		goto ae
	}
u:
	bt = m.G18
	O = base.B2i32(g == bt)
af:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ai = 0
	if O < ai {
		aJ = ai
		goto t
	}
	q = O
	goto h
ae:
	bu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	O = bu
	goto af
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
ag:
	am = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if d == 0 {
		h = 0
		i = L
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		aq = P
		goto ah
	}
	ap = P + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
ah:
	by = m.G18
	if d == by {
		goto x
	}
	bz = m.G17
	if d == bz {
		goto x
	}
	bA = m.G5
	if d != bA {
		goto ai
	}
x:
	bB = m.G18
	Q = aq
	as = base.B2i32(d != bB)
aj:
	if 1073741823 < Q {
		goto y
	}
	at = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if as != 0 {
		n = d
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if av == 0 {
		goto al
	}
	x = d
	y = av
	goto J
ai:
	ar = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if !(0 <= ar) {
		v = d
		w = d
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = bC
	as = base.B2i32(ar == 0)
	goto aj
al:
	h = d
	i = 1269
	goto a
X:
	bJ = m.Env.PyObject_GetItem(m, f, aA)
	a = m.M
	o = bJ
	goto Y
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG <= 1073741823 {
		goto am
	}
	h = n
	i = 1271
	goto a
aa:
	h = n
	i = 1271
	goto a
am:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	aI = 1271
	if aH != 0 {
		h = n
		i = aI
		goto a
	}
	aN = n
	aO = c
	aP = aI
	goto r
}
func Fn9016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, T, a3, t, U, E, V, F, W, a4, a5, G, X, H, Y int32
	var u, a6, a7, a8, a9, ba, Z, I, J, aa, bb, ab, ac, K, k, l int32
	var bc, bd, be, bf, ad, bg, ae, f, c, bh, af, bi, bj, e, L, bk int32
	var p, bl, bm, N, bn, bo, bp, g, bq, br, bs, bt, bu, O, ag, ah int32
	var ai, bv, q, aj, ak, al, am, bw, bx, d, an, ao, P, ap, aq, by int32
	var bz, bA, bB, ar, bC, Q, as, at, au, bD, bE, av, aw, ax, n, ay int32
	var az, bF, bG, aA, bH, bI, bJ, o, bK, bL, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, v, w, aK, aL, aM, aN, aO, aP, h, i, aQ, R, S int32
	var x, y, aR, aS, j, z, aT, aU, A, aV, aW, r, B, bM, bN, bO int32
	var C, aX, aY, D, aZ, a0, a1, s int32
	var bP int64
	_, _ = a8, bO
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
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
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 79134
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a1 = m.G1
	Fn8765(m, a1+79094, 1300, a1+3787)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 79134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27635
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+124861, b+32)
	a = m.M
	goto c
D:
	r = k + 2
	goto b
E:
	r = k + 3
	goto b
f:
	bg = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if af == 0 {
		goto F
	}
	bi = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	e = bi
G:
	L = 1309
	if e != 0 {
		goto H
	}
	h = 0
	i = L
a:
	aQ = m.G1
	Fn8765(m, aQ+79094, i, aQ+3787)
	a = m.M
	R = h
	S = 0
I:
	if R == 0 {
		j = S
		goto j
	}
	x = R
	y = S
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		j = y
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		j = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = y
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = j
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		s = j
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		s = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = j
	goto e
n:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto K
	}
	I = l2
	J = b + 72 + l2<<2
	aa = Z
L:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		r = I
		goto b
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto L
	}
	K = ab
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = K
	l = b + 72 + K<<2
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc == 0 {
		r = k
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bd != 0 {
		goto N
	}
	r = k + 1
	goto b
A:
	a9 = m.G1
	ba = Fn8903(m, l3, U, b+56, b+72, l2, t, a9+79134)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto n
l:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn8903(m, l3, U, b+56, b+72, l2, t, a4+79134)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto m
N:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if be == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bf == 0 {
		goto E
	}
	ad = k + 4
	if ad != 2 {
		k = ad
		l = l + 16
		goto M
	}
	goto f
F:
	bj = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	e = bj
	goto G
H:
	bk = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[90])))
	bl = m.G5
	if p != bl {
		goto S
	}
	bm = m.G5
	if e != bm {
		goto g
	}
	q = 1
h:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if q != 0 {
		goto T
	}
	n = 0
U:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
V:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G16
	bG = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[91])))
	if az == bF {
		goto W
	}
	bH = m.G35
	if az != bH {
		goto X
	}
W:
	bI = Fn8924(m, f, aA)
	a = m.M
	o = bI
Y:
	if o == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if aB == 0 {
		goto aa
	}
	R = n
	S = aB
	goto I
r:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = aN
	i = aP
	goto a
s:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		h = v
		i = L
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	aM = 1309
	if aL != 0 {
		h = v
		i = aM
		goto a
	}
	aN = v
	aO = w
	aP = aM
	goto r
t:
	v = aJ
	w = e
	goto s
ab:
	bv = m.Env.PyUnicode_Equal(m, e, p)
	a = m.M
	q = base.B2i32(bv != 0)
	goto h
g:
	g = m.Env.PyObject_RichCompare(m, e, p, int32(2))
	a = m.M
	if g != 0 {
		goto ac
	}
	aJ = 0
	goto t
S:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G10
	if N == bn {
		goto g
	}
	bo = m.G26
	if N != bo {
		goto ad
	}
	if e != p {
		goto g
	}
	q = 1
	goto h
ad:
	bp = m.G27
	if N != bp {
		goto g
	}
	if e != p {
		goto ab
	}
	q = 1
	goto h
ac:
	bq = m.G18
	if g == bq {
		goto u
	}
	br = m.G17
	if g == br {
		goto u
	}
	bs = m.G5
	if g != bs {
		goto ae
	}
u:
	bt = m.G18
	O = base.B2i32(g == bt)
af:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	ai = 0
	if O < ai {
		aJ = ai
		goto t
	}
	q = O
	goto h
ae:
	bu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	O = bu
	goto af
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
ag:
	am = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto w
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if d == 0 {
		h = 0
		i = L
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		aq = P
		goto ah
	}
	ap = P + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
ah:
	by = m.G18
	if d == by {
		goto x
	}
	bz = m.G17
	if d == bz {
		goto x
	}
	bA = m.G5
	if d != bA {
		goto ai
	}
x:
	bB = m.G18
	Q = aq
	as = base.B2i32(d != bB)
aj:
	if 1073741823 < Q {
		goto y
	}
	at = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if as != 0 {
		n = d
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bE, b+56, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if av == 0 {
		goto al
	}
	x = d
	y = av
	goto J
ai:
	ar = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if !(0 <= ar) {
		v = d
		w = d
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = bC
	as = base.B2i32(ar == 0)
	goto aj
al:
	h = d
	i = 1310
	goto a
X:
	bJ = m.Env.PyObject_GetItem(m, f, aA)
	a = m.M
	o = bJ
	goto Y
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG <= 1073741823 {
		goto am
	}
	h = n
	i = 1312
	goto a
aa:
	h = n
	i = 1312
	goto a
am:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	aI = 1312
	if aH != 0 {
		h = n
		i = aI
		goto a
	}
	aN = n
	aO = c
	aP = aI
	goto r
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a4, b, T, s, U, D, V, E, W, F, X, a5, a6, G, Y int32
	var H, Z, I, aa, t, a7, a8, a9, ba, bb, ab, ac, J, K, bc, L int32
	var N, f, g, bd, be, bf, bg, ad, bh, bi, h, ae, bj, bk, i, af int32
	var ag, bl, ah, bm, O, bn, l, ai, aj, bo, bp, bq, ak, d, br, al int32
	var bs, am, bt, bu, c, u, an, ao, bv, P, bw, n, ap, aq, bx, by int32
	var bz, ar, j, bA, bB, Q, R, as, at, au, av, o, k, aw, ax, v int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var p, aO, aP, aQ, e, w, aR, aS, x, aT, aU, y, aV, aW, q, z int32
	var bC, bD, bE, A, aX, aY, B, aZ, a0, C, a1, a2, a3, r int32
	var bF, bG int64
	_, _ = a9, bE
	S = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == S {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+124861, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a3 = m.G1
	Fn8765(m, a3+55528, 2668, a3+3787)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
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
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 55568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, z+124861, b+32)
	a = m.M
	goto c
E:
	q = g + 2
	goto b
F:
	q = g + 3
	goto b
G:
	q = l2 + K
	goto b
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	i = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	if i == 0 {
		goto I
	}
	bl = m.G5
	if i == bl {
		goto i
	}
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[97])))
	O = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[98])))
	bn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bm, O, bn)
	a = m.M
	if l == 0 {
		goto J
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	d = l
r:
	br = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[99])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if am == 0 {
		goto K
	}
	bt = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	c = bt
L:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto M
	}
	if 1073741823 < u {
		goto s
	}
	an = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ao = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[100])))
	bw = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bv, P, bw)
	a = m.M
	if n == 0 {
		goto N
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		j = n
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	j = n
t:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G12
	if bA == bB {
		goto O
	}
	o = c
	k = 0
	aw = b + 68
	ax = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	v = Fn8758(m, o, aw, ax)
	a = m.M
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
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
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
	if v == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		p = aG
		goto w
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	p = aI
w:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		e = p
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		e = p
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = p
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		r = e
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		r = e
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = e
	goto e
x:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		N = l2
		goto Q
	}
	J = b + 80 + l2<<2
	K = 0
R:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if bc == 0 {
		goto G
	}
	L = K + 1
	if ac^L != 3 {
		J = J + 4
		K = L
		goto R
	}
	N = l2 + L
Q:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + N<<2
	g = N
S:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd == 0 {
		q = g
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 0 {
		goto T
	}
	q = g + 1
	goto b
B:
	ba = m.G1
	bb = Fn8903(m, l3, U, b+64, b+80, l2, s, ba+55568)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto x
n:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	a5 = m.G1
	a6 = Fn8903(m, l3, U, b+64, b+80, l2, s, a5+55568)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto o
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto p
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bg == 0 {
		goto F
	}
	ad = g + 4
	if ad != 3 {
		f = f + 16
		g = ad
		goto S
	}
	goto f
I:
	aQ = m.G1
	Fn8765(m, aQ+55528, 2670, aQ+3787)
	a = m.M
	e = 0
	goto k
a:
	aN = m.G1
	Fn8765(m, aN+55528, 2672, aN+3787)
	a = m.M
	p = 0
	goto w
y:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto a
z:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto a
	}
	aM = c
	goto y
M:
	if 1073741823 < u {
		goto a
	}
	aJ = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ == 0 {
		aM = d
		goto y
	}
	goto a
J:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto aa
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aj, bp)
	a = m.M
	if bq == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	ak = Fn8768(m, O)
	a = m.M
	if ak == 0 {
		goto a
	}
	d = ak
	goto r
K:
	bu = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	c = bu
	goto L
N:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ab
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aq, by)
	a = m.M
	if bz == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ar = Fn8768(m, P)
	a = m.M
	if ar == 0 {
		goto z
	}
	j = ar
	goto t
O:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ac:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	o = Q
	k = R
	aw = b + 64
	ax = 3
	goto P
}
func Fn9837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, I, aV, t, J, B, K, C, L, aW, aX, D, N, E, O int32
	var u, aY, aZ, a0, a1, a2, P, F, G, Q, a3, R, S, H, k, l int32
	var a4, a5, a6, a7, T, c, e, U, V, a8, a9, v, W, X, Y, Z int32
	var aa, ba, bb, d, ab, ac, ad, ae, af, ag, ah, bc, bd, be, bf, bg int32
	var bh, bi, h, bj, ai, bk, aj, bl, bm, ak, al, am, an, ao, ap, bn int32
	var bo, bp, bq, br, bs, bt, i, bu, aq, bv, ar, bw, bx, as, at, au int32
	var av, by, bz, j, aw, ax, bA, ay, bB, az, bC, bD, aA, aB, aC, aD int32
	var aE, aF, o, p, aG, aH, f, g, aI, q, n, aJ, aK, w, aL, aM int32
	var x, aN, aO, r, y, bE, bF, bG, z, aP, aQ, A, aR, aS, aT, s int32
	var bH int64
	_, _, _, _ = a0, bg, br, bG
	aU = m.G0
	b = aU - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	I = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	bH = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto i
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto j
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+124861, b+32)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aT = m.G1
	Fn9657(m, aT+91726, 1974, aT+2429)
	a = m.M
	s = 0
e:
	m.G0 = b + 112
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y + 27635
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, y+124861, b+64)
	a = m.M
	goto c
z:
	r = k + 2
	goto b
A:
	r = k + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
B:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	v = m.Env.PyObject_VectorcallMethod(m, a9, b+88, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if v != 0 {
		goto D
	}
	f = e
	g = 1975
a:
	aI = m.G1
	Fn9657(m, aI+91726, g, aI+2429)
	a = m.M
	q = f
	n = 0
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		s = n
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		s = n
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = n
	goto e
n:
	P = (2 - l2) & 3
	if P == 0 {
		H = l2
		goto E
	}
	F = l2
	G = b + 104 + l2<<2
	Q = P
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a3 == 0 {
		r = F
		goto b
	}
	R = F + 1
	S = Q + -1
	if S != 0 {
		F = R
		G = G + 4
		Q = S
		goto F
	}
	H = R
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = H
	l = b + 104 + H<<2
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 == 0 {
		r = k
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a5 != 0 {
		goto H
	}
	r = k + 1
	goto b
w:
	a1 = m.G1
	a2 = Fn9762(m, l3, J, b+88, b+104, l2, t, a1+94045)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto f
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	aW = m.G1
	aX = Fn9762(m, l3, J, b+88, b+104, l2, t, aW+94045)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto j
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a6 == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a7 == 0 {
		goto A
	}
	T = k + 4
	if T != 2 {
		k = T
		l = l + 16
		goto G
	}
	goto f
D:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+88, int32(-2147483646), int32(0))
	a = m.M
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
	if d == 0 {
		f = e
		g = 1977
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if ag == 0 {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah != 0 {
		goto O
	}
N:
	bc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = m.G1
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, bd+65850, b)
	a = m.M
	f = d
	g = 1979
	goto a
O:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[105])))
	h = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	if h == 0 {
		f = d
		g = 1979
		goto a
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[106])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aj == 0 {
		goto P
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, c, ai, h)
	a = m.M
	ak = bl
Q:
	if 0 <= ak {
		goto R
	}
	o = 1979
	p = h
r:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		f = d
		g = o
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		f = d
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = d
	g = o
	goto a
P:
	bm = m.Env.PyObject_SetAttr(m, c, ai, h)
	a = m.M
	ak = bm
	goto Q
R:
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
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	if ao == 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap != 0 {
		goto T
	}
S:
	bn = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bn
	bo = m.G1
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, bo+65850, b+16)
	a = m.M
U:
	f = d
	g = 1980
	goto a
T:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[107])))
	i = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	if i == 0 {
		goto U
	}
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[108])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ar == 0 {
		goto V
	}
	bw = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, i)
	a = m.M
	as = bw
W:
	if 0 <= as {
		goto X
	}
	o = 1980
	p = i
	goto r
V:
	bx = m.Env.PyObject_SetAttr(m, c, aq, i)
	a = m.M
	as = bx
	goto W
X:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bz, b+88, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if j == 0 {
		f = d
		g = 1981
		goto a
	}
	bA = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[110])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if az == 0 {
		goto Z
	}
	bC = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, j)
	a = m.M
	aA = bC
aa:
	if 0 <= aA {
		goto ab
	}
	o = 1981
	p = j
	goto r
Z:
	bD = m.Env.PyObject_SetAttr(m, c, ay, j)
	a = m.M
	aA = bD
	goto aa
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = d
		n = aD
		goto l
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = d
	n = aF
	goto l
}
func Fn9897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bw = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+124861, b)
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
	Fn9657(m, a3+106482, 2587, a3+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+124861, b+32)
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
	c = Fn9643(m, i, v, w)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[113])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	j = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[116])))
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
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
	bb = Fn9762(m, l3, W, b+64, b+80, l2, t, ba+107328)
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
	a6 = Fn9762(m, l3, W, b+64, b+80, l2, t, a5+107328)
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
	Fn9657(m, aQ+106482, 2590, aQ+2429)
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
	Fn9657(m, aO+106482, 2591, aO+2429)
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
func Fn9902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bw = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+124861, b)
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
	Fn9657(m, a3+106654, 2686, a3+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+124861, b+32)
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
	c = Fn9643(m, i, v, w)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[113])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	j = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[116])))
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[117])))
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
	bb = Fn9762(m, l3, W, b+64, b+80, l2, t, ba+107328)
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
	a6 = Fn9762(m, l3, W, b+64, b+80, l2, t, a5+107328)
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
	Fn9657(m, aQ+106654, 2689, aQ+2429)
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
	Fn9657(m, aO+106654, 2690, aO+2429)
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
func Fn10415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bB = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+124861, b)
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
	Fn10282(m, aZ+94022, 33, aZ+2765)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, t+124861, b+32)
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
	af = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[121])))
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
	Fn10282(m, aE+94022, i, aE+2765)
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
	a8 = Fn10416(m, l3, P, b+64, b+96, l2, p, a7+94045)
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
	a3 = Fn10416(m, l3, P, b+64, b+96, l2, p, a2+94045)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[122])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[123])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[124])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[125])))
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
func Fn10744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, T, bc, v, U, C, V, D, W, E, bd, be, F, X, G int32
	var Y, w, bf, bg, bh, H, bi, bj, Z, I, J, aa, bk, ab, ac, K int32
	var f, g, bl, bm, bn, bo, ad, ae, bp, L, bq, N, br, n, af, ag int32
	var bs, bt, bu, ah, c, ai, bv, O, bw, o, aj, ak, bx, by, bz, al int32
	var e, bA, am, bB, an, bC, bD, d, ao, ap, bE, aq, bF, ar, bG, bH int32
	var h, bI, bJ, P, Q, as, at, au, av, p, i, aw, ax, ay, q, az int32
	var aA, aB, aC, aD, aE, aF, bK, bL, R, S, aG, aH, aI, aJ, j, aK int32
	var aL, r, aM, aN, aO, aP, aQ, aR, aS, aT, aU, k, l, aV, aW, aX int32
	var aY, aZ, a0, a1, s, x, a2, a3, y, a4, a5, t, z, bM, bN, bO int32
	var A, a6, a7, B, a8, a9, ba, u int32
	var bP int64
	_, _ = bh, bO
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	T = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 86470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27635
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, w+124861, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	ba = m.G1
	Fn10601(m, ba+86240, 274, ba+2275)
	a = m.M
	u = 0
e:
	m.G0 = b + 80
	return u
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 86470
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27635
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, z+124861, b+32)
	a = m.M
	goto c
E:
	t = f + 2
	goto b
F:
	t = f + 3
	goto b
f:
	ae = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[128])))
	N = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[129])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if n == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	c = n
n:
	ai = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[128])))
	O = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[130])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if o == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		e = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
	e = o
o:
	bA = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[131])))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if an == 0 {
		goto I
	}
	bC = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	d = bC
J:
	if d == 0 {
		aU = e
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bE = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[132])))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ar == 0 {
		goto K
	}
	bG = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, L, aq)
	a = m.M
	h = bG
L:
	if h != 0 {
		goto M
	}
	k = d
	l = 0
r:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if l == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if k == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a:
	a1 = m.G1
	Fn10601(m, a1+86240, 275, a1+2275)
	a = m.M
	s = 0
N:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		u = s
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		u = s
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		u = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = s
	goto e
t:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto O
	}
	I = l2
	J = b + 56 + l2<<2
	aa = Z
P:
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	if bk == 0 {
		t = I
		goto b
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto P
	}
	K = ab
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = K
	g = b + 56 + K<<2
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl == 0 {
		t = f
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bm != 0 {
		goto R
	}
	t = f + 1
	goto b
B:
	H = 0
	bi = m.G1
	bj = Fn10720(m, l3, U, b+64, H, b+56, l2, v, bi+86470, H)
	a = m.M
	if bj < H {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	bd = m.G1
	be = Fn10720(m, l3, U, b+64, E, b+56, l2, v, bd+86470, E)
	a = m.M
	if be < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
R:
	bn = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bn == 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bo == 0 {
		goto F
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto Q
	}
	goto f
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto W
	}
	bs = m.G22
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ag, bt)
	a = m.M
	if bu == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ah = Fn10607(m, N)
	a = m.M
	if ah == 0 {
		goto a
	}
	c = ah
	goto n
p:
	k = 0
	l = aU
	goto r
u:
	aU = 0
	goto p
H:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto X
	}
	bx = m.G22
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ak, by)
	a = m.M
	if bz == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	al = Fn10607(m, O)
	a = m.M
	if al == 0 {
		goto u
	}
	e = al
	goto o
I:
	bD = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	d = bD
	goto J
K:
	bH = m.Env.PyObject_GetAttr(m, L, aq)
	a = m.M
	h = bH
	goto L
M:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G12
	if bI == bJ {
		goto Y
	}
	p = d
	i = 0
	aw = b + 68
	ax = -2147483646
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ay = 0
	q = Fn10598(m, p, aw, ax, ay)
	a = m.M
	if i == ay {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q != 0 {
		goto aa
	}
	aF = 0
	k = aF
	l = aF
	goto r
Y:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
ab:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	p = P
	i = Q
	aw = b + 64
	ax = 3
	goto Z
aa:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G12
	if bK == bL {
		goto ad
	}
	j = 0
	aK = -2147483647
	aL = b + 68
	r = c
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aM = 0
	aN = Fn10598(m, r, aL, aK, aM)
	a = m.M
	if j == aM {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if aN != 0 {
		s = aN
		goto N
	}
	goto a
ad:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aG + 1
af:
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + 1
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	j = S
	aK = 2
	aL = b + 64
	r = R
	goto ae
}
