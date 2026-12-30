//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p110"
	"unsafe"
)

func Fn361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 4608
	bc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ad = j + 6388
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
	af = j + 27185
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, j+122245, b)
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
	Fn256(m, ai+4574, 29, ai+3800)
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
	Fn256(m, aT+4574, h, aT+3800)
	a = m.M
	r = 0
	goto j
k:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G27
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
	aO = Fn246(m, q, aM, aN)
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
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, bG+64768, b+32)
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
	Fn256(m, ax+4574, 31, ax+3800)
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
	Fn256(m, aw+4574, 31, aw+3800)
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
	bt = m.G24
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
	bl = m.G25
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
	ba = m.G24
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
	a5 = Fn354(m, l3, l1+l2<<2, b+80, b+72, l2, B, a4+4608)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 4608
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 122704
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+122245, b+48)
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
	ad = j + 6849
	goto F
G:
	ae = 1
	goto H
I:
	af = j + 122704
	goto J
W:
	bh = m.G24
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
	bw = m.G25
	if as == bw {
		bQ = *(*float64)(unsafe.Add(a, uint32(e)+8))
		J = base.F64_ne(bQ, float64(-1))
		goto m
	}
	bx = m.Env.PyObject_RichCompare(m, e, ar, int32(3))
	a = m.M
	at = Fn356(m, bx)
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
	bC = m.G13
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aG, bD)
	a = m.M
	if bE != 0 {
		goto ai
	}
	h = 34
	goto a
A:
	aH = Fn259(m, L)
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
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto r
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 42603
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 6388
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+122245, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn646(m, a5+42519, 379, a5+3939)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 42603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+122245, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn693(m, ac, b+64, F, b+124, bb+42603)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn694(m, l3, b+64, b+96, l2, j, be+42603, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 6849
	goto A
B:
	aU = 2
	goto C
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto r
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 40702
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 6388
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+122245, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn750(m, a5+40614, 101, a5+3987)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 40702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+122245, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn797(m, ac, b+64, F, b+124, bb+40702)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn798(m, l3, b+64, b+96, l2, j, be+40702, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 6849
	goto A
B:
	aU = 2
	goto C
}
func Fn1467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto r
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44337
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 6388
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+122245, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn1351(m, a5+44271, 182, a5+4081)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 44337
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+122245, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn1454(m, ac, b+64, F, b+124, bb+44337)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn1456(m, l3, b+64, b+96, l2, j, be+44337, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 6849
	goto A
B:
	aU = 2
	goto C
}
func Fn2863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, X, a8, s, Y, B, Z, C, aa, D, a9, ba, E, ab, F int32
	var ac, t, bb, bc, bd, G, be, bf, ad, H, I, ae, bg, af, ag, J int32
	var k, l, bh, bi, bj, bk, ah, p, f, ai, n, bl, K, h, bm, aj int32
	var L, ak, N, al, bn, u, c, d, am, bo, bp, i, an, ao, bq, ap int32
	var v, aq, ar, as, at, au, av, O, P, aw, br, j, g, bs, ax, bt int32
	var bu, bv, bw, bx, Q, ay, az, R, by, aA, S, aB, bz, bA, T, aC int32
	var o, aD, U, aE, aF, V, aG, aH, W, aI, aJ, aK, w, aL, aM, aN int32
	var aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, aX, bB, e, aY, aZ, a0 int32
	var a1, q, y, bC, bD, bE, z, a2, a3, A, a4, a5, a6, r int32
	var bF int64
	_, _ = bd, bE
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	bF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto r
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 85823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+122245, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a6 = m.G1
	Fn2709(m, a6+85766, 175, a6+4148)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 85823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+122245, b+32)
	a = m.M
	goto c
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)+92))
	K = bl
F:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto G
	}
	bm = m.G5
	if h != bm {
		goto H
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aj != 0 {
		K = aj
		goto F
	}
	L = 0
	u = L
	c = L
	d = L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[20])))
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483645), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bq = m.G1
	if i == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if v == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		e = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		e = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
a:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p == 0 {
		r = e
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		r = e
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = e
	goto e
v:
	ad = (2 - l2) & 3
	if ad == 0 {
		J = l2
		goto L
	}
	H = l2
	I = b + 64 + l2<<2
	ae = ad
M:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		q = H
		goto b
	}
	af = H + 1
	ag = ae + -1
	if ag != 0 {
		H = af
		I = I + 4
		ae = ag
		goto M
	}
	J = af
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = J
	l = b + 64 + J<<2
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh == 0 {
		q = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bi != 0 {
		goto O
	}
	q = k + 1
	goto b
A:
	G = 0
	be = m.G1
	bf = Fn2835(m, l3, Y, b+72, G, b+64, l2, s, be+85823, G)
	a = m.M
	if bf < G {
		goto c
	}
	goto v
r:
	if l2 != 2 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto f
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = 0
	a9 = m.G1
	ba = Fn2835(m, l3, Y, b+72, D, b+64, l2, s, a9+85823, D)
	a = m.M
	if ba < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto s
O:
	bj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bj == 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bk == 0 {
		goto E
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto N
	}
	goto f
H:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
T:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
U:
	bn = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	u = h
	c = N
	d = bn
	goto I
K:
	if i != 0 {
		goto V
	}
	O = 177
W:
	if i != 0 {
		goto X
	}
	P = bq + 4148
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+88))
	br = m.G10
	if aw == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	if j == g {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	if ax&67108864 == 0 {
		goto Z
	}
	bt = Fn2726(m, j, g)
	a = m.M
	T = bt
w:
	if T == 0 {
		goto g
	}
l:
	aC = m.G1
	Fn2709(m, aC+85766, O, P)
	a = m.M
	Fn2710(m, n, b+92, b+88, b+84)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[21])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
aa:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = u
	if w == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if c == 0 {
		goto n
	}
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
	if d == 0 {
		e = o
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = o
	goto a
V:
	O = 0
	goto W
X:
	P = 0
	goto Y
g:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	if x == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bB = m.G1
	Fn2709(m, bB+85766, O, P)
	a = m.M
	e = 0
	goto a
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if -1 < bv {
		goto h
	}
	if -1 < ax {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bw&1073741824 == 0 {
		goto h
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bx&64 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Q == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ay < 1 {
		goto g
	}
	az = ay
	R = Q + 16
ac:
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if by == g {
		goto l
	}
	aA = az + -1
	if aA == 0 {
		goto g
	}
	az = aA
	R = R + 4
	goto ac
h:
	bA = m.Env.PyErr_GivenExceptionMatches(m, j, g)
	a = m.M
	T = bA
	goto w
ab:
	S = j
ad:
	if S == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aB != g {
		S = aB
		goto ad
	}
	goto l
ae:
	bz = m.G15
	T = base.B2i32(g == bz)
	goto w
}
func Fn2864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, X, a8, s, Y, B, Z, C, aa, D, a9, ba, E, ab, F int32
	var ac, t, bb, bc, bd, G, be, bf, ad, H, I, ae, bg, af, ag, J int32
	var k, l, bh, bi, bj, bk, ah, p, f, ai, n, bl, K, h, bm, aj int32
	var L, ak, N, al, bn, u, c, d, am, bo, bp, i, an, ao, bq, ap int32
	var v, aq, ar, as, at, au, av, O, P, aw, br, j, g, bs, ax, bt int32
	var bu, bv, bw, bx, Q, ay, az, R, by, aA, S, aB, bz, bA, T, aC int32
	var o, aD, U, aE, aF, V, aG, aH, W, aI, aJ, aK, w, aL, aM, aN int32
	var aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, aX, bB, e, aY, aZ, a0 int32
	var a1, q, y, bC, bD, bE, z, a2, a3, A, a4, a5, a6, r int32
	var bF int64
	_, _ = bd, bE
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	bF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto r
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 85753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+122245, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a6 = m.G1
	Fn2709(m, a6+85695, 181, a6+4148)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 85753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+122245, b+32)
	a = m.M
	goto c
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)+92))
	K = bl
F:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto G
	}
	bm = m.G5
	if h != bm {
		goto H
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aj != 0 {
		K = aj
		goto F
	}
	L = 0
	u = L
	c = L
	d = L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[20])))
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483645), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bq = m.G1
	if i == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if v == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		e = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		e = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
a:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p == 0 {
		r = e
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		r = e
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = e
	goto e
v:
	ad = (2 - l2) & 3
	if ad == 0 {
		J = l2
		goto L
	}
	H = l2
	I = b + 64 + l2<<2
	ae = ad
M:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		q = H
		goto b
	}
	af = H + 1
	ag = ae + -1
	if ag != 0 {
		H = af
		I = I + 4
		ae = ag
		goto M
	}
	J = af
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = J
	l = b + 64 + J<<2
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh == 0 {
		q = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bi != 0 {
		goto O
	}
	q = k + 1
	goto b
A:
	G = 0
	be = m.G1
	bf = Fn2835(m, l3, Y, b+72, G, b+64, l2, s, be+85753, G)
	a = m.M
	if bf < G {
		goto c
	}
	goto v
r:
	if l2 != 2 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto f
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = 0
	a9 = m.G1
	ba = Fn2835(m, l3, Y, b+72, D, b+64, l2, s, a9+85753, D)
	a = m.M
	if ba < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto s
O:
	bj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bj == 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bk == 0 {
		goto E
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto N
	}
	goto f
H:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
T:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
U:
	bn = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	u = h
	c = N
	d = bn
	goto I
K:
	if i != 0 {
		goto V
	}
	O = 183
W:
	if i != 0 {
		goto X
	}
	P = bq + 4148
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+88))
	br = m.G10
	if aw == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	if j == g {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	if ax&67108864 == 0 {
		goto Z
	}
	bt = Fn2726(m, j, g)
	a = m.M
	T = bt
w:
	if T == 0 {
		goto g
	}
l:
	aC = m.G1
	Fn2709(m, aC+85695, O, P)
	a = m.M
	Fn2710(m, n, b+92, b+88, b+84)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[21])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
aa:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = u
	if w == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if c == 0 {
		goto n
	}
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
	if d == 0 {
		e = o
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = o
	goto a
V:
	O = 0
	goto W
X:
	P = 0
	goto Y
g:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	if x == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bB = m.G1
	Fn2709(m, bB+85695, O, P)
	a = m.M
	e = 0
	goto a
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if -1 < bv {
		goto h
	}
	if -1 < ax {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bw&1073741824 == 0 {
		goto h
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bx&64 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Q == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ay < 1 {
		goto g
	}
	az = ay
	R = Q + 16
ac:
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if by == g {
		goto l
	}
	aA = az + -1
	if aA == 0 {
		goto g
	}
	az = aA
	R = R + 4
	goto ac
h:
	bA = m.Env.PyErr_GivenExceptionMatches(m, j, g)
	a = m.M
	T = bA
	goto w
ab:
	S = j
ad:
	if S == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aB != g {
		S = aB
		goto ad
	}
	goto l
ae:
	bz = m.G15
	T = base.B2i32(g == bz)
	goto w
}
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bs, b, bt, L, N, ag, O, bu, bv, n, z, bw, bx, by, A int32
	var ah, k, o, bz, P, p, bA, ai, Q, B, bB, bC, bD, aj, ak, al int32
	var R, am, bE, C, d, e, an, bF, S, bG, t, ao, ap, bH, bI, bJ int32
	var aq, f, ar, as, bK, bL, i, at, au, bM, av, bN, aw, bO, bP, s int32
	var ax, ay, bQ, bR, u, v, az, aA, T, U, aB, aC, D, E, l, q int32
	var aD, w, aE, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, bS, c, bT, r, bU, j, bV, bW, bX, x, V int32
	var W, aW, aX, X, Y, aY, Z, bY, aa, aZ, bZ, a0, ab, a1, ac, ad int32
	var a2, a3, ae, a4, b0, g, G, b1, b2, a5, H, a6, a7, a8, b3, a9 int32
	var b4, ba, I, bb, bc, bd, be, b5, bf, b6, bg, b7, b8, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, h, K, bp, bq, br, y int32
	var b9 int64
	_, _ = by, bD
	af = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bt = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	if l3 == af {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto d
	}
	if L == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 66499
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 122704
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, B+122245, b)
	a = m.M
d:
	br = m.G1
	Fn2709(m, br+66486, 914, br+4148)
	a = m.M
	y = 0
e:
	m.G0 = b + 64
	return y
u:
	an = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[24])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if t == 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		f = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	f = t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	i = m.Env.PyObject_VectorcallMethod(m, bL, b+56, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[26])))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto H
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, av)
	a = m.M
	s = bO
I:
	if s == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = m.G27
	if bQ == bR {
		goto J
	}
	D = -2147483647
	E = b + 60
	l = 0
	q = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aD = 0
	w = Fn2720(m, q, E, D, aD)
	a = m.M
	if l == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if w == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = C
	if F == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		h = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		h = w
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = w
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		y = h
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		y = h
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = h
	goto e
K:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
M:
	bE = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	C = p
	d = R
	e = bE
	goto u
N:
	if n == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
j:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	P = bz
O:
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto P
	}
	bA = m.G5
	if p != bA {
		goto K
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ai != 0 {
		P = ai
		goto O
	}
	Q = 0
	C = Q
	d = Q
	e = Q
	goto u
s:
	if l2 != 1 {
		goto E
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	k = A
	goto j
t:
	O = 0
	bu = m.G1
	bv = Fn2835(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, bu+66499, O)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < O {
		goto N
	}
	if l2 != 0 {
		k = n
		goto j
	}
	if n != 0 {
		k = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 66499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 122704
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+122245, b+32)
	a = m.M
	goto d
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
c:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if aV != 0 {
		goto S
	}
	c = 0
T:
	bT = m.G51
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = m.G17
	if c == r {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	if c == j {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if -1 < bW {
		goto B
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bX&64 == 0 {
		goto B
	}
	if r == 0 {
		goto U
	}
	x = 1
	if c == r {
		g = x
		goto a
	}
	if c == j {
		g = x
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if V != 0 {
		goto V
	}
	W = c
W:
	if W == 0 {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if aW != r {
		W = aW
		goto W
	}
	g = x
a:
	G = g
l:
	a5 = G
Y:
	if a5 == 0 {
		goto Z
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(o)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = a6
	if H == a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	b3 = m.G21
	a9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < a9 {
		goto aa
	}
	b4 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b4))) = a9 + 1
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if I == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b5 = m.G21
	if e == 0 {
		h = b5
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = m.G21
	if 1073741823 < bf {
		h = b6
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	b7 = m.G21
	if bg != 0 {
		h = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b8 = m.G21
	h = b8
	goto b
F:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto ab
	}
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ap, bI)
	a = m.M
	if bJ == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aq = Fn2728(m, S)
	a = m.M
	if aq == 0 {
		goto c
	}
	f = aq
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
H:
	bP = m.Env.PyObject_GetAttr(m, i, av)
	a = m.M
	s = bP
	goto I
J:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
ad:
	T = 2
	U = b + 56
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		D = T
		E = U
		l = v
		q = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	D = T
	E = U
	l = v
	q = u
	goto f
S:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c = bS
	goto T
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+92))
	J = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	if J == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bo = m.G1
	Fn2709(m, bo+66486, 919, bo+4148)
	a = m.M
	h = 0
	goto b
B:
	b1 = m.Env.PyErr_GivenExceptionMatches(m, c, r)
	a = m.M
	if b1 != 0 {
		goto k
	}
	b2 = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	a5 = b2
	goto Y
U:
	a0 = 1
	if c == j {
		g = a0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ab == 0 {
		goto ae
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= a1 {
		goto af
	}
	G = 0
	goto l
X:
	bY = m.G15
	if r == bY {
		g = x
		goto a
	}
	aa = c
ag:
	if aa == 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aZ != j {
		aa = aZ
		goto ag
	}
	g = x
	goto a
V:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if !(1 <= aX) {
		G = 0
		goto l
	}
	X = V + 16
	Y = aX + -1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = base.B2i32(aY == r) | base.B2i32(aY == j)
	if Z != 0 {
		g = Z
		goto a
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -1
		goto ai
	}
	g = Z
	goto a
ah:
	bZ = m.G15
	G = base.B2i32(j == bZ)
	goto l
ae:
	ae = c
aj:
	if ae == 0 {
		goto ak
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if a4 != j {
		ae = a4
		goto aj
	}
	g = a0
	goto a
af:
	ac = ab + 16
	ad = a1 + -1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = base.B2i32(a2 == j)
	if a2 == j {
		g = a3
		goto a
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto al
	}
	g = a3
	goto a
ak:
	b0 = m.G15
	g = base.B2i32(j == b0)
	goto a
}
func Fn3344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a5, b, d, R, a6, t, S, E, T, F, U, a7, a8, G, V int32
	var H, W, u, a9, ba, bb, bc, bd, X, I, J, Y, be, Z, aa, K int32
	var h, i, bf, bg, bh, bi, ab, ac, e, ad, bj, L, bk, l, ae, af int32
	var bl, bm, bn, ag, f, bo, bp, N, O, ah, ai, aj, ak, al, n, j int32
	var am, an, v, ao, ap, aq, ar, as, at, bq, au, br, av, bs, bt, c int32
	var o, p, bu, bv, P, Q, aw, ax, ay, az, q, k, aA, aB, w, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bw, bx, aM, aN, aO, aP, aQ int32
	var g, aR, x, y, aS, aT, z, aU, aV, aW, aX, r, A, by, bz, bA int32
	var B, aY, aZ, C, a0, a1, a2, a3, a4, s int32
	var bB int64
	_, _ = bb, bA
	D = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == D {
		s = D
		goto c
	}
	R = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bB = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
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
	S = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+122245, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a4 = m.G1
	Fn3186(m, a4+1036, 381, a4+2222)
	a = m.M
	s = D
c:
	m.G0 = b + 80
	return s
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 1082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27185
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, A+122245, b+32)
	a = m.M
	goto d
C:
	r = h + 2
	goto b
D:
	r = h + 3
	goto b
f:
	ac = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[29])))
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bj, L, bk)
	a = m.M
	if l == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		f = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	f = l
o:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = m.G27
	if bo == bp {
		goto F
	}
	al = b + 68
	n = f
	j = 0
	am = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	an = 0
	v = Fn3185(m, n, al, am, an)
	a = m.M
	if j == an {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if v != 0 {
		goto H
	}
	g = 385
a:
	aR = m.G1
	Fn3186(m, aR+1036, g, aR+2222)
	a = m.M
	x = 0
I:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aW {
		s = x
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		s = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = x
	goto c
q:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto J
	}
	I = l2
	J = b + 56 + l2<<2
	Y = X
K:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if be == 0 {
		r = I
		goto b
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto K
	}
	K = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = K
	i = b + 56 + K<<2
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf == 0 {
		r = h
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bg != 0 {
		goto M
	}
	r = h + 1
	goto b
z:
	bc = m.G1
	bd = Fn3269(m, l3, S, b+64, d, b+56, l2, t, bc+1082, 1)
	a = m.M
	if bd < 0 {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a7 = m.G1
	a8 = Fn3269(m, l3, S, b+64, d, b+56, l2, t, a7+1082, 1)
	a = m.M
	if a8 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto m
M:
	bh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bi == 0 {
		goto D
	}
	ab = h + 4
	if ab != 2 {
		h = ab
		i = i + 16
		goto L
	}
	goto f
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto r
	}
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, af, bm)
	a = m.M
	if bn != 0 {
		goto R
	}
	g = 385
	goto a
r:
	ag = Fn3193(m, L)
	a = m.M
	if ag != 0 {
		f = ag
		goto o
	}
	g = 385
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
F:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
S:
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
T:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	al = b + 64
	n = N
	j = O
	am = 3
	goto G
H:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[31])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if av == 0 {
		goto U
	}
	bs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	c = bs
V:
	o = 386
	if c == 0 {
		g = o
		goto a
	}
	p = m.Env.PyDict_Copy(m, d)
	a = m.M
	if p == 0 {
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G27
	if bu == bv {
		goto X
	}
	q = c
	k = 0
	aA = b + 68
	aB = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	w = m.Env.PyObject_VectorcallDict(m, q, aA, aB, p)
	a = m.M
	if k == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if w == 0 {
		g = o
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
Z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aM = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), aL)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if aM != 0 {
		x = aM
		goto I
	}
	g = 387
	goto a
U:
	bt = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	c = bt
	goto V
W:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		g = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = o
	goto a
X:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ab:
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
	q = P
	k = Q
	aA = b + 64
	aB = 2
	goto Y
}
func Fn3345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a8, b, f, U, a9, t, V, D, W, E, X, ba, bb, F, Y int32
	var G, Z, u, bc, bd, be, bf, bg, aa, H, I, ab, bh, ac, ad, J int32
	var h, i, bi, bj, bk, bl, ae, bm, g, af, bn, ag, bo, ah, bp, bq int32
	var c, br, bs, bt, bu, ai, aj, bv, v, bw, bx, by, ak, K, bz, bA int32
	var l, L, al, am, N, bB, bC, n, an, ao, ap, aq, ar, as, bD, at int32
	var bE, au, bF, bG, d, O, P, o, bH, bI, Q, R, av, aw, ax, ay int32
	var p, j, az, aA, aB, aC, aD, S, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, e, w, aP, aQ, aR, T, aS, q, aT, aU, k, x, aV int32
	var aW, y, aX, aY, aZ, a0, r, z, bJ, bK, bL, A, a1, a2, B, a3 int32
	var a4, a5, a6, a7, s int32
	var bM int64
	_, _ = be, bL
	C = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == C {
		s = C
		goto c
	}
	U = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bM = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto m
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, u+122245, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a7 = m.G1
	Fn3186(m, a7+45239, 389, a7+2222)
	a = m.M
	s = C
c:
	m.G0 = b + 96
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 45290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27185
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, z+122245, b+32)
	a = m.M
	goto d
E:
	r = h + 2
	goto b
F:
	r = h + 3
	goto b
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[35])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == af {
		goto G
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	c = bp
H:
	if c != 0 {
		goto I
	}
	e = 393
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aR = m.G1
	Fn3186(m, aR+45239, e, aR+2222)
	a = m.M
	T = 0
	if c == T {
		k = T
		goto i
	}
	q = T
p:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		k = q
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		k = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = q
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aZ {
		s = k
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		s = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = k
	goto c
q:
	aa = (2 - l2) & 3
	if aa == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 80 + l2<<2
	ab = aa
K:
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if bh == 0 {
		r = H
		goto b
	}
	ac = H + 1
	ad = ab + -1
	if ad != 0 {
		H = ac
		I = I + 4
		ab = ad
		goto K
	}
	J = ac
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = J
	i = b + 80 + J<<2
L:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if bi == 0 {
		r = h
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bj != 0 {
		goto M
	}
	r = h + 1
	goto b
B:
	bf = m.G1
	bg = Fn3269(m, l3, V, b+64, f, b+80, l2, t, bf+45290, 1)
	a = m.M
	if bg < 0 {
		goto d
	}
	goto q
m:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto f
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	ba = m.G1
	bb = Fn3269(m, l3, V, b+64, f, b+80, l2, t, ba+45290, 1)
	a = m.M
	if bb < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto n
M:
	bk = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bk == 0 {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bl == 0 {
		goto F
	}
	ae = h + 4
	if ae != 2 {
		h = ae
		i = i + 16
		goto L
	}
	goto f
G:
	bq = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	c = bq
	goto H
r:
	aS = m.G1
	Fn3186(m, aS+45239, 395, aS+2222)
	a = m.M
	q = 0
	goto p
I:
	br = m.G22
	if c == br {
		goto s
	}
	bs = m.G21
	if c == bs {
		goto s
	}
	bt = m.G5
	if c != bt {
		goto R
	}
s:
	bu = m.G22
	aj = base.B2i32(c == bu)
S:
	if aj != 0 {
		goto T
	}
	bv = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto r
R:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto S
	}
	e = 394
	goto a
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	e = aO
	goto a
T:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[36])))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto V
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, g, at)
	a = m.M
	d = bF
W:
	O = 396
	if d == 0 {
		e = O
		goto a
	}
	P = m.Env.PyNumber_TrueDivide(m, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if P == 0 {
		goto u
	}
	o = m.Env.PyDict_Copy(m, f)
	a = m.M
	if o == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = m.G27
	if bH == bI {
		goto X
	}
	p = d
	j = 0
	az = b + 68
	aA = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aB = m.Env.PyObject_VectorcallDict(m, p, az, aA, o)
	a = m.M
	if j == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aB == 0 {
		e = O
		goto a
	}
	q = aB
	goto p
U:
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = m.G26
	if bx != by {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
aa:
	K = 395
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[38])))
	l = Fn3315(m, b+92, bA)
	a = m.M
	if l == 0 {
		e = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto y
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = am
	if am != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bB = m.G17
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	n = Fn3185(m, bC, b+68, -2147483647, N)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if n == 0 {
		e = K
		goto a
	}
	ap = 0
	Fn3219(m, n, ap, ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = K
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = 395
	if ar == 0 {
		aN = n
		aO = as
		goto t
	}
	e = as
	goto a
Z:
	ak = Fn3313(m, v, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if ak == 0 {
		goto r
	}
	goto aa
V:
	bG = m.Env.PyObject_GetAttr(m, g, at)
	a = m.M
	d = bG
	goto W
u:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		e = O
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	aM = 396
	if aL != 0 {
		e = aM
		goto a
	}
	aN = d
	aO = aM
	goto t
X:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	p = Q
	j = R
	az = b + 64
	aA = 2
	goto Y
}
func Fn3521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 107606
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 122704
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, x+122245, c)
	a = m.M
a:
	aQ = m.G1
	Fn3370(m, aQ+107599, 422, aQ+3301)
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
	Fn3355(m, r)
	a = m.M
	Fn3355(m, p)
	a = m.M
	Fn3355(m, s)
	a = m.M
	aJ = m.G1
	Fn3370(m, aJ+107599, q, aJ+3301)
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
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40])))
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
	aU = Fn3462(m, l3, l1+l2<<2, c+64, c+60, l2, D, aT+107606)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 107606
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u + 122704
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+122245, c+32)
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
	ac = Fn3522(m, b, a6)
	a = m.M
	if ac < 0 {
		goto k
	}
	if ac != 0 {
		goto e
	}
	a7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[42])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[41])))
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
	n = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[43])))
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
	bv = m.G26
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
	am = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[41])))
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
	be = m.G22
	if h == be {
		goto w
	}
	bf = m.G21
	if h == bf {
		goto w
	}
	bg = m.G5
	if h != bg {
		goto W
	}
w:
	bh = m.G22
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
	ba = m.G25
	if G == ba {
		goto f
	}
	bb = m.G24
	if G != bb {
		goto Y
	}
	if b == l {
		goto e
	}
	goto f
Y:
	bc = m.G26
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
		goto Z
	}
y:
	bt = m.G22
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
	bm = m.G25
	if I == bm {
		goto g
	}
	bn = m.G24
	if I != bn {
		goto ab
	}
	if b != n {
		goto g
	}
	o = 1
	goto h
ab:
	bo = m.G26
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
	bw = m.G24
	if L != bw {
		goto ac
	}
	bx = m.G24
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
	bA = m.G25
	if L == bA {
		bB = m.G25
		bC = *(*int32)(unsafe.Add(a, uint32(bB)+44))
		bD = m.T0[bC].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		y = bD
		goto A
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[44])))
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
	bL = m.G26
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
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[45])))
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
	B = Fn3509(m, c+64, 3, b0+b1+1, at<<(uint(au)%32)>>(uint(av)%32)+int32(uint32(at)>>(uint(aw)%32))&ax|(as<<(uint(au)%32)>>(uint(av)%32)+int32(uint32(as)>>(uint(aw)%32))&ax))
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
	bM = m.G24
	if N != bM {
		goto ag
	}
	bN = m.G24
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
	bQ = m.G25
	if N == bQ {
		bR = m.G25
		bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
		bT = m.T0[bS].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bT
		goto C
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[44])))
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
func Fn3604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a7, b, a8, K, L, Z, a9, ba, k, w, bb, bc, bd, x, aa int32
	var d, ab, ac, be, bf, l, ad, ae, af, y, bg, bh, bi, ag, ah, ai int32
	var aj, ak, bj, bk, bl, bm, bn, bo, bp, c, al, am, an, bq, br, bs int32
	var bt, ao, ap, e, bu, aq, bv, bw, bx, by, bz, g, bA, bB, ar, bC int32
	var bD, bE, z, N, as, at, au, av, aw, p, ax, O, P, Q, bF, bG int32
	var R, ay, bH, bI, S, bJ, bK, T, n, az, aA, aB, aC, aD, aE, aF int32
	var bL, bM, bN, bO, bP, bQ, bR, A, aG, aH, f, bS, bT, aI, aJ, h int32
	var bU, bV, aK, B, aL, bW, aM, bX, bY, bZ, U, C, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, V, W, aW, D, q, E, F, aX, aY, G, H int32
	var I, aZ, a0, o, r, a1, X, s, t, a2, a3, j, i, J, a4, a5 int32
	var a6, u, v int32
	var b0 int64
	_, _, _, _ = bd, bi, bn, bP
	Y = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	a8 = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	if l3 == Y {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 54399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122704
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, y+122245, b+32)
	a = m.M
a:
	a6 = m.G1
	Fn3370(m, a6+54381, 1425, a6+3301)
	a = m.M
	u = 0
	v = b
d:
	m.G0 = v + 96
	return u
c:
	J = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if J == 0 {
		u = j
		v = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		u = j
		v = i
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		u = j
		v = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = j
	v = i
	goto d
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if aj == 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak != 0 {
		goto G
	}
F:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = m.G1
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, bk+64768, b)
	a = m.M
H:
	al = 0
	D = al
	q = l
	E = 1426
	F = al
m:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if F == 0 {
		o = D
		r = E
		goto e
	}
	G = D
	H = E
	I = F
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		o = G
		r = H
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0
	if a0 != 0 {
		o = G
		r = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	o = G
	r = H
e:
	a1 = m.G1
	Fn3370(m, a1+54381, r, a1+3301)
	a = m.M
	X = 0
	if o == X {
		j = X
		i = b
		goto c
	}
	s = o
	t = X
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		j = t
		i = b
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		j = t
		i = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = t
	i = b
	goto c
J:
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
h:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
K:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+88, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if l != 0 {
		goto E
	}
	af = m.G1
	Fn3370(m, af+54381, 1426, af+3301)
	a = m.M
	j = 0
	i = b
	goto c
k:
	if l2 != 1 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	d = x
	goto h
l:
	a9 = m.G1
	ba = Fn3462(m, l3, l1+l2<<2, b+88, b+84, l2, K, a9+54399)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ba < 0 {
		goto J
	}
	if l2 != 0 {
		d = k
		goto h
	}
	if k != 0 {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 54399
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w + 122704
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, w+122245, b+64)
	a = m.M
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto l
N:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bq = m.G22
	if c == bq {
		goto r
	}
	br = m.G21
	if c == br {
		goto r
	}
	bs = m.G5
	if c != bs {
		goto O
	}
r:
	bt = m.G22
	ap = base.B2i32(c == bt)
P:
	if ap != 0 {
		goto Q
	}
	f = c
f:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = m.G24
	if bS != bT {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		h = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aI + 1
	h = f
s:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G28
	if bU != bV {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= B {
		goto t
	}
	if B <= aK>>1 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aL + 1
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B + 1
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bW+B<<2))) = h
g:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aU = aR
		goto U
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aU = aT
U:
	s = f
	t = aU
	goto o
G:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[48])))
	c = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l, bp)
	a = m.M
	if c != 0 {
		goto N
	}
	goto H
O:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto P
	}
	o = c
	r = 1427
	goto e
v:
	G = c
	H = 1427
	I = e
	goto I
i:
	aW = m.G1
	Fn3370(m, aW+54381, W, aW+3301)
	a = m.M
	s = V
	t = 0
	goto o
w:
	V = c
	W = 1428
	goto i
Q:
	e = Fn3380(m, c, -1, 1)
	a = m.M
	if e == 0 {
		V = c
		W = 1427
		goto i
	}
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[49])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bv == 0 {
		bw = m.G1
		bx = m.G38
		by = *(*int32)(unsafe.Add(a, uint32(bx)))
		m.Env.PyErr_SetString(m, by, bw+65428)
		a = m.M
		goto v
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	g = m.Env.PyLong_FromLong(m, bz)
	a = m.M
	if g == 0 {
		goto v
	}
	bA = m.G5
	if g != bA {
		goto V
	}
	bB = m.G5
	if e != bB {
		goto x
	}
	n = 1
b:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if n != 0 {
		goto W
	}
	f = c
	goto f
j:
	n = base.B2i32(T == 0)
	goto b
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = bJ - bK
	goto j
A:
	if 0 <= S {
		n = S
		goto b
	}
	D = c
	q = g
	E = 1427
	F = e
	goto m
x:
	bH = m.Env.PyObject_RichCompare(m, e, g, int32(2))
	a = m.M
	bI = Fn3472(m, bH)
	a = m.M
	S = bI
	goto A
V:
	if e == g {
		n = 1
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = m.G25
	if ar == bC {
		bD = Fn3523(m, e, g)
		a = m.M
		S = bD
		goto A
	}
	bE = m.G24
	if ar != bE {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z != N {
		goto Y
	}
	p = int32(uint32(z) >> 3)
Z:
	if p == 0 {
		n = 1
		goto b
	}
	if p == 1 {
		goto X
	}
	ax = p<<2 + 8
	O = p
	P = e + ax
	Q = g + ax
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bF - bG
	if uint32(O) < 2 {
		T = R
		goto j
	}
	ay = -4
	if R == 0 {
		O = O + -1
		P = P + ay
		Q = Q + ay
		goto aa
	}
	T = R
	goto j
Y:
	as = 3
	at = z & as
	if at != N&as {
		n = 0
		goto b
	}
	au = 0
	av = 3
	aw = int32(uint32(z) >> (uint(av) % 32))
	if base.B2i32(aw-int32(uint32(N)>>(uint(av)%32)) != au)&base.B2i32(at != 1) != 0 {
		n = au
		goto b
	}
	p = aw
	goto Z
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if aE == 0 {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF != 0 {
		goto ac
	}
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = m.G1
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, bM+64768, b+16)
	a = m.M
	goto w
ac:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[48])))
	A = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	if A == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		f = A
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		f = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = A
	goto f
R:
	aJ = m.Env.PyNumber_Long(m, f)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto s
	}
	V = f
	W = 1429
	goto i
B:
	D = f
	q = h
	E = 1429
	F = aV
	goto m
S:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	U = 0
	C = m.Env.PyObject_VectorcallMethod(m, bZ, b+88, int32(-2147483646), U)
	a = m.M
	if C == U {
		aV = U
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto g
t:
	aM = 0
	bX = m.Env.PyList_Append(m, d, h)
	a = m.M
	if aM <= bX {
		goto g
	}
	aV = aM
	goto B
}
func Fn5272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aS, b, L, r, N, A, O, B, P, C, Q, aT, aU, D, R int32
	var E, S, F, T, s, aV, aW, aX, aY, aZ, U, V, G, H, a0, I int32
	var J, j, k, a1, a2, a3, a4, W, d, X, f, l, Y, a5, a6, c int32
	var Z, aa, ab, ac, ad, ae, n, af, a7, a8, e, ag, ah, ai, aj, ak int32
	var a9, ba, al, t, am, bb, bc, bd, be, u, an, ao, bf, bg, bh, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, o, aA, h, i, aB, aC int32
	var aD, aE, g, v, aF, aG, aH, aI, aJ, aK, p, w, bi, bj, bk, x int32
	var aL, aM, y, aN, aO, z, aP, aQ, aR, q int32
	var bl, bm int64
	_, _ = aX, bk
	K = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == K {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto m
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 47540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+122245, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aR = m.G1
	Fn4944(m, aR+47489, 823, aR+3579)
	a = m.M
	q = 0
f:
	m.G0 = b + 96
	return q
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 47540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, w+122245, b+32)
	a = m.M
	goto d
C:
	p = k + 2
	goto a
D:
	p = k + 3
	goto a
E:
	p = l2 + H
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
F:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	Y = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483645), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if c == 0 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
I:
	ae = 0
	n = m.Env.PyList_New(m, ae)
	a = m.M
	if n == ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	af = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if e != 0 {
		goto K
	}
	o = 825
h:
	aA = m.G1
	Fn4944(m, aA+47489, o, aA+3579)
	a = m.M
	h = e
	i = 0
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h == 0 {
		g = i
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		g = i
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = i
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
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
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if f == 0 {
		q = g
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		q = g
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		q = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = g
	goto f
v:
	U = 3
	V = l2 & U
	if V == U {
		J = l2
		goto L
	}
	G = b + 80 + l2<<2
	H = 0
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 == 0 {
		goto E
	}
	I = H + 1
	if V^I != 3 {
		G = G + 4
		H = I
		goto M
	}
	J = l2 + I
L:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + J<<2
	k = J
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		p = k
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto O
	}
	p = k + 1
	goto a
z:
	aY = m.G1
	aZ = Fn5146(m, l3, N, b+64, b+80, l2, r, aY+47540)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto v
m:
	if l2 != 3 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto g
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aT = m.G1
	aU = Fn5146(m, l3, N, b+64, b+80, l2, r, aT+47540)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
A:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto D
	}
	W = k + 4
	if W != 3 {
		j = j + 16
		k = W
		goto N
	}
	goto g
H:
	az = m.G1
	Fn4944(m, az+47489, 824, az+3579)
	a = m.M
	g = 0
	goto b
J:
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
	ax = m.G1
	Fn4944(m, ax+47489, 825, ax+3579)
	a = m.M
	ay = 0
	h = ay
	i = ay
	goto k
G:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	au = m.G1
	Fn4944(m, au+47489, 824, au+3579)
	a = m.M
	g = 0
	goto b
K:
	ak = m.Env.PySequence_Contains(m, e, f)
	a = m.M
	if !(0 <= ak) {
		o = 830
		goto h
	}
	if ak != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = m.G28
	if a9 != ba {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al <= t {
		goto y
	}
	if t <= al>>1 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t + 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bb+t<<2))) = f
c:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[53])))
	bh = m.Env.PyObject_SetItem(m, d, bg, c)
	a = m.M
	if 0 <= bh {
		goto X
	}
	o = 832
	goto h
V:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	u = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto Y
	}
	o = 831
	goto h
y:
	bc = m.Env.PyList_Append(m, e, f)
	a = m.M
	if 0 <= bc {
		goto c
	}
	o = 831
	goto h
Y:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
X:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		h = e
		i = ap
		goto k
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	h = e
	i = ar
	goto k
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6139(m, l0)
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
	Fn6240(m)
	a = m.M
	Fn6125(m, bO+35496, 60, bO+2338)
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
	cI = Fn6239(m)
	a = m.M
	if cI != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	bA = m.G1
	if n != 0 {
		goto M
	}
	bB = 27185
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA + bB
	cJ = m.G17
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bA+52540, b+48)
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
	cB = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[58])))
	cC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cD = m.G26
	if cC == cD {
		j = N
		goto P
	}
	bk = Fn6247(m, N, cB)
	a = m.M
	if bk == 0 {
		goto w
	}
	j = bk
P:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[59])))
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
	O = Fn6244(m, b+68, 3, cG+cH+1, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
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
	b7 = m.G29
	if aO == b7 {
		goto Q
	}
	b8 = m.G28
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
	b4 = m.G18
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn6151(m, aG, b5)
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
	b2 = m.G28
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
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.Env.PyErr_SetString(m, bU, bS+36199)
	a = m.M
	goto a
V:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = au + 115234
		bV = m.G41
		bW = *(*int32)(unsafe.Add(a, uint32(bV)))
		bX = m.Env.PyErr_Format(m, bW, au+8717, b)
		a = m.M
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = m.G28
	if E == bY {
		goto W
	}
	bZ = m.G29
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
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, ca+122329, b+16)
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
	aW = 27185
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + aW
	ce = m.G17
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aV+52540, b+32)
	a = m.M
	R = al
	goto e
ac:
	aW = 122704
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
	cj = Fn6238(m, ci)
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
	cm = m.G26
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
	co = m.G24
	if ap == co {
		cp = m.G24
		cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
		cr = m.T0[cq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		e = cr
		goto i
	}
	cs = m.G25
	if ap == cs {
		ct = m.G25
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		e = cv
		goto i
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[58])))
	cy = m.Env.PyObject_Format(m, i, cx)
	a = m.M
	e = cy
	goto i
M:
	bB = 122704
	goto N
}
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bT = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 16073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27185
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, A+122245, b)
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
	Fn6592(m, be+16047, 102, be+1845)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 16073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27185
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+122245, b+32)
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
	Z = m.G21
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
	bn = Fn6643(m, l3, ah, b+64, S, b+80, l2, z, bm+16073, S)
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
	bi = Fn6643(m, l3, ah, b+64, P, b+80, l2, z, bh+16073, P)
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
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = Fn6657(m, f, bC)
	a = m.M
	if bD != 0 {
		goto V
	}
	Fn6658(m, f, d, s, c)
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
	Fn6592(m, a4+16047, w, a4+1845)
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
	bz = m.G21
	bA = m.G22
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
	Fn6592(m, ab+16047, 104, ab+1845)
	a = m.M
	Fn6665(m, f, b+64, b+92, b+88)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[62])))
	g = Fn6581(m, bE)
	a = m.M
	if g != 0 {
		goto Y
	}
	u = 0
	v = D
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6658(m, f, d, s, c)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[63])))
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
	bJ = m.G21
	aN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aN {
		goto ad
	}
	bK = m.G21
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
	Fn6658(m, f, d, s, c)
	a = m.M
	bL = m.G21
	k = e
	l = bL
	goto b
ac:
	bM = m.Env.PyThreadState_Get(m)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn6661(m, bM, bN, bO, bP)
	a = m.M
	Fn6658(m, f, d, s, c)
	a = m.M
	w = 108
	goto h
}
func Fn6842(m *base.Module, l0 int32, l1 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[65])))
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
	Fn6726(m, bm+36784, u, bm+1482)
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
	bq = m.G13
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
	Q = Fn6733(m, P)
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[65])))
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
	bC = m.G27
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
	s = Fn6723(m, z, az, aA)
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
	bD = m.G17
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
	bF = Fn6823(m, p, k)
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
	Fn6726(m, I+36784, 186, I+1482)
	a = m.M
	Fn6824(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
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
	ad = 188
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12537)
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
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn6733(m, V)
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
	bL = m.G15
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G13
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
	aY = Fn6733(m, ac)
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
	Fn6759(m, B, t, t, t)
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
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+50997)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn6843(m *base.Module, l0 int32, l1 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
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
	Fn6726(m, bm+36729, u, bm+1482)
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
	bq = m.G13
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
	Q = Fn6733(m, P)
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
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
	bC = m.G27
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
	s = Fn6723(m, z, az, aA)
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
	bD = m.G17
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
	bF = Fn6823(m, p, k)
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
	Fn6726(m, I+36729, 196, I+1482)
	a = m.M
	Fn6824(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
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
	ad = 198
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12537)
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
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn6733(m, V)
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
	bL = m.G15
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G13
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
	aY = Fn6733(m, ac)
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
	Fn6759(m, B, t, t, t)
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
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+50997)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn6844(m *base.Module, l0 int32, l1 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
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
	Fn6726(m, bm+37617, u, bm+1482)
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
	bq = m.G13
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
	Q = Fn6733(m, P)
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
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
	bC = m.G27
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
	s = Fn6723(m, z, az, aA)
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
	bD = m.G17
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
	bF = Fn6823(m, p, k)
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
	Fn6726(m, I+37617, 211, I+1482)
	a = m.M
	Fn6824(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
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
	ad = 213
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12537)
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
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn6733(m, V)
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
	bL = m.G15
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G13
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
	aY = Fn6733(m, ac)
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
	Fn6759(m, B, t, t, t)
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
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+50997)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn6845(m *base.Module, l0 int32, l1 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[72])))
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
	Fn6726(m, bm+37562, u, bm+1482)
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
	bq = m.G13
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
	Q = Fn6733(m, P)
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[72])))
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
	bC = m.G27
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
	s = Fn6723(m, z, az, aA)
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
	bD = m.G17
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
	bF = Fn6823(m, p, k)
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
	Fn6726(m, I+37562, 226, I+1482)
	a = m.M
	Fn6824(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[73])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 228
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12537)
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
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn6733(m, V)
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
	bL = m.G15
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G13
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
	aY = Fn6733(m, ac)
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
	Fn6759(m, B, t, t, t)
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
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+50997)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn6846(m *base.Module, l0 int32, l1 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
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
	n = 232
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
	Fn6726(m, bm+38063, u, bm+1482)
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
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 232
	goto d
q:
	Q = Fn6733(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 232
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[74])))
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
	bC = m.G27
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
	s = Fn6723(m, z, az, aA)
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
	bD = m.G17
	H = 236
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
	bF = Fn6823(m, p, k)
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
	Fn6726(m, I+38063, 236, I+1482)
	a = m.M
	Fn6824(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[75])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 238
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12537)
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
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn6733(m, V)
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
	bL = m.G15
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 238
	goto a
w:
	aY = Fn6733(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 238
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
	Fn6759(m, B, t, t, t)
	a = m.M
	ae = 238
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
	d = 238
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
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+50997)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn6847(m *base.Module, l0 int32, l1 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[76])))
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
	n = 242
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
	Fn6726(m, bm+38006, u, bm+1482)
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
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 242
	goto d
q:
	Q = Fn6733(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 242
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
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[64])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[76])))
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
	bC = m.G27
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
	s = Fn6723(m, z, az, aA)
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
	bD = m.G17
	H = 246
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
	bF = Fn6823(m, p, k)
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
	Fn6726(m, I+38006, 246, I+1482)
	a = m.M
	Fn6824(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[77])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 248
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12537)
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
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn6733(m, V)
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
	bL = m.G15
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 248
	goto a
w:
	aY = Fn6733(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 248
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
	Fn6759(m, B, t, t, t)
	a = m.M
	ae = 248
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
	d = 248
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
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+50997)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn7286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bB = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+122245, b)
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
	Fn7159(m, aZ+92280, 39, aZ+2508)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, t+122245, b+32)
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
	af = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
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
	Fn7159(m, aE+92280, i, aE+2508)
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
	a8 = Fn7287(m, l3, P, b+64, b+96, l2, p, a7+92332)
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
	a3 = Fn7287(m, l3, P, b+64, b+96, l2, p, a2+92332)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[82])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[83])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[85])))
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
func Fn7758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a3, b, a4, E, F, Q, G, a5, a6, j, v, a7, a8, a9, w int32
	var R, c, ba, S, bb, T, bc, x, bd, be, bf, U, V, bg, g, y int32
	var W, bh, H, bi, q, X, Y, bj, bk, bl, Z, l, aa, ab, ac, ad int32
	var bm, ae, bn, af, bo, bp, I, bq, ag, br, bs, ah, bt, ai, bu, bv int32
	var n, bw, aj, ak, al, am, bx, J, by, r, an, ao, bz, bA, bB, bC int32
	var bD, ap, f, bE, aq, bF, ar, bG, bH, d, z, as, bI, at, bJ, au int32
	var bK, bL, o, bM, bN, K, L, av, aw, ax, ay, s, az, p, aA, aB int32
	var A, aC, aD, aE, aF, aG, aH, bO, bP, aI, bQ, aJ, bR, e, bS, aK int32
	var bT, aL, bU, bV, aM, aN, aO, aP, aQ, t, aR, bW, aS, aT, bX, aU int32
	var bY, aV, aW, bZ, aX, b0, B, k, i, aY, b1, C, N, O, aZ, h int32
	var D, a0, a1, a2, u int32
	var b2 int64
	_, _ = a9, bf
	P = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	a4 = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	if l3 == P {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 73859
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122704
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, x+122245, b)
	a = m.M
b:
	a2 = m.G1
	Fn7562(m, a2+73763, 1609, a2+2283)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
l:
	y = 1615
	if g == 0 {
		t = y
		goto e
	}
	W = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[88])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[89])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if q == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		l = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	l = q
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if g == l {
		goto B
	}
	bm = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if af == 0 {
		goto C
	}
	bo = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	I = bo
D:
	if I != 0 {
		h = I
		goto c
	}
	t = 1616
e:
	aR = m.G1
	Fn7562(m, aR+73763, t, aR+2283)
	a = m.M
	h = 0
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		u = h
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		u = h
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		u = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = h
	goto d
E:
	bg = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	g = bg
	goto l
F:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	ba = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[87])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if T == 0 {
		goto E
	}
	bc = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	g = bc
	goto l
j:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto g
k:
	G = 0
	a5 = m.G1
	a6 = Fn7687(m, l3, l1+l2<<2, b+56, G, b+52, l2, E, a5+73859, G)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < G {
		goto F
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 73859
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122704
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+122245, b+32)
	a = m.M
	goto b
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto k
p:
	if 1073741823 < N {
		h = C
		goto c
	}
	aZ = N + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		h = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = C
	goto c
a:
	aY = m.G1
	Fn7562(m, aY+73763, k, aY+2283)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	C = 0
	N = b1
	O = i
	goto p
f:
	k = 1620
	i = B
	goto a
q:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	b0 = m.G5
	B = b0
	goto f
I:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = m.G5
	aV = 1620
	if 1073741823 < aU {
		k = aV
		i = bY
		goto a
	}
	aW = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	bZ = m.G5
	if aW != 0 {
		k = aV
		i = bZ
		goto a
	}
	aX = d
	goto q
J:
	bW = m.G5
	aS = 1620
	if 1073741823 < z {
		k = aS
		i = bW
		goto a
	}
	aT = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	bX = m.G5
	if aT == 0 {
		aX = f
		goto q
	}
	k = aS
	i = bX
	goto a
r:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		t = y
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		t = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = y
	goto e
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto K
	}
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, Y, bk)
	a = m.M
	if bl == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	Z = Fn7565(m, H)
	a = m.M
	if Z == 0 {
		goto r
	}
	l = Z
	goto m
B:
	bq = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ag {
		goto L
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ag + 1
L:
	bs = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[90])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ai == 0 {
		goto M
	}
	bu = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	n = bu
N:
	bw = m.G5
	if n != 0 {
		goto O
	}
	k = 1619
	i = bw
	goto a
C:
	bp = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	I = bp
	goto D
M:
	bv = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	n = bv
	goto N
O:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	al = m.G5
	if n == al {
		e = al
		goto h
	}
	am = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[88])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[91])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bx, J, by)
	a = m.M
	if r == 0 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
t:
	bE = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[92])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ar == 0 {
		goto Q
	}
	bG = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	d = bG
R:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto J
	}
	if 1073741823 < z {
		goto u
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bI = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[90])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if au == 0 {
		goto S
	}
	bK = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	o = bK
T:
	if o == 0 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G27
	if bM == bN {
		goto U
	}
	s = d
	az = b + 60
	p = 0
	aA = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aB = 0
	A = Fn7547(m, s, az, aA, aB)
	a = m.M
	if p == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bO = m.G5
	if A == 0 {
		B = bO
		goto f
	}
	bP = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aI {
		e = A
		goto h
	}
	bQ = m.G5
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aJ
	if aJ != 0 {
		e = A
		goto h
	}
	bR = m.G5
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = A
h:
	bS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[87])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aL == 0 {
		goto W
	}
	bU = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, e)
	a = m.M
	aM = bU
X:
	if 0 <= aM {
		goto Y
	}
	k = 1622
	i = e
	goto a
P:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto Z
	}
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.G5
	bC = m.Env.PyErr_GivenExceptionMatches(m, ao, bA)
	a = m.M
	if bC == 0 {
		B = bB
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	bD = m.G5
	ap = Fn7565(m, J)
	a = m.M
	if ap == 0 {
		B = bD
		goto f
	}
	f = ap
	goto t
Q:
	bH = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	d = bH
	goto R
S:
	bL = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	o = bL
	goto T
U:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aw + 1
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	s = K
	az = b + 56
	p = L
	aA = 2
	goto V
W:
	bV = m.Env.PyObject_SetAttr(m, c, aK, e)
	a = m.M
	aM = bV
	goto X
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		h = e
		goto c
	}
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	C = e
	N = aO
	O = e
	goto p
}
func Fn9066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, N, a5, t, O, C, P, D, Q, a6, a7, E, R, F, S int32
	var u, a8, a9, ba, bb, bc, T, G, H, U, bd, V, W, I, j, k int32
	var be, bf, bg, bh, X, bi, Y, h, e, bj, Z, bk, bl, g, aa, ab int32
	var v, ac, ad, ae, af, ag, bm, J, bn, o, ah, ai, bo, bp, bq, aj int32
	var ak, al, f, br, am, bs, an, bt, bu, c, ao, ap, aq, ar, bv, bw int32
	var l, as, at, au, av, bx, by, p, aw, ax, bz, bA, K, L, ay, az int32
	var aA, aB, n, q, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, w int32
	var aN, aO, aP, aQ, aR, aS, aT, d, aU, i, x, aV, aW, y, aX, aY int32
	var r, z, bB, bC, bD, A, aZ, a0, B, a1, a2, a3, s int32
	var bE int64
	_, _ = ba, bD
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	bE = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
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
	O = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+122245, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a3 = m.G1
	Fn8890(m, a3+98637, 1936, a3+2197)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27185
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+122245, b+32)
	a = m.M
	goto c
E:
	r = j + 2
	goto b
F:
	r = j + 3
	goto b
f:
	bi = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[95])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Z == 0 {
		goto G
	}
	bk = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, e, Y)
	a = m.M
	g = bk
H:
	aa = 1937
	if g == 0 {
		d = aa
		goto a
	}
	ab = m.Env.PyObject_IsInstance(m, h, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab == -1 {
		goto I
	}
	if 1073741823 < v {
		goto n
	}
	ac = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ab != 0 {
		goto J
	}
	ad = m.G21
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto h
	}
	af = m.G21
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		s = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		s = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		s = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = i
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto K
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
L:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd == 0 {
		r = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto L
	}
	I = V
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = I
	k = b + 56 + I<<2
M:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		r = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto N
	}
	r = j + 1
	goto b
B:
	bb = m.G1
	bc = Fn8994(m, l3, O, b+64, b+56, l2, t, bb+99132)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a6 = m.G1
	a7 = Fn8994(m, l3, O, b+64, b+56, l2, t, a6+99132)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
N:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto F
	}
	X = j + 4
	if X != 2 {
		j = X
		k = k + 16
		goto M
	}
	goto f
G:
	bl = m.Env.PyObject_GetAttr(m, e, Y)
	a = m.M
	g = bl
	goto H
a:
	aU = m.G1
	Fn8890(m, aU+98637, d, aU+2197)
	a = m.M
	i = 0
	goto h
p:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	d = aT
	goto a
j:
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[96])))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto S
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	c = bt
T:
	if c == 0 {
		w = f
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
U:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	l = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
V:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	p = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483647), av)
	a = m.M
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
	if p == 0 {
		w = l
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G27
	if bz == bA {
		goto W
	}
	n = 0
	q = c
	aC = b + 68
	aD = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aE = Fn8876(m, q, aC, aD)
	a = m.M
	if n == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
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
	if aE != 0 {
		i = aE
		goto h
	}
	d = 1940
	goto a
I:
	if 1073741823 < v {
		d = aa
		goto a
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = 1937
	if ak == 0 {
		aS = g
		aT = al
		goto p
	}
	d = al
	goto a
J:
	ag = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[98])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
	bn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bm, J, bn)
	a = m.M
	if o == 0 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
	goto j
Y:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto y
	}
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ai, bp)
	a = m.M
	if bq != 0 {
		goto Z
	}
	d = 1940
	goto a
y:
	aj = Fn8893(m, J)
	a = m.M
	if aj != 0 {
		f = aj
		goto j
	}
	d = 1940
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
S:
	bu = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	c = bu
	goto T
t:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP <= 1073741823 {
		goto aa
	}
	d = 1940
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if c != 0 {
		goto t
	}
	d = 1940
	goto a
W:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
ab:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	n = L
	q = K
	aC = b + 64
	aD = 3
	goto X
aa:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = 1940
	if aQ != 0 {
		d = aR
		goto a
	}
	aS = c
	aT = aR
	goto p
}
func Fn9129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bw = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+122245, b)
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
	Fn8890(m, a3+104183, 2587, a3+2197)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27185
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+122245, b+32)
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
	bi = m.G27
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
	c = Fn8876(m, i, v, w)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[102])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[103])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	j = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[105])))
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[106])))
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
	bb = Fn8994(m, l3, W, b+64, b+80, l2, t, ba+105029)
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
	a6 = Fn8994(m, l3, W, b+64, b+80, l2, t, a5+105029)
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
	Fn8890(m, aQ+104183, 2590, aQ+2197)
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
	Fn8890(m, aO+104183, 2591, aO+2197)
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
func Fn9134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bw = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+122245, b)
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
	Fn8890(m, a3+104355, 2686, a3+2197)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27185
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+122245, b+32)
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
	bi = m.G27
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
	c = Fn8876(m, i, v, w)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[102])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[103])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	j = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[105])))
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[106])))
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
	bb = Fn8994(m, l3, W, b+64, b+80, l2, t, ba+105029)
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
	a6 = Fn8994(m, l3, W, b+64, b+80, l2, t, a5+105029)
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
	Fn8890(m, aQ+104355, 2689, aQ+2197)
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
	Fn8890(m, aO+104355, 2690, aO+2197)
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
func Fn9644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bB = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+122245, b)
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
	Fn9512(m, aZ+92309, 33, aZ+2533)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, t+122245, b+32)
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
	af = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[110])))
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
	Fn9512(m, aE+92309, i, aE+2533)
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
	a8 = Fn9645(m, l3, P, b+64, b+96, l2, p, a7+92332)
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
	a3 = Fn9645(m, l3, P, b+64, b+96, l2, p, a2+92332)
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
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[111])))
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
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[112])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[113])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[114])))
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
func Fn9805(m *base.Module) int32 {
	a := m.M
	var B, b, e, C, D, i, c, E, F, G, H, I, J, K, j, d int32
	var L, N, O, P, Q, R, k, f, S, l, n, T, o, p, U, q int32
	var g, V, W, r, h, X, Y, s, t, Z, u, v, aa, w, ab, ac int32
	var x, y, z, A int32
	var ad, ae int64
	B = m.G0
	b = B - 32
	m.G0 = b
	e = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	i = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))) = i
	if i == 0 {
		goto a
	}
	c = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	j = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	k = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))) = k
	if k == 0 {
		goto a
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	ad = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	l = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142]))) = w
	if w == 0 {
		goto a
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = m.G1
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[143]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ae = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144]))) = z
	if z != 0 {
		A = 0
		goto b
	}
a:
	A = -1
b:
	m.G0 = b + 32
	return A
}
func Fn9956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aT, b, g, H, l, aU, aV, d, aW, L, aX, N, I, aY, aZ int32
	var O, a0, a1, a2, a3, P, a4, a5, a6, a7, Q, a8, a9, ba, bb, R int32
	var bc, bd, be, bf, S, bg, bh, bi, n, bj, bk, T, U, bl, h, bm int32
	var bn, V, W, bo, i, bp, bq, X, Y, br, bs, e, bt, Z, bu, aa int32
	var bv, bw, bx, f, by, ab, bz, ac, bA, bB, ad, bC, c, bD, ae, af int32
	var bE, ag, bF, ah, J, bG, bH, o, bI, bJ, bK, ai, aj, p, ak, al int32
	var q, am, an, r, ao, ap, s, aq, ar, t, as, at, u, au, av, v int32
	var aw, ax, w, ay, az, aA, j, x, bL, aB, aC, y, aD, aE, z, aF int32
	var aG, A, aH, aI, B, aJ, aK, C, aL, aM, D, aN, aO, E, aP, aQ int32
	var bM, F, aR, bN, aS, bO, bP, k int32
	var G, bQ, bR, bS, bT, bU int64
	_ = bK
	K = 0
	aT = m.G0
	b = aT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	g = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	if l3 == K {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H <= -1 {
		goto a
	}
	if H == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	l = 0
	aU = m.G1
	aV = Fn9948(m, l3, l1+l2<<2, b+32, l, b+80, l, H, aU+16441, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV < l {
		goto y
	}
	if d != 0 {
		I = d
		goto z
	}
	aW = m.G22
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < L {
		goto A
	}
	aX = m.G22
	*(*int32)(unsafe.Add(a, uint32(aX))) = L + 1
A:
	N = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	I = N
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aY != 0 {
		goto B
	}
	aZ = m.G22
	O = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < O {
		goto C
	}
	a0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a0))) = O + 1
C:
	a1 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a2 != 0 {
		goto D
	}
	a3 = m.G22
	P = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < P {
		goto E
	}
	a4 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a4))) = P + 1
E:
	a5 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 != 0 {
		goto F
	}
	a7 = m.G21
	Q = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Q {
		goto G
	}
	a8 = m.G21
	*(*int32)(unsafe.Add(a, uint32(a8))) = Q + 1
G:
	a9 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
F:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba != 0 {
		goto H
	}
	bb = m.G21
	R = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < R {
		goto I
	}
	bc = m.G21
	*(*int32)(unsafe.Add(a, uint32(bc))) = R + 1
I:
	bd = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if be != 0 {
		goto J
	}
	bf = m.G21
	S = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < S {
		goto K
	}
	bg = m.G21
	*(*int32)(unsafe.Add(a, uint32(bg))) = S + 1
K:
	bh = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
J:
	bi = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj != 0 {
		h = n
		goto L
	}
	if 1073741823 < n {
		U = n
		goto M
	}
	bk = m.G5
	T = n + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = T
	U = T
M:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	h = U
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bm != 0 {
		i = h
		goto N
	}
	if 1073741823 < h {
		W = h
		goto O
	}
	bn = m.G5
	V = h + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = V
	W = V
O:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	i = W
N:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp != 0 {
		j = I
		x = i
		goto t
	}
	if 1073741823 < i {
		Y = i
		goto P
	}
	bq = m.G5
	X = i + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = X
	Y = X
P:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	j = I
	x = Y
t:
	if 1073741823 < x {
		goto Q
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = x + 1
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bM = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		k = bM
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	bN = m.G5
	if 1073741823 < aR {
		k = bN
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	bO = m.G5
	if aS != 0 {
		k = bO
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bP = m.G5
	k = bP
b:
	m.G0 = b + 128
	return k
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto p
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	aA = m.G1
	Fn9830(m, aA+16417, 141, aA+2063)
	a = m.M
	k = 0
	goto b
y:
	if d == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 16441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, o+122245, b)
	a = m.M
	goto a
r:
	if l2 != 0 {
		goto s
	}
	bs = m.G22
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	if e < 1073741824 {
		goto R
	}
	bt = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
S:
	bu = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
v:
	bw = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = m.G21
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	if f < 1073741824 {
		goto T
	}
	by = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
U:
	bz = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
w:
	bB = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	ad = 1073741824
	bC = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(bC)))
	if c < ad {
		goto V
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	af = c
W:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	J = af
x:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	bH = m.G22
	j = bH
	x = J
	goto t
X:
	aa = m.G22
	*(*int32)(unsafe.Add(a, uint32(aa))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	if 1073741821 < e {
		goto v
	}
	bv = m.G22
	*(*int32)(unsafe.Add(a, uint32(bv))) = e + 3
	goto v
R:
	Z = m.G22
	*(*int32)(unsafe.Add(a, uint32(Z))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if e != 1073741823 {
		goto X
	}
	goto S
Y:
	ac = m.G21
	*(*int32)(unsafe.Add(a, uint32(ac))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if 1073741821 < f {
		goto w
	}
	bA = m.G21
	*(*int32)(unsafe.Add(a, uint32(bA))) = f + 3
	goto w
T:
	ab = m.G21
	*(*int32)(unsafe.Add(a, uint32(ab))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	if f != 1073741823 {
		goto Y
	}
	goto U
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	if 1073741821 < c {
		J = 1073741824
		goto x
	}
	bF = m.G5
	ah = c + 3
	*(*int32)(unsafe.Add(a, uint32(bF))) = ah
	J = ah
	goto x
V:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	if c != 1073741823 {
		goto Z
	}
	af = ad
	goto W
}
