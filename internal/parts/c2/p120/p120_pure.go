//go:build !arm64 && !amd64

package p120

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p119"
	"math"
	"unsafe"
)

func Fn406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aZ, b, a0, Q, z, A, R, a1, a2, h, B, S, C, T, i int32
	var a3, U, V, a4, a5, a6, W, X, D, Y, E, v, n, F, Z, a7 int32
	var G, a8, o, aa, ab, a9, ba, bb, ac, d, bc, bd, H, I, ad, ae int32
	var af, ag, ah, j, p, ai, k, aj, ak, al, am, an, be, J, bf, q int32
	var ao, ap, bg, bh, bi, aq, ar, f, as, w, at, bj, bk, au, av, bl int32
	var bm, aw, bn, bo, r, K, ax, ay, az, aA, bp, L, bq, s, aB, aC int32
	var br, bs, bt, aD, aE, aF, aG, aH, e, bu, bv, N, O, aI, aJ, aK int32
	var aL, l, aM, t, aN, aO, aP, aQ, aR, aS, c, aT, x, aU, aV, g int32
	var y, aW, aX, aY, u int32
	var bw int64
	_ = a6
	P = 0
	aZ = m.G0
	b = aZ - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	a0 = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bw
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == P {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z <= -1 {
		goto b
	}
	if z == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 65748
	a3 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if -1 < l2 {
		goto A
	}
	U = i + 7192
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if -1 < l2 {
		goto C
	}
	V = i + 27538
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, i+124398, b)
	a = m.M
b:
	aY = m.G1
	Fn248(m, aY+65741, 591, aY+3496)
	a = m.M
	u = 0
c:
	m.G0 = b + 32
	return u
m:
	Z = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[1])))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if o == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		d = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	d = o
n:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G12
	if bc == bd {
		goto F
	}
	ah = b + 28
	j = 0
	p = d
	ai = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	k = Fn252(m, p, ah, ai)
	a = m.M
	if j == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if k == 0 {
		goto f
	}
	an = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if q == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
p:
	as = Fn366(m, F, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if as < 0 {
		goto I
	}
	if 1073741823 < w {
		goto q
	}
	at = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if as == 0 {
		goto r
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	au = m.Env.PySequence_Contains(m, k, bk)
	a = m.M
	if 0 <= au {
		goto J
	}
	c = 605
a:
	aT = m.G1
	Fn248(m, aT+65741, c, aT+3496)
	a = m.M
	x = 0
K:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		g = x
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		g = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = x
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		u = g
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		u = g
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = g
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	F = n
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
	n = v
	goto d
L:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= Y {
		n = D
		goto d
	}
	E = Y
	v = D
	goto h
M:
	if h == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
k:
	switch l2 {
	case 0:
		goto N
	case 1:
		goto L
	default:
		goto z
	}
l:
	a1 = m.G1
	a2 = Fn344(m, l3, l1+l2<<2, b+24, b+20, l2, z, a1+65748)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a2 < 0 {
		goto M
	}
	if h != 0 {
		F = h
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if S < 1073741824 {
		E = S
		v = B
		goto h
	}
	n = B
	goto d
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	goto l
N:
	C = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if T < 1073741824 {
		E = T
		v = C
		goto h
	}
	n = C
	goto d
A:
	U = i + 6718
	goto B
C:
	V = i + 124857
	goto D
f:
	ar = m.G1
	Fn248(m, ar+65741, 604, ar+3496)
	a = m.M
	g = 0
	goto g
E:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto P
	}
	a9 = m.G22
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ab, ba)
	a = m.M
	if bb == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ac = Fn268(m, G)
	a = m.M
	if ac == 0 {
		goto f
	}
	d = ac
	goto n
F:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ah = b + 24
	j = I
	p = H
	ai = 2
	goto G
H:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto t
	}
	bg = m.G22
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ap, bh)
	a = m.M
	if bi != 0 {
		goto S
	}
	c = 605
	goto a
t:
	aq = Fn268(m, J)
	a = m.M
	if aq != 0 {
		f = aq
		goto p
	}
	c = 605
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
i:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bv = m.G12
	if bu == bv {
		goto T
	}
	l = 0
	aM = b + 28
	t = e
	aN = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	aO = Fn252(m, t, aM, aN)
	a = m.M
	if l == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if aO != 0 {
		x = aO
		goto K
	}
	c = 607
	goto a
v:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = aH
	goto a
I:
	if w <= 1073741823 {
		goto V
	}
	c = 605
	goto a
r:
	aA = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[5])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if s == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		e = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	e = s
	goto i
J:
	if au != 1 {
		goto r
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	aw = 606
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = Fn252(m, bo, b+28, -2147483647)
	a = m.M
	if r == av {
		c = aw
		goto a
	}
	K = 0
	Fn293(m, r, K, K, K)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		c = aw
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	az = 606
	if ay == 0 {
		aG = r
		aH = az
		goto v
	}
	c = az
	goto a
W:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto w
	}
	br = m.G22
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, aC, bs)
	a = m.M
	if bt != 0 {
		goto X
	}
	c = 607
	goto a
w:
	aD = Fn268(m, L)
	a = m.M
	if aD != 0 {
		e = aD
		goto i
	}
	c = 607
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
V:
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	aF = 605
	if aE != 0 {
		c = aF
		goto a
	}
	aG = f
	aH = aF
	goto v
T:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aI + 1
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	l = O
	aM = b + 24
	t = N
	aN = 2
	goto U
}
func Fn686(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aM, b, t, u, v, H, w, I, x, J, y, K, z, L, aN int32
	var aO, N, aP, O, aQ, P, A, aR, aS, Q, aT, aU, aV, aW, R, aX int32
	var aY, aZ, a0, S, a1, a2, a3, g, a4, a5, a6, h, T, U, c, B int32
	var V, W, C, X, Y, Z, D, aa, ab, ac, ad, i, ae, af, E, ag int32
	var ah, F, ai, a7, aj, a8, ak, G, a9, al, ba, bb, bc, am, bd, be int32
	var bf, an, bg, bh, d, bi, ao, bj, j, ap, aq, ar, as, k, at, au int32
	var l, av, aw, bk, n, ax, bl, ay, bm, bn, e, bo, az, aA, aB, bp int32
	var bq, br, o, aC, aD, p, aE, aF, q, aG, aH, r, aI, aJ, aK, f int32
	var aL, bs, bt, bu int64
	_, _, _ = a6, bo, br
	s = 0
	aM = m.G0
	b = aM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	t = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == s {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 93776
	bo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	az = e + 6718
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 1 {
		goto A
	}
	aA = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	if l2 < 1 {
		goto C
	}
	aB = e + 27538
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, e+124398, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aK = m.G1
	Fn761(m, aK+88336, 116, aK+3916)
	a = m.M
	f = 0
b:
	m.G0 = b + 128
	return f
c:
	bi = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ao {
		goto E
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ao + 1
E:
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bk = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n == 0 {
		f = bk
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	bl = m.G5
	if 1073741823 < ax {
		f = bl
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	bm = m.G5
	if ay != 0 {
		f = bm
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bn = m.G5
	f = bn
	goto b
l:
	c = 1
	switch l2 + -1 {
	case 0:
		af = c
		E = s
		ag = c
		ah = c
		goto s
	case 1:
		ab = c
		ac = c
		ad = c
		goto t
	case 2:
		Y = c
		Z = c
		goto u
	case 3:
		W = c
		goto v
	case 4:
		goto F
	default:
		goto x
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
m:
	aN = m.G1
	aO = Fn848(m, l3, l1+l2<<2, b+64, b+96, l2, u, aN+93776)
	a = m.M
	if aO < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N != 0 {
		A = N
		goto G
	}
	aP = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < O {
		goto H
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = O + 1
H:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	A = P
G:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR != 0 {
		goto I
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto J
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
J:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
I:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aV != 0 {
		goto K
	}
	aW = m.G18
	R = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < R {
		goto L
	}
	aX = m.G18
	*(*int32)(unsafe.Add(a, uint32(aX))) = R + 1
L:
	aY = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ != 0 {
		goto M
	}
	a0 = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < S {
		goto N
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = S + 1
N:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
M:
	if l2 != 0 {
		d = A
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 != 0 {
		d = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 124857
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, g+124398, b+32)
	a = m.M
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto o
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto p
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	if E != 0 {
		G = E
		goto U
	}
	a7 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < aj {
		goto V
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = aj + 1
V:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	G = ak
U:
	if af == 0 {
		goto W
	}
	a9 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < al {
		goto X
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = al + 1
X:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
W:
	if ag == 0 {
		goto Y
	}
	bc = m.G18
	am = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < am {
		goto Z
	}
	bd = m.G18
	*(*int32)(unsafe.Add(a, uint32(bd))) = am + 1
Z:
	be = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
Y:
	if ah == 0 {
		d = G
		goto c
	}
	bf = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < an {
		goto aa
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = an + 1
aa:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	d = G
	goto c
t:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	af = ad
	E = i
	ag = ab
	ah = ac
	goto s
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	ab = Z
	ac = Y
	ad = 0
	goto t
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	Y = W
	Z = 0
	goto u
F:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	W = 0
	goto v
y:
	az = e + 7192
	goto z
A:
	aA = 1
	goto B
C:
	aB = e + 124857
	goto D
}
func Fn3395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, a0, g, G, H, e, I, a1, c, J, h, K, L, x, N, a2 int32
	var O, P, o, a3, y, a4, a5, a6, Q, a7, R, S, T, U, V, W int32
	var X, b, Y, Z, a8, k, a9, ba, bb, bc, aa, ab, d, B, ac, bd int32
	var ad, be, ae, bf, af, bg, bh, ag, ah, ai, p, bi, bj, bk, bl, q int32
	var bm, aj, bn, ak, bo, bp, al, C, am, bq, an, br, f, ao, ap, bs int32
	var aq, bt, ar, bu, bv, as, z, D, at, au, av, aw, r, bw, bx, by int32
	var bz, s, bA, ax, bB, ay, bC, bD, az, E, aA, aB, aC, aD, aE, aF int32
	var aG, aH, t, u, aI, aJ, A, aK, aL, aM, aN, v, aO, i, j, aP int32
	var aQ, l, n, aR, aS, aT, aU, aV, aW, aX, aY, w int32
	var aZ int64
	_, _ = a3, a6
	F = 0
	a0 = m.G0
	g = a0 - 32
	m.G0 = g
	G = 2
	if G < l2 {
		goto x
	}
	H = G
y:
	e = m.Env.PyTuple_FromArray(m, l1+8, H+-2)
	a = m.M
	if e == 0 {
		w = F
		goto c
	}
	if l3 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto g
	}
	if I == 0 {
		goto f
	}
	a1 = m.G1
	Fn3383(m, a1+93776, l3)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q < 1073741824 {
		goto z
	}
h:
	X = m.G1
	Fn3188(m, X+90331, 287, X+2677)
	a = m.M
	w = F
c:
	m.G0 = g + 32
	return w
x:
	H = l2
	goto y
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aX {
		w = n
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		w = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	w = n
	goto c
l:
	l = aQ
	n = 0
	goto d
a:
	aP = m.G1
	Fn3188(m, aP+90331, i, aP+2677)
	a = m.M
	aQ = j
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		k = e
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = a8
B:
	a9 = m.G18
	if k == a9 {
		goto n
	}
	ba = m.G17
	if k == ba {
		goto n
	}
	bb = m.G5
	if k != bb {
		goto C
	}
n:
	bc = m.G18
	ab = base.B2i32(k == bc)
D:
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ab != 0 {
		goto E
	}
	if d != 0 {
		goto F
	}
	i = 289
	j = b
	goto a
z:
	W = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+152))
	R = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if R != 0 {
		b = R
		goto m
	}
	S = 287
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		i = S
		j = T
		goto a
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	i = S
	j = V
	goto a
f:
	if l2 < 2 {
		goto G
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
H:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
I:
	L = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[10])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[11])))
	if N < 1 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if a2 != 16 {
		goto o
	}
	O = m.G1
	P = N + -1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[11]))) = P
	o = *(*int32)(unsafe.Add(a, uint32(O+970900+P<<2)+1568))
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(o))) = aZ
	a3 = m.Env.PyObject_Init(m, o, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	b = o
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 93776
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y + 7192
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y + 27538
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, y+124398, g)
	a = m.M
	goto g
C:
	aa = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aa {
		ab = aa
		goto D
	}
	i = 288
	j = b
	goto a
b:
	aO = m.G1
	Fn3188(m, aO+90331, v, aO+2677)
	a = m.M
	aQ = b
	goto l
p:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	v = aN
	goto b
q:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		v = A
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		v = A
		goto b
	}
	aM = d
	aN = A
	goto p
e:
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		l = b
		n = u
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		l = b
		n = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = b
	n = u
	goto d
r:
	aH = m.G1
	Fn3188(m, aH+90331, aG, aH+2677)
	a = m.M
	t = aF
	u = 0
	goto e
J:
	if 1073741823 < z {
		v = 294
		goto b
	}
	aD = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	aE = 294
	if aD != 0 {
		v = aE
		goto b
	}
	aM = f
	aN = aE
	goto p
s:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		t = E
		u = aA
		goto e
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	t = E
	u = aC
	goto e
E:
	if d != 0 {
		goto K
	}
	i = 294
	j = b
	goto a
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		ad = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = bd
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	be = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[12])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if af == 0 {
		goto M
	}
	bg = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, d)
	a = m.M
	ag = bg
N:
	if 0 <= ag {
		goto O
	}
	A = 289
	goto q
M:
	bh = m.Env.PyObject_SetAttr(m, c, ae, d)
	a = m.M
	ag = bh
	goto N
O:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	p = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	q = Fn3180(m, p+815132, bi, b, bj, bk, bl)
	a = m.M
	if q == 0 {
		i = 290
		j = b
		goto a
	}
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[17])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if ak == 0 {
		goto P
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, q)
	a = m.M
	al = bo
Q:
	if 0 <= al {
		E = q
		goto s
	}
	aF = q
	aG = 292
	goto r
P:
	bp = m.Env.PyObject_SetAttr(m, c, aj, q)
	a = m.M
	al = bp
	goto Q
K:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		an = C
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = bq
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = an
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = m.Env.PyNumber_Add(m, d, br)
	a = m.M
	if f == 0 {
		A = 294
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bs = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[12])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if ar == 0 {
		goto S
	}
	bu = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, f)
	a = m.M
	as = bu
T:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if as < 0 {
		goto J
	}
	if 1073741823 < z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
U:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	r = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	by = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	s = Fn3180(m, r+815148, bw, b, bx, by, bz)
	a = m.M
	if s != 0 {
		goto V
	}
	i = 295
	j = b
	goto a
S:
	bv = m.Env.PyObject_SetAttr(m, c, aq, f)
	a = m.M
	as = bv
	goto T
V:
	bA = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[17])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ay == 0 {
		goto W
	}
	bC = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, s)
	a = m.M
	az = bC
X:
	if 0 <= az {
		E = s
		goto s
	}
	aF = s
	aG = 297
	goto r
W:
	bD = m.Env.PyObject_SetAttr(m, c, ax, s)
	a = m.M
	az = bD
	goto X
}
func Fn3736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aP, b, N, B, C, O, D, P, E, aQ, aR, Q, aS, R, aT int32
	var S, n, aU, F, aV, G, T, H, U, aW, V, aX, W, o, aY, aZ int32
	var a0, p, X, a1, a2, a3, I, a4, i, Y, Z, a5, a6, a7, aa, d int32
	var a8, ab, a9, ac, ba, bb, f, q, ad, bc, bd, j, k, ae, af, J int32
	var K, ag, ah, c, e, r, s, be, g, ai, t, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, h, u, aB int32
	var aC, v, aD, aE, w, aF, aG, aH, x, bf, bg, bh, y, aI, aJ, z int32
	var aK, aL, A, aM, aN, aO, l int32
	var bi, bj int64
	_, _ = a0, bh
	L = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	N = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	if l3 == L {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68814
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+124398, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aO = m.G1
	Fn3445(m, aO+68801, 1226, aO+4445)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 68814
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27538
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, x+124398, b+32)
	a = m.M
	goto e
d:
	X = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[21])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, I, a4)
	a = m.M
	if i == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
q:
	a8 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[23])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ac == 0 {
		goto A
	}
	ba = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	f = ba
B:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < q {
		goto r
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = m.G12
	if bc == bd {
		goto D
	}
	c = 0
	e = f
	r = b + 80 | 4
	s = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	be = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[24])))
	if g == 0 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
F:
	t = m.Env.PyObject_Vectorcall(m, e, r, s, g)
	a = m.M
	if c == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if t == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		h = ar
		goto v
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	h = at
v:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		l = h
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		l = h
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = h
	goto c
m:
	if l2 != 2 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	aW = m.G18
	V = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < V {
		goto I
	}
	aX = m.G18
	*(*int32)(unsafe.Add(a, uint32(aX))) = V + 1
I:
	W = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	p = W
	goto d
n:
	E = 0
	aQ = m.G1
	aR = Fn3571(m, l3, l1+l2<<2, b+80, E, b+64, l2, B, aQ+68814, E)
	a = m.M
	if aR < E {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q != 0 {
		n = Q
		goto J
	}
	aS = m.G18
	R = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < R {
		goto K
	}
	aT = m.G18
	*(*int32)(unsafe.Add(a, uint32(aT))) = R + 1
K:
	S = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	n = S
J:
	if 1 < uint32(l2) {
		p = n
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aU == 0 {
		aH = l2
		goto p
	}
	F = l2 + 1
	if F == 2 {
		p = n
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+64+F<<2)))
	if aV == 0 {
		aH = F
		goto p
	}
	p = n
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	goto n
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto o
a:
	aA = m.G1
	Fn3445(m, aA+68801, 1230, aA+4445)
	a = m.M
	h = 0
	goto v
z:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, Z, a6)
	a = m.M
	if a7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn3464(m, I)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto q
A:
	bb = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	f = bb
	goto B
w:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
C:
	if 1073741823 < q {
		goto a
	}
	ay = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto a
	}
	az = d
	goto w
D:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ae + 1
O:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
P:
	J = 3
	K = b + 80
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		c = k
		e = j
		r = K
		s = J
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		c = k
		e = j
		r = K
		s = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = k
	e = j
	r = K
	s = J
	goto h
E:
	if c == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax == 0 {
		az = e
		goto w
	}
	goto a
	goto a
}
func Fn3769(m *base.Module) int32 {
	a := m.M
	var T, b, w, c, s, U, V, W, X, Y, x, o, Z, aa, ab, ac int32
	var ad, ae, y, p, af, ag, ah, ai, aj, ak, z, q, al, am, an, ao int32
	var ap, aq, A, f, ar, as, at, au, av, aw, ax, ay, az, B, g, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, C, r, aJ, aK, aL, aM, aN, aO int32
	var D, e, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, E, k int32
	var a1, a2, a3, a4, a5, a6, a7, a8, F, h, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, G, i, bi, bj, bk, bl, bm, bn, bo, bp, bq, H, d int32
	var br, bs, bt, bu, bv, bw, bx, by, I, bz, bA, bB, bC, J, l, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, K, n, bL, bM, bN, bO, bP, bQ, bR int32
	var L, j, bS, bT, bU, bV, bW, bX, bY, bZ, b0, N, O, P, u, Q int32
	var v, R, S, t int32
	T = m.G0
	b = T - 112
	m.G0 = b
	w = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		t = w
		goto b
	}
	s = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	X = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	x = Fn3782(m, b+60, b+64, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30]))) = x
	if x == 0 {
		goto a
	}
	o = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	y = Fn3782(m, b+56, b+64, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	z = Fn3782(m, b+52, b+64, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42]))) = z
	if z == 0 {
		goto a
	}
	q = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	A = Fn3782(m, b+48, b+64, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	B = Fn3782(m, b+44, b+64, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	C = Fn3782(m, b+40, b+64, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56]))) = C
	if C == 0 {
		goto a
	}
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	D = Fn3782(m, b+36, b+64, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62]))) = D
	if D == 0 {
		goto a
	}
	e = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	E = Fn3782(m, b+32, b+64, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	F = Fn3782(m, b+28, b+64, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	G = Fn3782(m, b+24, b+64, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	H = Fn3782(m, b+20, b+64, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91]))) = H
	if H == 0 {
		goto a
	}
	d = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	J = Fn3782(m, b+16, b+64, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))) = J
	if J == 0 {
		goto a
	}
	l = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	K = Fn3782(m, b+12, b+64, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	L = Fn3782(m, b+8, b+64, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110]))) = L
	if L == 0 {
		goto a
	}
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	N = Fn3782(m, b+4, b+64, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116]))) = N
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		t = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	u = 0
	if P == u {
		S = u
		goto c
	}
	t = u
b:
	m.G0 = b + 112
	return t
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = S
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		t = w
		goto b
	}
	v = -1
	R = Q + v
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		t = v
		goto b
	}
	S = v
	goto c
}
func Fn4036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aU, b, aV, B, C, O, D, aW, aX, f, v, aY, aZ, a0, w int32
	var P, j, Q, a1, E, a2, q, R, x, a3, a4, a5, S, T, U, a6 int32
	var a7, a8, V, c, W, a9, F, ba, r, X, Y, bb, bc, bd, Z, d int32
	var be, bf, G, H, aa, ab, ac, ad, s, ae, k, af, ag, g, ah, ai int32
	var aj, ak, I, bg, al, bh, am, bi, bj, e, bk, an, bl, ao, bm, bn int32
	var l, ap, aq, bo, bp, J, K, ar, as, at, au, n, t, av, aw, ax int32
	var h, ay, az, aA, aB, aC, aD, aE, aF, L, y, z, aG, aH, aI, o int32
	var p, aJ, aK, aL, aM, aN, aO, aP, aQ, i, A, aR, aS, aT, u int32
	var bq int64
	_, _ = a0, a5
	N = 0
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aV = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == N {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 39244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 124857
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+124398, b)
	a = m.M
b:
	aT = m.G1
	Fn3922(m, aT+39216, 113, aT+2454)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		u = i
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		u = i
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		u = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = i
	goto c
a:
	aQ = m.G1
	Fn3922(m, aQ+39216, 116, aQ+2454)
	a = m.M
	i = 0
	goto d
e:
	W = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[118])))
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[120])))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a9, F, ba)
	a = m.M
	if r == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		d = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
	d = r
l:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G12
	if be == bf {
		goto A
	}
	s = d
	ae = b + 68
	k = 0
	af = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ag = 0
	g = Fn3921(m, s, ae, af, ag)
	a = m.M
	if k == ag {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	I = 0
	if g == I {
		aI = I
		goto n
	}
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[121])))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto C
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, j, al)
	a = m.M
	e = bi
D:
	if e == 0 {
		o = I
		p = g
		goto o
	}
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[122])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ao == 0 {
		goto E
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	l = bm
F:
	if l != 0 {
		goto G
	}
	o = e
	p = g
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if p == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if o == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto a
	}
	aP = o
H:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto a
I:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto J
	}
	a6 = m.G22
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, U, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	V = Fn3929(m, E)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto e
K:
	if f == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a1, E, a2)
	a = m.M
	if q == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		c = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
	c = q
	goto e
j:
	if l2 != 1 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	j = w
	goto h
k:
	D = 0
	aW = m.G1
	aX = Fn4005(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aW+39244, D)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX < D {
		goto K
	}
	if l2 != 0 {
		j = f
		goto h
	}
	if f != 0 {
		j = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 39244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 124857
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+124398, b+32)
	a = m.M
	goto b
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
n:
	o = aI
	p = 0
	goto o
q:
	aI = 0
	goto n
z:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto N
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Y, bc)
	a = m.M
	if bd == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn3929(m, F)
	a = m.M
	if Z == 0 {
		goto q
	}
	d = Z
	goto l
A:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	s = G
	ae = b + 64
	k = H
	af = 2
	goto B
C:
	bj = m.Env.PyObject_GetAttr(m, j, al)
	a = m.M
	e = bj
	goto D
E:
	bn = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	l = bn
	goto F
G:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G12
	if bo == bp {
		goto Q
	}
	n = 0
	t = c
	av = b + 68
	aw = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ax = 0
	h = Fn3921(m, t, av, aw, ax)
	a = m.M
	if n == ax {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if h == 0 {
		goto a
	}
	L = 0
	y = Fn4037(m, h, L, L)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == L {
		goto S
	}
	if 1073741823 < z {
		i = y
		goto d
	}
	aG = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		i = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = y
	goto d
Q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar + 1
T:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
U:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	n = K
	t = J
	av = b + 64
	aw = 3
	goto R
S:
	if 1073741823 < z {
		goto a
	}
	aH = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto a
	}
	aP = h
	goto H
}
func Fn4341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aE, b, aF, y, z, F, aG, aH, g, q, aI, aJ, aK, r, G int32
	var c, H, I, aL, aM, h, J, K, A, l, s, L, N, aN, aO, i int32
	var O, P, t, aP, aQ, aR, Q, R, S, aS, B, aT, n, T, U, aU int32
	var aV, aW, V, W, X, Y, e, aX, aY, C, D, Z, aa, ab, ac, o int32
	var ad, j, ae, d, af, ag, ah, ai, aZ, a0, aj, u, ak, a1, a2, a3 int32
	var al, v, am, an, a4, ao, ap, aq, ar, as, at, au, av, aw, w, ax int32
	var k, ay, az, aA, aB, f, x, aC, aD, p int32
	var a5 int64
	_, _ = aK, aR
	E = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aF = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == E {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 115899
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 124857
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+124398, b)
	a = m.M
a:
	aw = m.G1
	Fn4106(m, aw+115881, 1432, aw+3479)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		p = f
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		p = f
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto c
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if i == 0 {
		f = k
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		f = k
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = k
	goto b
m:
	k = 0
	goto f
d:
	ax = m.G1
	Fn4106(m, ax+115881, w, ax+3479)
	a = m.M
	goto m
g:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = m.G12
	if aX == aY {
		goto A
	}
	o = e
	ad = b + 60
	j = 0
	ae = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	d = Fn4115(m, o, ad, ae)
	a = m.M
	if j == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if d != 0 {
		goto C
	}
	w = 1435
	goto d
D:
	Y = m.G1
	Fn4106(m, Y+115881, 1433, Y+3479)
	a = m.M
	f = 0
	goto b
E:
	if 1073741823 < s {
		goto o
	}
	W = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	X = m.G1
	Fn4106(m, X+115881, 1433, X+3479)
	a = m.M
	f = 0
	goto b
F:
	S = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[126])))
	B = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[127])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if n == 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		e = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	e = n
	goto g
H:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
I:
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if h == 0 {
		goto D
	}
	A = 0
	l = Fn4116(m, h, A, A)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == A {
		goto E
	}
	if 1073741823 < s {
		goto q
	}
	L = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto r
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if i != 0 {
		goto F
	}
	w = 1434
	goto d
j:
	if l2 != 1 {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto i
k:
	aG = m.G1
	aH = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, y, aG+115899)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto H
	}
	if l2 != 0 {
		c = g
		goto i
	}
	if g != 0 {
		c = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 115899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 124857
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124398, b+32)
	a = m.M
	goto a
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto k
G:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto s
	}
	aU = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, U, aV)
	a = m.M
	if aW != 0 {
		goto M
	}
	w = 1435
	goto d
s:
	V = Fn4119(m, B)
	a = m.M
	if V != 0 {
		e = V
		goto g
	}
	w = 1435
	goto d
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
A:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	o = C
	ad = b + 56
	j = D
	ae = 2
	goto B
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G14
	if aZ != a0 {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj <= u {
		goto u
	}
	if u <= aj>>1 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a1+u<<2))) = d
e:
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
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		k = at
		goto f
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	k = av
	goto f
w:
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
	aq = m.G1
	Fn4106(m, aq+115881, 1435, aq+3479)
	a = m.M
	goto m
u:
	a4 = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= a4 {
		goto e
	}
	goto w
P:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = 0
	v = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), al)
	a = m.M
	if v == al {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
}
func Fn4345(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn5498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, a3, g, U, a4, a5, n, a6, a7, c, q, V, W, X, a8, O int32
	var a9, r, Y, Z, ba, bb, bc, aa, C, D, b, ab, ac, ad, ae, e int32
	var af, ag, ah, P, s, ai, bd, E, be, bf, F, aj, Q, bg, d, ak int32
	var G, bh, bi, bj, bk, f, al, bl, bm, am, an, i, ao, ap, aq, bn int32
	var bo, bp, t, bq, br, bs, bt, j, u, bu, bv, bw, ar, bx, by, as int32
	var at, au, av, aw, bz, ax, R, bA, bB, bC, ay, az, bD, bE, h, v int32
	var aA, aB, aC, aD, aE, aF, aG, bF, bG, bH, aH, S, T, aI, aJ, aK int32
	var aL, aM, aN, o, H, I, J, K, L, aO, aP, w, x, y, z, A int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, k, l, aY, p, B, aZ, a0, a1 int32
	var a2 int32
	N = 0
	a3 = m.G0
	g = a3 - 16
	m.G0 = g
	U = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[130])))
	n = Fn5381(m, a5, g, 1, N, N)
	a = m.M
	if n != 0 {
		goto y
	}
	k = 98
	l = 0
a:
	aY = m.G1
	Fn5391(m, aY+20835, k, aY+2478)
	a = m.M
	p = N
	B = l
z:
	if B == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
b:
	if p == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	m.G0 = g + 16
	return p
y:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[129])))
	c = Fn5382(m, n, a7)
	a = m.M
	if c != 0 {
		goto A
	}
	ab = n
	ac = 98
B:
	aK = ab
	aL = ac
	aM = 0
C:
	aN = 0
	o = aK
	H = aL
	I = 0
	J = aN
	K = aM
	L = aN
d:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	w = H
	x = J
	y = K
	z = I
	A = L
D:
	if y == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	if z == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	if A == 0 {
		k = w
		l = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		k = w
		l = c
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		k = w
		l = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = w
	l = c
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 1
G:
	e = Fn5384(m, b)
	a = m.M
	if e != 0 {
		goto H
	}
	aK = b
	aL = D
	aM = b
	goto C
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[131])))
	O = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[132])))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a8, O, a9)
	a = m.M
	if r == 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		C = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	C = r
n:
	D = 100
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b != 0 {
		goto E
	}
	ab = C
	ac = D
	goto B
I:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto o
	}
	ba = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, Z, bb)
	a = m.M
	if bc != 0 {
		goto J
	}
	k = 100
	l = c
	goto a
o:
	aa = Fn5394(m, O)
	a = m.M
	if aa != 0 {
		C = aa
		goto n
	}
	k = 100
	l = c
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
H:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= ah {
		goto K
	}
	Q = 0
L:
	bg = m.G8
	if Q != 0 {
		goto M
	}
	d = bg
N:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
O:
	G = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[133])))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[134])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[135])))
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[136])))
	f = Fn5386(m, d, e, bh, bi, bj, bk)
	a = m.M
	if f != 0 {
		goto P
	}
	aI = 0
	aJ = b
Q:
	o = d
	H = D
	I = e
	J = aI
	K = aJ
	L = 0
	goto d
i:
	o = d
	H = 103
	I = e
	J = f
	K = S
	L = T
	goto d
q:
	S = i
	T = ap
	goto i
R:
	bF = m.G1
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+24402)
	a = m.M
	aH = 0
	w = 100
	x = aH
	y = b
	z = e
	A = aH
	goto D
K:
	P = e + 16
	s = 0
	ai = ah
S:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	E = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if s != 0 {
		goto T
	}
	F = E
r:
	aj = ai + -1
	if aj != 0 {
		P = P + 4
		s = F
		ai = aj
		goto S
	}
	Q = F
	goto L
T:
	be = m.Env.PyType_IsSubtype(m, s, E)
	a = m.M
	if be != 0 {
		F = s
		goto r
	}
	bf = m.Env.PyType_IsSubtype(m, E, s)
	a = m.M
	if bf == 0 {
		goto R
	}
	F = E
	goto r
M:
	d = Q
	goto N
P:
	if e == b {
		goto U
	}
	al = 0
	bl = m.G1
	bm = m.Env.PyDict_SetItemString(m, f, bl+96495, b)
	a = m.M
	if !(al <= bm) {
		o = d
		H = D
		I = e
		J = f
		K = b
		L = al
		goto d
	}
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		ao = 0
		S = ao
		T = ao
		goto i
	}
	ap = 0
	aq = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[137])))
	bo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[138])))
	bp = m.Env.PyDict_SetItem(m, i, bn, bo)
	a = m.M
	if bp < ap {
		goto q
	}
	t = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139])))
	br = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	j = Fn5389(m, t+844348, bq, br, bs, bt)
	a = m.M
	if j == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = i
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	if u == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = m.G16
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[141])))
	if bu != bv {
		goto V
	}
	bx = m.Env.PyDict_SetItem(m, f, ar, j)
	a = m.M
	as = bx
W:
	at = 0
	if at <= as {
		goto X
	}
	S = at
	T = j
	goto i
V:
	by = m.Env.PyObject_SetItem(m, f, ar, j)
	a = m.M
	as = by
	goto W
X:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	aw = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	ax = g | 4
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[142])))
	if R != bA {
		goto Y
	}
	ay = 24
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d+ay)))
	if az == 0 {
		goto u
	}
	bD = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, ax, -2147483645, 0)
	a = m.M
	h = bD
aa:
	if h != 0 {
		goto ab
	}
	aI = f
	aJ = 0
	goto Q
u:
	bE = m.Env.PyObject_VectorcallDict(m, d, ax, int32(-2147483645), int32(0))
	a = m.M
	h = bE
	goto aa
Y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bB&8 == 0 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ay = bC
	goto Z
ab:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	if v == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ac:
	p = h
	B = c
	goto z
}
func Fn5981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, N, aK, q, O, A, P, B, Q, aL, aM, C, R, D, S int32
	var r, aN, aO, aP, aQ, aR, T, E, F, U, aS, V, W, G, i, j int32
	var aT, aU, aV, aW, X, aX, c, Y, k, aY, aZ, l, n, Z, aa, H int32
	var I, ab, ac, g, f, s, t, e, ad, ae, af, ag, ah, a0, a1, d int32
	var ai, aj, ak, al, a2, a3, u, am, an, ao, ap, aq, ar, as, a4, a5 int32
	var a6, J, at, au, o, av, a7, K, L, aw, v, ax, ay, az, h, aA int32
	var aB, aC, aD, p, w, a8, a9, ba, x, aE, aF, y, aG, aH, aI, z int32
	var bb int64
	_, _, _ = aP, a6, ba
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	N = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	bb = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 79182
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 27538
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+124398, b+16)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aI = m.G1
	Fn5680(m, aI+79045, 598, aI+3791)
	a = m.M
	z = 0
h:
	m.G0 = b + 96
	return z
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 79182
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124398, b+48)
	a = m.M
	goto b
w:
	p = i + 2
	goto a
x:
	p = i + 3
	goto a
d:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
y:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G12
	if aY == aZ {
		goto z
	}
	g = c
	f = 0
	s = b + 76
	t = -2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	e = Fn5667(m, g, s, t)
	a = m.M
	if f == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if e == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, a1, b+72, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d != 0 {
		goto C
	}
	o = 600
e:
	av = m.G1
	Fn5680(m, av+79045, o, av+3791)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	K = 0
	L = a7
D:
	if 1073741823 < L {
		goto p
	}
	aw = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if d == 0 {
		h = K
		goto f
	}
	v = K
E:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		h = v
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		h = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = v
f:
	if k == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		z = h
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		z = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = h
	goto h
q:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto F
	}
	E = l2
	F = b + 88 + l2<<2
	U = T
G:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if aS == 0 {
		p = E
		goto a
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto G
	}
	G = V
F:
	if uint32(l2+1) < 3 {
		goto d
	}
	i = G
	j = b + 88 + G<<2
H:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if aT == 0 {
		p = i
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aU != 0 {
		goto I
	}
	p = i + 1
	goto a
t:
	aQ = m.G1
	aR = Fn5882(m, l3, O, b+72, b+88, l2, q, aQ+79182)
	a = m.M
	if aR < 0 {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	aL = m.G1
	aM = Fn5882(m, l3, O, b+72, b+88, l2, q, aL+79182)
	a = m.M
	if aM < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto q
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	goto m
I:
	aV = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aW == 0 {
		goto x
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto H
	}
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
O:
	H = 2
	I = b + 72
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		g = l
		f = n
		s = I
		t = H
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		g = l
		f = n
		s = I
		t = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	f = n
	s = I
	t = H
	goto i
A:
	az = m.G1
	Fn5680(m, az+79045, 599, az+3791)
	a = m.M
	h = 0
	goto f
C:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
P:
	al = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if al == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	u = m.Env.PyObject_VectorcallMethod(m, a3, b+72, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if u != 0 {
		goto R
	}
	o = 601
	goto e
Q:
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 23859
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, as+62460, b)
	a = m.M
	J = 601
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		o = J
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		o = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = J
	goto e
R:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(aq <= 1073741823) {
		v = e
		goto E
	}
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	K = e
	L = ar
	goto D
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, N, aQ, q, O, B, P, C, Q, aR, aS, D, R, E, S int32
	var r, aT, aU, aV, aW, aX, T, F, G, U, aY, V, W, H, i, j int32
	var aZ, a0, a1, a2, X, I, s, Y, a3, a4, Z, a5, a6, a7, g, a8 int32
	var aa, a9, ab, ba, bb, f, ac, bc, t, ad, ae, bd, J, be, l, af int32
	var ag, bf, bg, bh, ah, ai, aj, ak, c, bi, al, bj, am, bk, bl, d int32
	var u, an, bm, bn, K, L, ao, ap, aq, ar, as, k, n, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, e, aD, v, aE, aF, h, w, aG, aH int32
	var x, aI, aJ, o, y, bo, bp, bq, z, aK, aL, A, aM, aN, aO, p int32
	var br int64
	_, _ = aV, bq
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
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
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 83967
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+124398, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aO = m.G1
	Fn5680(m, aO+83918, 2905, aO+3791)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 83967
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, y+124398, b+32)
	a = m.M
	goto c
x:
	o = i + 2
	goto b
y:
	o = i + 3
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = m.G16
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[149])))
	if Y == a3 {
		goto z
	}
	a5 = m.G35
	if Y != a5 {
		goto A
	}
z:
	a6 = Fn5666(m, s, Z)
	a = m.M
	g = a6
B:
	if g == 0 {
		goto C
	}
	a8 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[150])))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ab == 0 {
		goto D
	}
	ba = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, I, aa)
	a = m.M
	f = ba
E:
	ac = 2911
	if f == 0 {
		e = ac
		goto a
	}
	bc = m.Env.PyObject_SetItem(m, f, g, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc < 0 {
		goto F
	}
	if 1073741823 < t {
		goto m
	}
	ad = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[151])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[152])))
	be = *(*int32)(unsafe.Add(a, uint32(J)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bd, J, be)
	a = m.M
	if l == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		c = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	c = l
n:
	bi = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[153])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if am == 0 {
		goto H
	}
	bk = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bk
I:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto J
	}
	if 1073741823 < u {
		goto o
	}
	an = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G12
	if bm == bn {
		goto K
	}
	as = b + 60
	k = 0
	n = d
	at = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	au = Fn5667(m, n, as, at)
	a = m.M
	if k == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if au != 0 {
		v = au
		goto M
	}
	e = 2912
a:
	aD = m.G1
	Fn5680(m, aD+83918, e, aD+3791)
	a = m.M
	v = 0
M:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		h = v
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		h = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		p = h
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		p = h
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = h
	goto e
q:
	T = (2 - l2) & 3
	if T == 0 {
		H = l2
		goto N
	}
	F = l2
	G = b + 72 + l2<<2
	U = T
O:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if aY == 0 {
		o = F
		goto b
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		F = V
		G = G + 4
		U = W
		goto O
	}
	H = V
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = H
	j = b + 72 + H<<2
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ == 0 {
		o = i
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a0 != 0 {
		goto Q
	}
	o = i + 1
	goto b
u:
	aW = m.G1
	aX = Fn5882(m, l3, O, b+56, b+72, l2, q, aW+83967)
	a = m.M
	if aX < 0 {
		goto c
	}
	goto q
k:
	if l2 != 2 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aR = m.G1
	aS = Fn5882(m, l3, O, b+56, b+72, l2, q, aR+83967)
	a = m.M
	if aS < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto l
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a2 == 0 {
		goto y
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto P
	}
	goto f
A:
	a7 = m.Env.PyObject_GetItem(m, s, Z)
	a = m.M
	g = a7
	goto B
r:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	e = aC
	goto a
C:
	ak = m.G1
	Fn5680(m, ak+83918, 2910, ak+3791)
	a = m.M
	h = 0
	goto i
D:
	bb = m.Env.PyObject_GetAttr(m, I, aa)
	a = m.M
	f = bb
	goto E
F:
	if 1073741823 < t {
		e = ac
		goto a
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	aj = 2911
	if ai == 0 {
		aB = f
		aC = aj
		goto r
	}
	e = aj
	goto a
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bf = m.G22
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh != 0 {
		goto V
	}
	e = 2912
	goto a
s:
	ah = Fn5683(m, J)
	a = m.M
	if ah != 0 {
		c = ah
		goto n
	}
	e = 2912
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
H:
	bl = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bl
	goto I
J:
	if u <= 1073741823 {
		goto W
	}
	e = 2912
	goto a
K:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	as = b + 56
	k = L
	n = K
	at = 2
	goto L
W:
	az = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = 2912
	if az != 0 {
		e = aA
		goto a
	}
	aB = c
	aC = aA
	goto r
}
func Fn6327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, f, c, o, g, b, p, q, h, r, s, d, i, j, t, k int32
	var l, e int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if f == 0 {
		goto d
	}
	c = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+112))
	h = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h != 0 {
		goto f
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	s = Fn6252(m, r, l2)
	a = m.M
	if s != 0 {
		goto g
	}
	d = 0
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= i {
		e = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
d:
	g = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if g != 0 {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
e:
	o = m.Env.PyIter_Check(m, c)
	a = m.M
	if o != 0 {
		b = c
		goto b
	}
	Fn6329(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
a:
	return e
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	e = 1
	goto a
g:
	d = -1
	goto h
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aT, b, l, F, G, T, H, U, I, V, J, aU, aV, W, aW int32
	var X, aX, Y, c, Z, aY, aa, aZ, ab, d, ac, a0, ad, a1, ae, e int32
	var af, a2, ag, a3, ah, f, a4, K, a5, L, a6, N, ai, O, aj, P int32
	var ak, a7, n, a8, al, a9, ba, bb, am, bc, bd, be, an, bf, ao, ap int32
	var bg, o, bh, bi, bj, g, h, i, j, bk, bl, bm, p, q, aq, ar int32
	var r, as, at, s, au, av, t, aw, ax, u, ay, az, v, aA, aB, w int32
	var aC, aD, Q, x, bn, bo, bp, y, aE, aF, z, aG, aH, A, aI, aJ int32
	var B, aK, aL, C, aM, aN, D, aO, aP, E, aQ, aR, aS, k int32
	var R, bq, br, bs, bt int64
	_, _ = bj, bp
	S = 0
	aT = m.G0
	b = aT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	l = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == S {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 16688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, o+124398, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	aS = m.G1
	Fn6524(m, aS+16649, 561, aS+2958)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 16688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27538
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, x+124398, b+32)
	a = m.M
	goto d
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = Fn6695(m, bk, bl, bm, g, i, h, j)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		k = p
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		k = p
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		k = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = p
	goto c
r:
	if l2 != 3 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	a7 = m.G18
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	if n < 1073741824 {
		goto B
	}
	a8 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
v:
	ba = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < am {
		goto C
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = am + 1
C:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	be = m.G17
	an = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < an {
		goto D
	}
	bf = m.G17
	*(*int32)(unsafe.Add(a, uint32(bf))) = an + 1
D:
	ao = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = m.G18
	bg = m.G5
	g = ap
	h = bg
	i = ap
	j = ao
	goto a
s:
	J = 0
	aU = m.G1
	aV = Fn6625(m, l3, l1+l2<<2, b+64, J, b+96, l2, F, aU+16688, J)
	a = m.M
	if aV < J {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		c = W
		goto E
	}
	aW = m.G18
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < X {
		goto F
	}
	aX = m.G18
	*(*int32)(unsafe.Add(a, uint32(aX))) = X + 1
F:
	Y = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	c = Y
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		d = Z
		goto G
	}
	aY = m.G18
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aa {
		goto H
	}
	aZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa + 1
H:
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	d = ab
G:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ac != 0 {
		e = ac
		goto I
	}
	a0 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ad {
		goto J
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ad + 1
J:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	e = ae
I:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af != 0 {
		f = af
		goto K
	}
	a2 = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ag {
		goto L
	}
	a3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a3))) = ag + 1
L:
	ah = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	f = ah
K:
	if 2 < uint32(l2) {
		g = c
		h = e
		i = d
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a4 != 0 {
		goto M
	}
	Q = l2
	goto k
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto s
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto t
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto u
M:
	K = l2 + 1
	if K == 3 {
		g = c
		h = e
		i = d
		j = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if a5 == 0 {
		Q = K
		goto k
	}
	L = l2 + 2
	if L == 3 {
		g = c
		h = e
		i = d
		j = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if a6 == 0 {
		Q = L
		goto k
	}
	g = c
	h = e
	i = d
	j = f
	goto a
B:
	al = m.G18
	*(*int32)(unsafe.Add(a, uint32(al))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if n == 1073741823 {
		goto v
	}
	a9 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a9))) = n + 2
	goto v
}
func Fn6701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, N, aQ, q, O, z, P, A, Q, B, aR, aS, C, R, D int32
	var S, r, aT, aU, aV, E, aW, aX, T, F, G, U, aY, V, W, H int32
	var g, h, aZ, a0, a1, a2, X, a3, i, Y, a4, Z, a5, aa, a6, a7 int32
	var a8, a9, ab, ac, ba, I, bb, l, ad, ae, bc, bd, be, af, c, bf int32
	var ag, bg, ah, bh, bi, d, s, ai, bj, bk, J, K, aj, ak, al, am int32
	var n, an, j, ao, ap, e, aq, ar, as, at, L, bl, au, bm, av, bn int32
	var bo, aw, t, ax, ay, az, aA, aB, aC, aD, aE, f, aF, k, u, aG int32
	var aH, v, aI, aJ, o, w, bp, bq, br, x, aK, aL, y, aM, aN, aO int32
	var p int32
	var bs int64
	_, _ = aV, br
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bs = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+124398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aO = m.G1
	Fn6524(m, aO+92697, 762, aO+2958)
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
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, w+124398, b+32)
	a = m.M
	goto c
x:
	o = g + 2
	goto b
y:
	o = g + 3
	goto b
f:
	a3 = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a3 != Y {
		goto z
	}
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[160])))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if aa == 0 {
		goto A
	}
	a6 = m.G5
	a7 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, i, Z, a6)
	a = m.M
	ab = a7
B:
	if 0 <= ab {
		goto g
	}
	f = 766
a:
	aF = m.G1
	Fn6524(m, aF+92697, f, aF+2958)
	a = m.M
	k = 0
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = k
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		p = k
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		p = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = k
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		H = l2
		goto C
	}
	F = l2
	G = b + 72 + l2<<2
	U = T
D:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if aY == 0 {
		o = F
		goto b
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		F = V
		G = G + 4
		U = W
		goto D
	}
	H = V
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = H
	h = b + 72 + H<<2
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aZ == 0 {
		o = g
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a0 != 0 {
		goto F
	}
	o = g + 1
	goto b
u:
	E = 0
	aW = m.G1
	aX = Fn6625(m, l3, O, b+56, E, b+72, l2, q, aW+93776, E)
	a = m.M
	if aX < E {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aR = m.G1
	aS = Fn6625(m, l3, O, b+56, B, b+72, l2, q, aR+93776, B)
	a = m.M
	if aS < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a2 == 0 {
		goto y
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto E
	}
	goto f
j:
	f = 768
	goto a
p:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto j
K:
	aC = 768
	if 1073741823 < s {
		f = aC
		goto a
	}
	aD = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		f = aC
		goto a
	}
	aE = c
	goto p
L:
	if 1073741823 < t {
		f = L
		goto a
	}
	aB = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB == 0 {
		aE = e
		goto p
	}
	f = L
	goto a
g:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		k = ay
		goto n
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	k = aA
	goto n
z:
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[161])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[162])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if l == 0 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		c = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
	c = l
q:
	bf = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[163])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ah == 0 {
		goto N
	}
	bh = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	d = bh
O:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto K
	}
	if 1073741823 < s {
		goto r
	}
	ai = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G12
	if bj == bk {
		goto P
	}
	n = d
	an = b + 60
	j = 0
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ap = 0
	e = Fn6515(m, n, an, ao, ap)
	a = m.M
	if j == ap {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	L = 768
	if e == 0 {
		f = L
		goto a
	}
	bl = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[160])))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if av == 0 {
		goto R
	}
	bn = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, i, au, e)
	a = m.M
	aw = bn
S:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw < 0 {
		goto L
	}
	if 1073741823 < t {
		goto g
	}
	ax = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
A:
	a8 = m.G5
	a9 = m.Env.PyObject_SetAttr(m, i, Z, a8)
	a = m.M
	ab = a9
	goto B
M:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto T
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ae, bd)
	a = m.M
	if be == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	af = Fn6527(m, I)
	a = m.M
	if af == 0 {
		goto j
	}
	c = af
	goto q
N:
	bi = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	d = bi
	goto O
P:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
U:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
V:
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
	n = J
	an = b + 56
	j = K
	ao = 2
	goto Q
R:
	bo = m.Env.PyObject_SetAttr(m, i, au, e)
	a = m.M
	aw = bo
	goto S
}
func Fn7415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aO, b, Q, o, R, z, S, A, T, B, U, C, aP, aQ, D int32
	var V, E, W, F, X, p, aR, aS, aT, G, aU, aV, Y, Z, H, I int32
	var aW, J, K, g, h, aX, aY, aZ, a0, aa, c, e, ab, ac, ad, a1 int32
	var a2, f, ae, af, ag, ah, a3, a4, ai, aj, j, a5, a6, q, ak, al int32
	var am, an, ao, ap, d, a7, aq, a8, ar, a9, ba, as, at, au, av, L int32
	var aw, ax, r, N, O, ay, i, k, az, aA, s, aB, aC, t, aD, aE int32
	var u, aF, aG, l, v, bb, bc, bd, w, aH, aI, x, aJ, aK, y, aL int32
	var aM, aN, n int32
	var be, bf int64
	_, _ = aT, bd
	P = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == P {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+124398, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aN = m.G1
	Fn7328(m, aN+88243, 176, aN+2057)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27538
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+124398, b+32)
	a = m.M
	goto b
A:
	l = h + 2
	goto a
B:
	l = h + 3
	goto a
C:
	l = l2 + I
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
D:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
E:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a2, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f != 0 {
		goto F
	}
	N = e
	O = 177
p:
	ay = m.G1
	Fn7328(m, ay+88243, O, ay+2057)
	a = m.M
	i = 0
	k = N
q:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		n = i
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		n = i
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = i
	goto d
s:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		K = l2
		goto G
	}
	H = b + 80 + l2<<2
	I = 0
H:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto C
	}
	J = I + 1
	if Z^J != 3 {
		H = H + 4
		I = J
		goto H
	}
	K = l2 + J
G:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + K<<2
	h = K
I:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if aX == 0 {
		l = h
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aY != 0 {
		goto J
	}
	l = h + 1
	goto a
x:
	G = 0
	aU = m.G1
	aV = Fn7379(m, l3, R, b+64, G, b+80, l2, o, aU+93776, G)
	a = m.M
	if aV < G {
		goto b
	}
	goto s
l:
	if l2 != 3 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = 0
	aP = m.G1
	aQ = Fn7379(m, l3, R, b+64, C, b+80, l2, o, aP+93776, C)
	a = m.M
	if aQ < C {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
y:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a0 == 0 {
		goto B
	}
	aa = h + 4
	if aa != 3 {
		g = g + 16
		h = aa
		goto I
	}
	goto e
F:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if a4&6 != 0 {
		goto Q
	}
	d = f
k:
	a7 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[167])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if ar == 0 {
		goto R
	}
	a9 = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, d)
	a = m.M
	as = a9
S:
	if 0 <= as {
		goto T
	}
	N = d
	O = 182
	goto p
f:
	N = f
	O = r
	goto p
u:
	L = 180
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		r = L
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		r = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = L
	goto f
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
U:
	aj = m.Env.PyObject_Size(m, ad)
	a = m.M
	if aj == -1 {
		goto u
	}
	j = m.Env.PyLong_FromSsize_t(m, aj)
	a = m.M
	if j == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if q == 0 {
		r = 180
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		d = q
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		d = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = q
	goto k
R:
	ba = m.Env.PyObject_SetAttr(m, c, aq, d)
	a = m.M
	as = ba
	goto S
T:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		k = d
		goto q
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
	k = d
	goto q
}
func Fn7423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aG, b, aH, A, B, J, C, aI, aJ, g, r, aK, aL, aM, s int32
	var K, c, L, N, aN, D, aO, k, O, t, aP, aQ, aR, P, Q, R int32
	var aS, aT, aU, S, T, h, U, V, W, X, aV, E, aW, l, Y, Z int32
	var aX, aY, aZ, aa, i, ab, ac, ad, a0, ae, a1, a2, a3, a4, af, u int32
	var ag, a5, ah, a6, ai, aj, e, ak, al, am, a7, a8, d, F, a9, an int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, v, f, bl, bm, n int32
	var w, ao, bn, bo, o, ap, aq, ar, as, at, au, av, aw, ax, p, ay int32
	var az, x, aA, aB, aC, bp, G, y, H, aD, j, z, aE, aF, q int32
	var bq int64
	_, _ = aM, aR
	I = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aH = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == I {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 19897
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 124857
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+124398, b)
	a = m.M
a:
	T = m.G1
	Fn7328(m, T+19860, 280, T+2057)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		q = j
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		q = j
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = j
	goto e
l:
	if 1073741823 < G {
		j = y
		goto f
	}
	aD = G + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aD
	if aD != 0 {
		j = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = y
	goto f
c:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	G = bp
	y = 0
	H = c
	goto l
m:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	aC = m.G1
	Fn7328(m, aC+19860, az, aC+2057)
	a = m.M
	goto c
d:
	ay = m.G1
	Fn7328(m, ay+19860, p, ay+2057)
	a = m.M
	goto c
g:
	U = m.Env.PyObject_IsInstance(m, c, h)
	a = m.M
	if U != -1 {
		goto A
	}
	az = 282
	x = h
	goto m
B:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto C
	}
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, R, aT)
	a = m.M
	if aU == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	S = Fn7330(m, D)
	a = m.M
	if S != 0 {
		h = S
		goto g
	}
D:
	p = 282
	goto d
E:
	if g == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
F:
	N = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[170])))
	D = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[171])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, D, aO)
	a = m.M
	if k == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		h = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	h = k
	goto g
j:
	if l2 != 1 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	c = s
	goto h
k:
	C = 0
	aI = m.G1
	aJ = Fn7379(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, aI+19897, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ < C {
		goto E
	}
	if l2 != 0 {
		c = g
		goto h
	}
	if g != 0 {
		c = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 19897
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 124857
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+124398, b+32)
	a = m.M
	goto a
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto k
A:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if U == 0 {
		goto I
	}
	e = c
i:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		j = e
		goto f
	}
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	G = al
	y = e
	H = e
	goto l
J:
	am = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[173])))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[174])))
	d = Fn7424(m, c, a7, a8)
	a = m.M
	if d != 0 {
		goto K
	}
	p = 287
	goto d
I:
	X = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[170])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[172])))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aV, E, aW)
	a = m.M
	if l == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		i = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	i = l
p:
	ab = m.Env.PyObject_IsInstance(m, c, i)
	a = m.M
	if ab != -1 {
		goto M
	}
	az = 284
	x = i
	goto m
L:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto q
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Z, aY)
	a = m.M
	if aZ != 0 {
		goto N
	}
	p = 284
	goto d
q:
	aa = Fn7330(m, E)
	a = m.M
	if aa != 0 {
		i = aa
		goto p
	}
	p = 284
	goto d
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
M:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if ab == 0 {
		goto J
	}
	a0 = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ae {
		goto O
	}
	a1 = m.G16
	*(*int32)(unsafe.Add(a, uint32(a1))) = ae + 1
O:
	a2 = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[177])))
	af = m.G16
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	u = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		goto s
	}
	a5 = m.G16
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ah
	if ah != 0 {
		goto s
	}
	a6 = m.G16
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	if u == 0 {
		p = 285
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		e = u
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		e = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto i
K:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G27
	if F != a9 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		f = d
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
	f = d
t:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[176])))
	n = m.Env.PyUnicode_Concat(m, bm, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto Q
	}
	if 1073741823 < w {
		goto u
	}
	ao = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	o = Fn7321(m, bo, b+68, -2147483647)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if o == 0 {
		goto b
	}
	Fn7420(m, o)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as == 0 {
		au = o
		goto w
	}
b:
	av = m.G1
	Fn7328(m, av+19860, 288, av+2057)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
P:
	ba = m.G26
	if F != ba {
		goto R
	}
	bb = m.G26
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = bd
x:
	if v == 0 {
		goto b
	}
	f = v
	goto t
R:
	be = m.G10
	if F == be {
		bf = m.G10
		bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
		bh = m.T0[bg].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		v = bh
		goto x
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[175])))
	bk = m.Env.PyObject_Format(m, d, bj)
	a = m.M
	v = bk
	goto x
w:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto b
Q:
	if 1073741823 < w {
		goto b
	}
	at = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto b
	}
	au = f
	goto w
}
func Fn8076(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn8692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 101596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27538
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+124398, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn8545(m, aO+101500, 794, aO+1635)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 101596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124398, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[180])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[181])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G12
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn8538(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn8545(m, aF+101500, 796, aF+1635)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn8649(m, l3, Q, b+56, b+72, l2, v, aW+101596)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn8649(m, l3, Q, b+56, b+72, l2, v, aR+101596)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn8545(m, ay+101500, 796, ay+1635)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn8548(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn8553(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn8554(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn8695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, N, aT, s, O, z, P, A, Q, aU, aV, B, R, C, S int32
	var t, aW, aX, aY, aZ, a0, T, D, E, U, a1, V, W, F, i, j int32
	var a2, a3, a4, a5, X, Y, G, a6, H, a7, n, Z, aa, a8, a9, ba int32
	var ab, c, ac, bb, I, bc, o, ad, ae, bd, be, bf, af, e, bg, bh int32
	var J, K, ag, ah, ai, aj, ak, p, k, al, am, L, an, ao, ap, aq int32
	var ar, d, as, at, au, av, aw, bi, bj, bk, bl, l, ax, ay, az, aA int32
	var aB, f, g, aC, aD, aE, aF, aG, aH, aI, h, u, aJ, aK, v, aL int32
	var aM, q, w, bm, bn, bo, x, aN, aO, y, aP, aQ, aR, r int32
	var bp int64
	_, _ = aY, bo
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bp = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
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
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 101596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+124398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aR = m.G1
	Fn8545(m, aR+101390, 839, aR+1635)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 101596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+124398, b+32)
	a = m.M
	goto c
B:
	q = i + 2
	goto a
C:
	q = i + 3
	goto a
f:
	Y = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[180])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[181])))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a6, H, a7)
	a = m.M
	if n == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		c = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	c = n
o:
	ac = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[180])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[182])))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bb, I, bc)
	a = m.M
	if o == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		e = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	e = o
p:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G12
	if bg == bh {
		goto F
	}
	ak = b + 60
	p = e
	k = 0
	al = -2147483648
G:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	L = Fn8538(m, p, ak, al)
	a = m.M
	if k == am {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	ar = 0
	if L != 0 {
		goto H
	}
	f = 0
	g = ar
i:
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
	if f == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	aI = m.G1
	Fn8545(m, aI+101390, 840, aI+1635)
	a = m.M
	h = 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		r = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		r = h
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = h
	goto e
s:
	T = (2 - l2) & 3
	if T == 0 {
		F = l2
		goto I
	}
	D = l2
	E = b + 72 + l2<<2
	U = T
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a1 == 0 {
		q = D
		goto a
	}
	V = D + 1
	W = U + -1
	if W != 0 {
		D = V
		E = E + 4
		U = W
		goto J
	}
	F = V
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = F
	j = b + 72 + F<<2
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 == 0 {
		q = i
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a3 != 0 {
		goto L
	}
	q = i + 1
	goto a
y:
	aZ = m.G1
	a0 = Fn8649(m, l3, O, b+56, b+72, l2, s, aZ+101596)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto s
m:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aU = m.G1
	aV = Fn8649(m, l3, O, b+56, b+72, l2, s, aU+101596)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a4 == 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a5 == 0 {
		goto C
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto K
	}
	goto f
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto Q
	}
	a8 = m.G22
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, aa, a9)
	a = m.M
	if ba == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ab = Fn8548(m, H)
	a = m.M
	if ab == 0 {
		goto b
	}
	c = ab
	goto o
t:
	aB = 0
	f = aB
	g = aB
	goto i
E:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto R
	}
	bd = m.G22
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ae, be)
	a = m.M
	if bf == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	af = Fn8548(m, I)
	a = m.M
	if af == 0 {
		goto t
	}
	e = af
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ak = b + 56
	p = J
	k = K
	al = 1
	goto G
H:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		f = L
		g = ar
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto v
	}
	bi = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	l = bi
w:
	if l != 0 {
		goto V
	}
	f = 0
	g = d
	goto i
v:
	if au == 0 {
		goto W
	}
	bj = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bj != 0 {
		bk = Fn8553(m, c, d)
		a = m.M
		l = bk
		goto w
	}
W:
	bl = Fn8554(m, c, d)
	a = m.M
	l = bl
	goto w
V:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		h = l
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		h = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
	goto k
}
func Fn8946(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn9000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, J, aL, s, K, y, L, z, N, aM, aN, A, O, B, P int32
	var t, aO, aP, aQ, aR, aS, Q, C, D, R, aT, S, T, E, i, j int32
	var aU, aV, aW, aX, U, aY, V, F, c, aZ, W, a0, a1, d, X, a2 int32
	var k, a3, a4, G, a5, a6, a7, a8, f, a9, ba, bb, bc, bd, H, Y int32
	var Z, l, aa, ab, ac, ad, be, bf, ae, bg, bh, bi, e, af, n, ag int32
	var ah, bj, bk, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, g, aw, ax, ay, az, aA, I, o, p, aB, aC, h, u, aD, aE int32
	var q, v, bl, bm, bn, w, aF, aG, x, aH, aI, aJ, r int32
	var bo int64
	_, _ = aQ, bn
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bo = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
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
	K = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 80115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+124398, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aJ = m.G1
	Fn8736(m, aJ+80075, 1555, aJ+3760)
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
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 80115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27538
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, v+124398, b+32)
	a = m.M
	goto c
B:
	q = i + 2
	goto b
C:
	q = i + 3
	goto b
f:
	aY = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[185])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if W == 0 {
		goto D
	}
	a0 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = a0
E:
	X = 1567
	if d == 0 {
		g = X
		goto a
	}
	a2 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[186])))
	a3 = m.G5
	if k != a3 {
		goto F
	}
	a4 = m.G5
	if d != a4 {
		goto g
	}
	l = 1
h:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
G:
	ad = *(*int32)(unsafe.Add(a, uint32(F)+4))
	be = m.G16
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[187])))
	if ad == be {
		goto H
	}
	bg = m.G35
	if ad != bg {
		goto I
	}
H:
	bh = Fn8894(m, F, ae)
	a = m.M
	e = bh
J:
	if e == 0 {
		goto n
	}
	if l != 0 {
		goto K
	}
	af = -1
L:
	n = Fn8867(m, e, af, 1)
	a = m.M
	if n == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if ai != 0 {
		o = c
		p = ai
		goto r
	}
	g = 1568
a:
	aw = m.G1
	Fn8736(m, aw+80075, g, aw+3760)
	a = m.M
	o = c
	p = 0
r:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		h = p
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		h = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		r = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		r = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = h
	goto e
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto M
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
N:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		q = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto N
	}
	E = S
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 72 + E<<2
O:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU == 0 {
		q = i
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aV != 0 {
		goto P
	}
	q = i + 1
	goto b
y:
	aR = m.G1
	aS = Fn8873(m, l3, K, b+56, b+72, l2, s, aR+80115)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aM = m.G1
	aN = Fn8873(m, l3, K, b+56, b+72, l2, s, aM+80115)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
P:
	aW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aW == 0 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aX == 0 {
		goto C
	}
	U = i + 4
	if U != 2 {
		i = U
		j = j + 16
		goto O
	}
	goto f
D:
	a1 = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = a1
	goto E
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8736(m, az+80075, ay, az+3760)
	a = m.M
	I = 0
	if aA == I {
		h = I
		goto j
	}
	o = aA
	p = I
	goto r
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	as = 1568
	if e == 0 {
		g = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		g = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = 1568
	if au == 0 {
		ax = e
		ay = av
		goto t
	}
	g = av
	goto a
v:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		g = X
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	ap = 1567
	if ao != 0 {
		g = ap
		goto a
	}
	ax = d
	ay = ap
	goto t
g:
	f = m.Env.PyObject_RichCompare(m, d, k, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	a9 = m.G18
	if f == a9 {
		goto w
	}
	ba = m.G17
	if f == ba {
		goto w
	}
	bb = m.G5
	if f != bb {
		goto U
	}
w:
	bc = m.G18
	H = base.B2i32(f == bc)
V:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto x
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if H < 0 {
		goto v
	}
	l = H
	goto h
F:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = m.G10
	if G == a5 {
		goto g
	}
	a6 = m.G26
	if G != a6 {
		goto W
	}
	if d != k {
		goto g
	}
	l = 1
	goto h
W:
	a7 = m.G27
	if G != a7 {
		goto g
	}
	if d == k {
		l = 1
		goto h
	}
	a8 = m.Env.PyUnicode_Equal(m, d, k)
	a = m.M
	l = base.B2i32(a8 != 0)
	goto h
U:
	bd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	H = bd
	goto V
I:
	bi = m.Env.PyObject_GetItem(m, F, ae)
	a = m.M
	e = bi
	goto J
K:
	af = 0
	goto L
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aV, b, aW, K, L, X, aX, aY, g, z, aZ, a0, a1, A, Y int32
	var c, a2, Z, aa, B, ab, a3, ac, ad, p, a4, C, a5, a6, a7, ae int32
	var af, a8, ag, ah, ai, aj, ak, D, al, a9, am, an, h, ba, bb, ao int32
	var ap, aq, ar, as, at, i, au, bc, s, bd, be, bf, bg, bh, d, av int32
	var aw, bi, bj, ax, bk, t, E, ay, N, az, aA, aB, aC, bl, O, F int32
	var aD, aE, j, aF, bm, u, bn, bo, bp, bq, br, e, aG, aH, bs, bt int32
	var P, bu, bv, bw, v, G, aI, Q, aJ, aK, w, x, bx, by, R, S int32
	var f, aL, aM, T, bz, H, aN, aO, aP, aQ, k, l, n, aR, U, aS int32
	var o, q, bA, I, J, y, aT, r int32
	var bB, aU, V int64
	_, _, _, _, _ = a1, a4, a7, ba, by
	W = 0
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	aW = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == W {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 65585
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 124857
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, C+124398, b)
	a = m.M
b:
	aE = m.G1
	Fn8736(m, aE+65564, 2985, aE+3760)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
f:
	if 1073741823 < I {
		r = y
		goto d
	}
	aT = I + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aT
	if aT != 0 {
		r = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = y
	goto d
c:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	I = bA
	J = o
	y = q
	goto f
a:
	Fn8704(m, k)
	a = m.M
	Fn8704(m, l)
	a = m.M
	aR = m.G1
	Fn8736(m, aR+65564, n, aR+3760)
	a = m.M
	U = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS == U {
		r = U
		goto d
	}
	o = aS
	q = U
	goto c
l:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	o = c
	q = aQ
	goto c
v:
	bx = m.G5
	by = Fn8754(m, e, bx, b+64)
	a = m.M
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(R)
	S = 2987
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if f == R {
		k = e
		l = R
		n = S
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	T = 0
	bz = m.Env.PyList_Sort(m, f)
	a = m.M
	if T <= bz {
		goto w
	}
	k = T
	l = f
	n = S
	goto a
e:
	k = 0
	l = w
	n = x
	goto a
g:
	G = 2987
	aI = m.G1
	Fn8736(m, aI+34364, G, aI+3760)
	a = m.M
	Q = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		w = Q
		x = G
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		w = Q
		x = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = Q
	x = G
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
x:
	bm = m.G2
	u = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192])))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194])))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	e = Fn8876(m, bn, bm+4764, bo, j, bp, bq, br)
	a = m.M
	if e == 0 {
		v = j
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto o
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bt)
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if bs == P {
		goto v
	}
	bu = m.G1
	bv = m.G9
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+54673)
	a = m.M
	k = e
	l = P
	n = 2987
	goto a
y:
	if Z&33554432 == 0 {
		goto z
	}
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[190])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[191])))
	if al < 1 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if a9 != 28 {
		goto p
	}
	am = m.G1
	an = al + -1
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[191]))) = an
	h = *(*int32)(unsafe.Add(a, uint32(am+1028484+an<<2)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	ba = m.Env.PyObject_Init(m, h, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	i = h
A:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
B:
	bc = m.G2
	s = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[192])))
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	d = Fn8876(m, bd, bc+4763, be, i, bf, bg, bh)
	a = m.M
	if d == 0 {
		t = i
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G13
	if bi != bj {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bk
	J = c
	y = d
	goto f
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+152))
	ag = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if ag != 0 {
		j = ag
		goto n
	}
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		v = ah
		goto g
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	v = aj
	goto g
E:
	if g == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	if Z&536870912 == 0 {
		goto y
	}
	aa = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[199])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[200])))
	if ab < 1 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if a3 != 20 {
		goto r
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[200]))) = ad
	p = *(*int32)(unsafe.Add(a, uint32(ac+1028484+ad<<2)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(p))) = aU
	a4 = m.Env.PyObject_Init(m, p, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	j = p
	goto n
j:
	if l2 != 1 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	c = A
	goto i
k:
	aX = m.G1
	aY = Fn8873(m, l3, l1+l2<<2, b+64, b+76, l2, K, aX+65585)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY < 0 {
		goto E
	}
	if l2 != 0 {
		c = g
		goto i
	}
	if g != 0 {
		c = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 65585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, z+124398, b+32)
	a = m.M
	goto b
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto k
s:
	if 1073741823 < O {
		o = c
		q = F
		goto c
	}
	aD = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD == 0 {
		aP = d
		aQ = F
		goto l
	}
	o = c
	q = F
	goto c
C:
	aC = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if aC != 0 {
		goto H
	}
	k = d
	l = 0
	n = 2989
	goto a
D:
	aB = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	O = aB
	F = d
	goto s
h:
	E = 2989
	ay = m.G1
	Fn8736(m, ay+34364, E, ay+3760)
	a = m.M
	N = 0
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		w = N
		x = E
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		w = N
		x = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = 0
	l = N
	n = E
	goto a
z:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as <= 1073741823 {
		goto I
	}
	r = c
	goto d
p:
	bb = *(*int32)(unsafe.Add(a, uint32(D)+152))
	ao = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if ao != 0 {
		i = ao
		goto A
	}
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		t = ap
		goto h
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	t = ar
	goto h
I:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	I = at
	J = c
	y = c
	goto f
H:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bl
	F = aC
	goto s
w:
	H = m.Env.PyList_AsTuple(m, f)
	a = m.M
	if H == 0 {
		k = T
		l = f
		n = S
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		o = c
		q = H
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		o = c
		q = H
		goto c
	}
	aP = f
	aQ = H
	goto l
}
func Fn9095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 101596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27538
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+124398, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn8736(m, aO+101560, 3227, aO+3760)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 101596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124398, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[204])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[205])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G12
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn8729(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn8736(m, aF+101560, 3228, aF+3760)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn8873(m, l3, Q, b+56, b+72, l2, v, aW+101596)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn8873(m, l3, Q, b+56, b+72, l2, v, aR+101596)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn8736(m, ay+101560, 3228, ay+3760)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn8739(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn8740(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn8741(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn9284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aO, b, T, p, U, B, V, C, W, D, X, aP, aQ, E, Y int32
	var F, Z, G, aa, q, aR, aS, aT, aU, aV, ab, ac, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ad, d, ae, k, a1, a2, l, n, af int32
	var ag, L, N, ah, ai, r, e, f, s, c, aj, ak, al, am, O, an int32
	var P, Q, a3, a4, g, ao, a5, a6, t, ap, aq, ar, as, at, au, av int32
	var aw, ax, a7, ay, az, u, R, aA, h, v, aB, aC, aD, aE, aF, aG int32
	var o, w, a8, a9, ba, x, aH, aI, y, aJ, aK, z, aL, aM, aN, A int32
	var bb, bc int64
	_, _ = aT, ba
	S = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == S {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+124398, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aN = m.G1
	Fn9125(m, aN+106329, 1083, aN+2093)
	a = m.M
	A = 0
i:
	m.G0 = b + 96
	return A
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124398, b+32)
	a = m.M
	goto b
z:
	o = j + 2
	goto a
A:
	o = j + 3
	goto a
B:
	o = l2 + I
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G12
	if a1 == a2 {
		goto D
	}
	r = b + 68
	e = 0
	f = d
	s = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = Fn9118(m, f, r, s)
	a = m.M
	if e == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto F
	}
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	P = an
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	g = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[210])))
	if g == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
H:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[211])))
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), g)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if t == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto I
	}
	h = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		A = h
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		A = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = h
	goto i
u:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		K = l2
		goto J
	}
	H = b + 80 + l2<<2
	I = 0
K:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto B
	}
	J = I + 1
	if ac^J != 3 {
		H = H + 4
		I = J
		goto K
	}
	K = l2 + J
J:
	if uint32(l2) < 3 {
		goto d
	}
	i = b + 80 + K<<2
	j = K
L:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		o = j
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto a
w:
	aU = m.G1
	aV = Fn9182(m, l3, U, b+64, b+80, l2, p, aU+107059)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn9182(m, l3, U, b+64, b+80, l2, p, aP+107059)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto d
	}
	goto u
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto A
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto L
	}
	goto d
D:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
U:
	L = 2
	N = b + 64
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	e = n
	f = l
	s = L
	goto j
v:
	if 1073741823 < R {
		h = u
		goto f
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto f
I:
	az = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	u = c
	R = az
	goto v
E:
	ay = m.G1
	Fn9125(m, ay+106329, 1087, ay+2093)
	a = m.M
	h = 0
	goto f
e:
	ax = m.G1
	Fn9125(m, ax+106329, 1088, ax+2093)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	R = a7
	goto v
G:
	if 1073741823 < P {
		goto e
	}
	aw = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn9289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aO, b, T, p, U, B, V, C, W, D, X, aP, aQ, E, Y int32
	var F, Z, G, aa, q, aR, aS, aT, aU, aV, ab, ac, H, I, aW, J int32
	var K, i, j, aX, aY, aZ, a0, ad, d, ae, k, a1, a2, l, n, af int32
	var ag, L, N, ah, ai, r, e, f, s, c, aj, ak, al, am, O, an int32
	var P, Q, a3, a4, g, ao, a5, a6, t, ap, aq, ar, as, at, au, av int32
	var aw, ax, a7, ay, az, u, R, aA, h, v, aB, aC, aD, aE, aF, aG int32
	var o, w, a8, a9, ba, x, aH, aI, y, aJ, aK, z, aL, aM, aN, A int32
	var bb, bc int64
	_, _ = aT, ba
	S = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == S {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, q+124398, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aN = m.G1
	Fn9125(m, aN+106667, 1141, aN+2093)
	a = m.M
	A = 0
i:
	m.G0 = b + 96
	return A
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124398, b+32)
	a = m.M
	goto b
z:
	o = j + 2
	goto a
A:
	o = j + 3
	goto a
B:
	o = l2 + I
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G12
	if a1 == a2 {
		goto D
	}
	r = b + 68
	e = 0
	f = d
	s = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = Fn9118(m, f, r, s)
	a = m.M
	if e == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto F
	}
	an = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	P = an
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	g = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[210])))
	if g == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
H:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[211])))
	t = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483647), g)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if t == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 1073741823 {
		goto I
	}
	h = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		A = h
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		A = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = h
	goto i
u:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		K = l2
		goto J
	}
	H = b + 80 + l2<<2
	I = 0
K:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if aW == 0 {
		goto B
	}
	J = I + 1
	if ac^J != 3 {
		H = H + 4
		I = J
		goto K
	}
	K = l2 + J
J:
	if uint32(l2) < 3 {
		goto d
	}
	i = b + 80 + K<<2
	j = K
L:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		o = j
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto M
	}
	o = j + 1
	goto a
w:
	aU = m.G1
	aV = Fn9182(m, l3, U, b+64, b+80, l2, p, aU+107059)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto u
n:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aP = m.G1
	aQ = Fn9182(m, l3, U, b+64, b+80, l2, p, aP+107059)
	a = m.M
	if aQ < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto d
	}
	goto u
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto o
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto p
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto A
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto L
	}
	goto d
D:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
U:
	L = 2
	N = b + 64
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		r = N
		e = n
		f = l
		s = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = N
	e = n
	f = l
	s = L
	goto j
v:
	if 1073741823 < R {
		h = u
		goto f
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto f
I:
	az = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	u = c
	R = az
	goto v
E:
	ay = m.G1
	Fn9125(m, ay+106667, 1145, ay+2093)
	a = m.M
	h = 0
	goto f
e:
	ax = m.G1
	Fn9125(m, ax+106667, 1146, ax+2093)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	R = a7
	goto v
G:
	if 1073741823 < P {
		goto e
	}
	aw = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn9381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, b, f, x, y, H, z, I, aF, aG, J, aH, K, aI, L int32
	var g, aJ, aK, N, aL, aM, aN, aO, O, aP, aQ, aR, aS, P, aT, aU int32
	var aV, aW, Q, aX, aY, aZ, A, a0, B, R, C, S, a1, c, a2, T int32
	var U, a3, V, a4, a5, W, D, a6, a7, X, h, a8, a9, ba, bb, bc int32
	var E, bd, be, Y, d, bf, Z, bg, i, aa, ab, j, ac, ad, ae, af int32
	var k, ag, ah, l, ai, aj, n, ak, al, bh, o, am, bi, an, bj, bk int32
	var ao, p, bl, bm, bn, q, ap, aq, r, ar, as, s, at, au, t, av int32
	var aw, u, ax, ay, v, az, aA, w, aB, aC, aD, e int32
	var F, bo, bp, bq, br int64
	_, _ = ba, bn
	G = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	f = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == G {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 40825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, h+124398, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	aD = m.G1
	Fn9325(m, aD+40670, 171, aD+4160)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 40825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27538
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+124398, b+32)
	a = m.M
	goto d
c:
	bf = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Z {
		goto y
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = Z + 1
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bh = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o == 0 {
		e = bh
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	bi = m.G5
	if 1073741823 < am {
		e = bi
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	bj = m.G5
	if an != 0 {
		e = bj
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bk = m.G5
	e = bk
	goto b
u:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	if 1073741823 < E {
		goto z
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = E + 1
z:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	d = Y
	goto c
v:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	E = bc
	goto u
p:
	if l2 != 2 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	a1 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(a1)))
	if c < 1073741824 {
		goto C
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
D:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	D = a3
E:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	if 1073741823 < D {
		goto v
	}
	a7 = m.G5
	X = D + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = X
	E = X
	goto u
q:
	aF = m.G1
	aG = Fn9371(m, l3, l1+l2<<2, b+64, b+96, l2, x, aF+40825)
	a = m.M
	if aG < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J != 0 {
		g = J
		goto F
	}
	aH = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K {
		goto G
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = K + 1
G:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	g = L
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ != 0 {
		goto H
	}
	aK = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < N {
		goto I
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = N + 1
I:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
H:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN != 0 {
		goto J
	}
	aO = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < O {
		goto K
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = O + 1
K:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
J:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR != 0 {
		goto L
	}
	aS = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < P {
		goto M
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = P + 1
M:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
L:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aV != 0 {
		goto N
	}
	aW = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Q {
		goto O
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = Q + 1
O:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
N:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aZ == 0 {
		ao = l2
		goto s
	}
	A = l2 + 1
	if A == 2 {
		d = g
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+A<<2)))
	if a0 == 0 {
		ao = A
		goto s
	}
	d = g
	goto c
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto q
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto r
R:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	if c < 1073741822 {
		goto S
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	goto v
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if c != 1073741823 {
		goto R
	}
	goto D
S:
	a5 = m.G5
	W = c + 3
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	D = W
	goto E
}
func Fn9747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, P, aQ, v, Q, C, R, D, S, aR, aS, E, T, F, U int32
	var w, aT, aU, aV, aW, aX, V, G, H, W, aY, X, Y, I, k, l int32
	var aZ, a0, a1, a2, Z, aa, g, c, a3, J, a4, q, ab, ac, a5, a6 int32
	var a7, ad, d, ae, a8, a9, r, s, af, ag, K, L, ah, ai, f, h int32
	var x, y, aj, N, ak, al, am, an, ao, e, ap, aq, ar, as, at, ba int32
	var bb, bc, bd, n, au, av, aw, ax, ay, O, o, p, az, aA, aB, aC int32
	var aD, aE, aF, i, aG, aH, j, aI, aJ, t, z, be, bf, bg, A, aK int32
	var aL, B, aM, aN, aO, u int32
	var bh int64
	_, _ = aV, bg
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	Q = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 101596
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27538
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+124398, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aO = m.G1
	Fn9626(m, aO+101454, 1006, aO+2429)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 101596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, z+124398, b+32)
	a = m.M
	goto b
A:
	t = k + 2
	goto a
B:
	t = k + 3
	goto a
e:
	aa = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[219])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[220])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if q == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	d = q
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G12
	if a8 == a9 {
		goto E
	}
	f = 0
	h = c
	x = b + 60
	y = -2147483648
h:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn9612(m, h, x, y)
	a = m.M
	if f == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ao = 0
	if N != 0 {
		goto F
	}
	o = 0
	p = ao
q:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aF = m.G1
	Fn9626(m, aF+101454, 1008, aF+2429)
	a = m.M
	i = 0
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = i
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
l:
	if g == 0 {
		u = j
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		u = j
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		u = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = j
	goto d
s:
	V = (2 - l2) & 3
	if V == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 72 + l2<<2
	W = V
H:
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if aY == 0 {
		t = G
		goto a
	}
	X = G + 1
	Y = W + -1
	if Y != 0 {
		G = X
		H = H + 4
		W = Y
		goto H
	}
	I = X
G:
	if uint32(l2+1) < 3 {
		goto e
	}
	k = I
	l = b + 72 + I<<2
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		t = k
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a0 != 0 {
		goto J
	}
	t = k + 1
	goto a
x:
	aW = m.G1
	aX = Fn9730(m, l3, Q, b+56, b+72, l2, v, aW+101596)
	a = m.M
	if aX < 0 {
		goto b
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aR = m.G1
	aS = Fn9730(m, l3, Q, b+56, b+72, l2, v, aR+101596)
	a = m.M
	if aS < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto n
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a1 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a2 == 0 {
		goto B
	}
	Z = k + 4
	if Z != 2 {
		k = Z
		l = l + 16
		goto I
	}
	goto e
t:
	ay = m.G1
	Fn9626(m, ay+101454, 1008, ay+2429)
	a = m.M
	O = 0
	if c == O {
		j = O
		goto l
	}
	i = O
	goto f
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto O
	}
	a5 = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ac, a6)
	a = m.M
	if a7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ad = Fn9629(m, J)
	a = m.M
	if ad == 0 {
		goto t
	}
	d = ad
	goto o
E:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
P:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	K = 1
	L = b + 56
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		f = s
		h = r
		x = L
		y = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = s
	h = r
	x = L
	y = K
	goto h
F:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		o = 0
		p = N
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto u
	}
	ba = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	n = ba
v:
	if n == 0 {
		o = e
		p = ao
		goto q
	}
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = n
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = n
	goto f
u:
	if ar == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb != 0 {
		bc = Fn9634(m, d, e)
		a = m.M
		n = bc
		goto v
	}
S:
	bd = Fn9635(m, d, e)
	a = m.M
	n = bd
	goto v
}
func Fn9832(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn10177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, c, d, a3, a4, aa, H, a5, a6, a7, j, ab, a8, a9, ba, ac int32
	var bb, bc, ad, ae, af, I, t, J, bd, ag, ah, K, be, bf, b, s int32
	var u, k, bg, bh, ai, bi, L, aj, N, ak, al, O, P, am, an, bj int32
	var bk, bl, ao, ap, aq, ar, as, at, Q, v, au, av, bm, aw, R, bn int32
	var ax, bo, bp, f, ay, w, bq, br, bs, bt, az, aA, aB, aC, aD, bu int32
	var aE, S, bv, aF, bw, bx, h, x, by, aG, T, bz, aH, bA, bB, l int32
	var bC, bD, e, aI, aJ, U, bE, aK, aL, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, y, bQ, V, z, aM, g, aN, bR, bS, bT, aO, i int32
	var aP, aQ, bU, bV, bW, aR, aS, aT, aU, aV, aW, aX, A, aY, aZ, W int32
	var B, C, D, a0, E, F, X, n, o, p, q, r, Y, bX, a1, G int32
	var Z int32
	_ = ba
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a3 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		Z = 0
	}
k:
	m.G0 = c + 32
	return Z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10040(m, l0)
	a = m.M
	Z = G
	goto k
a:
	Fn10003(m, q)
	a = m.M
	Fn10003(m, n)
	a = m.M
	Fn10003(m, r)
	a = m.M
	Fn10003(m, p)
	a = m.M
	Y = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bX == Y {
		G = Y
		goto b
	}
	a1 = m.G1
	Fn10158(m)
	a = m.M
	Fn10027(m, a1+35791, o, a1+1596)
	a = m.M
	G = Y
	goto b
c:
	X = 0
	n = X
	o = E
	p = F
	q = X
	r = X
	goto a
d:
	a0 = 0
	n = a0
	o = B
	p = C
	q = D
	r = a0
	goto a
e:
	k = u
y:
	if s != 0 {
		goto z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = m.G14
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg != bh {
		goto A
	}
	if ai <= k {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(bi+k<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if aj < 1073741824 {
		al = aj
		O = L
		goto l
	}
	P = L
m:
	at = P
	Q = k + 1
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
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
	bm = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[221])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ax == 0 {
		goto C
	}
	bo = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, R, aw)
	a = m.M
	f = bo
D:
	ay = 182
	w = 0
	if f == w {
		B = ay
		C = w
		D = b
		goto d
	}
	bq = m.G18
	if f == bq {
		goto n
	}
	br = m.G17
	if f == br {
		goto n
	}
	bs = m.G5
	if f != bs {
		goto E
	}
n:
	bt = m.G18
	aB = base.B2i32(f == bt)
F:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if aB == 0 {
		k = Q
		goto y
	}
	bu = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[222])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aF == 0 {
		goto G
	}
	bw = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, S, aE)
	a = m.M
	h = bw
H:
	x = 180
	if h == 0 {
		B = x
		C = w
		D = b
		goto d
	}
	by = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[222])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aH == 0 {
		goto I
	}
	bA = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, T, aG)
	a = m.M
	l = bA
J:
	if l == 0 {
		W = w
		goto h
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	e = Fn10026(m, bD, c+20, -2147483647)
	a = m.M
	if e != 0 {
		goto K
	}
	n = h
	o = x
	p = 0
	q = b
	r = l
	goto a
x:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	if l2 == K {
		goto L
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = ah
	s = be
	u = bf
	goto e
w:
	a4 = m.G5
	if l2 == a4 {
		goto M
	}
	aa = 180
	H = 0
	if l2 == H {
		E = aa
		F = H
		goto c
	}
	a5 = m.G1
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.Env.PyErr_SetString(m, a7, a5+36494)
	a = m.M
	E = aa
	F = H
	goto c
M:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		ab = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = ab + 117058
		a8 = m.G41
		a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
		ba = m.Env.PyErr_Format(m, a9, ab+9011, c)
		a = m.M
		E = 181
		F = 0
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = m.G14
	if ac == bb {
		goto N
	}
	bc = m.G13
	if ac != bc {
		goto O
	}
N:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad <= 1073741823 {
		goto P
	}
	b = j
	s = 0
	u = 0
	goto e
O:
	af = 181
	I = 0
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if t == I {
		E = af
		F = I
		goto c
	}
	J = 0
	bd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if ag == J {
		n = J
		o = af
		p = I
		q = t
		r = J
		goto a
	}
	b = t
	s = ag
	u = -1
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	ae = 0
	b = j
	s = ae
	u = ae
	goto e
L:
	B = 180
	C = K
	D = ah
	goto d
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		G = aq
		goto b
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	G = as
	goto b
z:
	am = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if am != 0 {
		at = am
		Q = k
		goto B
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto f
	}
	bj = m.G25
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn10051(m, an, bk)
	a = m.M
	if bl != 0 {
		goto Q
	}
	B = 181
	C = 0
	D = b
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
	P = O
	goto m
A:
	if ai <= k {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+16+k<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		P = N
		goto m
	}
	al = ak
	O = N
	goto l
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
C:
	bp = m.Env.PyObject_GetAttr(m, R, aw)
	a = m.M
	f = bp
	goto D
E:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if az <= aA {
		aB = aA
		goto F
	}
	n = f
	o = ay
	p = 0
	q = b
	r = az
	goto a
G:
	bx = m.Env.PyObject_GetAttr(m, S, aE)
	a = m.M
	h = bx
	goto H
I:
	bB = m.Env.PyObject_GetAttr(m, T, aG)
	a = m.M
	l = bB
	goto J
h:
	n = h
	o = x
	p = W
	q = b
	r = 0
	goto a
K:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G27
	if U != bE {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto S
	}
	g = e
i:
	aN = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	bT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = Fn10166(m, c+16, 3, bT+18, aO<<25>>31+int32(uint32(aO)>>2)&7)
	a = m.M
	if i != 0 {
		goto T
	}
	n = h
	o = x
	p = 0
	q = b
	r = g
	goto a
r:
	if 1073741823 < V {
		g = z
		goto i
	}
	aM = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		g = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = z
	goto i
R:
	bF = m.G26
	if U != bF {
		goto U
	}
	bG = m.G26
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+44))
	bI = m.T0[bH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = bI
s:
	if y == 0 {
		W = e
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	V = bQ
	z = y
	goto r
S:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	V = aL
	z = e
	goto r
U:
	bJ = m.G10
	if U == bJ {
		bK = m.G10
		bL = *(*int32)(unsafe.Add(a, uint32(bK)+44))
		bM = m.T0[bL].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		y = bM
		goto s
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[226])))
	bP = m.Env.PyObject_Format(m, e, bO)
	a = m.M
	y = bP
	goto s
T:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[227])))
	bW = m.Env.PyObject_GetOptionalAttr(m, h, bV, c+28)
	a = m.M
	if bW != 0 {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
W:
	aT = i
X:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Z = aT
	goto k
V:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aS == 0 {
		W = i
		goto h
	}
	aT = aS
	goto X
}
func Fn10434(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn10816(m *base.Module, l0 int32) float64 {
	a := m.M
	var a6, h, y, i, ah, a7, b, j, r, z, A, a8, a9, ba, k, bb int32
	var bc, bd, ai, B, C, d, D, l, E, F, be, bf, bg, n, bh, bi int32
	var bj, aj, ak, al, am, G, H, an, ao, ap, aq, ar, as, I, bk, at int32
	var au, av, aw, bl, ax, ay, az, aA, bm, J, K, c, o, L, aB, N int32
	var bn, bo, aC, bp, bq, aD, br, bs, O, P, Q, bt, bu, aE, bv, bw int32
	var aF, bx, by, R, S, aG, T, bz, s, aH, t, bA, bB, bC, bD, aI int32
	var bE, u, aJ, v, bF, bG, bH, bI, aK, bJ, w, aL, x, bK, bL, bM int32
	var bN, U, V, aM, aN, W, aO, X, Y, Z, aP, bO, bP, bQ, f, aQ int32
	var aa, aR, aS, bR, aT, p, ab, ac, ad, ae, aU, bS, bT, bU, g, aV int32
	var af, aW, aX, bV, bW, q, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, ag, e float64
	a6 = m.G0
	h = a6 - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(uint32(y)>>2) & 7
	if y&32 == 0 {
		goto p
	}
	if y&64 != 0 {
		goto q
	}
	ah = 28
r:
	b = l0 + ah
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	z = -4
	A = -2
t:
	switch i + -1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+z+4)))
	k = ba
d:
	if 127 < uint32(k) {
		goto w
	}
	bb = m.G45
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+k))))
	ai = bc
x:
	B = A + 2
	C = z + 4
	d = r + 1
	if ai != 0 {
		r = d
		z = C
		A = B
		goto t
	}
	D = r + 0
	if j+-1 <= D {
		am = j
		goto e
	}
	l = j
	E = j<<1 + b + -2
	F = j<<2 + b + -4
y:
	switch i + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	n = bg
f:
	if 127 < uint32(n) {
		goto B
	}
	bh = m.G45
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	aj = bi
C:
	if aj == 0 {
		am = l
		goto e
	}
	ak = -2
	al = l + -1
	if l+ak <= D {
		G = al
		goto g
	}
	l = al
	E = E + ak
	F = F + -4
	goto y
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = a7
	goto s
q:
	ah = 20
	goto r
v:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+A+2))))
	k = a9
	goto d
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	k = a8
	goto d
w:
	bd = m.Env.X_PyUnicode_IsWhitespace(m, k)
	a = m.M
	ai = bd
	goto x
g:
	H = G - d
	an = 1
	ao = H + an
	if ao < an {
		goto a
	}
	switch i + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ay = base.B2i32(ax == 45)
	az = ay | base.B2i32(ax == 43)
	aA = az + d + -1
	bm = *(*int32)(unsafe.Add(a, uint32(b+aA<<2)))
	J = az
	K = bm
	c = aA
	o = ay
h:
	L = G - J
	aB = L + -2
	switch K + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto F
	default:
	case 27, 59:
		goto G
	case 32, 64:
		goto H
	}
a:
	q = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if q != 0 {
		goto I
	}
	e = float64(-1)
b:
	m.G0 = h + 48
	return e
e:
	G = am
	goto g
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = bf
	goto f
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+-1+l))))
	n = be
	goto f
B:
	bj = m.Env.X_PyUnicode_IsWhitespace(m, n)
	a = m.M
	aj = bj
	goto C
E:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+B))))
	au = base.B2i32(at == 45)
	av = au | base.B2i32(at == 43)
	aw = av + d + -1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw<<1))))
	J = av
	K = bl
	c = aw
	o = au
	goto h
D:
	ap = -1
	aq = b + d + ap
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = base.B2i32(ar == 45)
	I = as | base.B2i32(ar == 43)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	J = I
	K = bk
	c = I + d + ap
	o = as
	goto h
F:
	aM = b + B
	aN = b + C
	if 39 < uint32(ao) {
		goto J
	}
	W = D + b
	aO = H + 2
	X = h
	Y = aN
	Z = aM
	aP = 1
K:
	switch i + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	f = bQ
i:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(f)
	if 127 < uint32(f) {
		goto a
	}
	aQ = base.B2i32(f == 95) | base.B2i32(f == 46)
	if aP&aQ != 0 {
		goto a
	}
	aa = X + base.B2i32(f != 95)
	aR = aO + -1
	if aR != 0 {
		W = W + 1
		aO = aR
		X = aa
		Y = Y + 4
		Z = Z + 2
		aP = aQ
		goto K
	}
	if f == 46 {
		goto a
	}
	if f == 95 {
		goto a
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aS)
	a3 = m.Env.PyOS_string_to_double(m, h, h+44, aS)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bR != aa {
		a5 = a3
		goto j
	}
	e = a3
	goto b
G:
	if uint32(L-d+1) < 3 {
		goto a
	}
	Q = c + 1
	switch i + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aF = 2
	bx = *(*int32)(unsafe.Add(a, uint32(b+Q<<(uint(aF)%32))))
	by = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aF)%32)+8)))
	R = by
	S = base.B2i32(bx&-33 == 78)
k:
	aG = S & base.B2i32(R&-33 == 70)
	if aB != d {
		goto l
	}
	if aG == 0 {
		goto l
	}
	if o != 0 {
		goto P
	}
	a1 = math.Float64frombits(uint64(0x7ff0000000000000))
Q:
	e = a1
	goto b
H:
	if aB != d {
		goto a
	}
	N = c + 1
	switch i + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aD = 2
	br = *(*int32)(unsafe.Add(a, uint32(b+N<<(uint(aD)%32))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+c<<(uint(aD)%32)+8)))
	O = base.B2i32(br&-33 != 65)
	P = bs
m:
	if O != 0 {
		goto a
	}
	if P&-33 != 78 {
		goto a
	}
	if o != 0 {
		goto T
	}
	a0 = math.Float64frombits(uint64(0x7ff8000000000000))
U:
	e = a0
	goto b
S:
	aC = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b+N<<(uint(aC)%32)))))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aC)%32)+4))))
	O = base.B2i32(bp&65503 != 65)
	P = bq
	goto m
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	O = base.B2i32(bn&223 != 65)
	P = bo
	goto m
T:
	a0 = math.Float64frombits(uint64(0xfff8000000000000))
	goto U
O:
	aE = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+Q<<(uint(aE)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<(uint(aE)%32)+4))))
	R = bw
	S = base.B2i32(bv&65503 == 78)
	goto k
N:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+2))))
	R = bu
	S = base.B2i32(bt&223 == 78)
	goto k
l:
	if L+-7 != d {
		goto a
	}
	T = c + 3
	switch i + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aK = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(b+T<<(uint(aK)%32))))
	w = -33
	aL = 73
	x = b + c<<(uint(aK)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bM = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(x+28)))
	U = base.B2i32(bJ&w == aL) & base.B2i32(bK&w == 78) & base.B2i32(bL&w == aL) & base.B2i32(bM&w == 84)
	V = bN
n:
	if aG&(U&base.B2i32(V&-33 == 89)) != 1 {
		goto a
	}
	if o != 0 {
		goto X
	}
	a2 = math.Float64frombits(uint64(0x7ff0000000000000))
Y:
	e = a2
	goto b
P:
	a1 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Q
W:
	aI = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+T<<(uint(aI)%32)))))
	u = 65503
	aJ = 73
	v = b + c<<(uint(aI)%32)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(v+8))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(v+10))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v+12))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	U = base.B2i32(bE&u == aJ) & base.B2i32(bF&u == 78) & base.B2i32(bG&u == aJ) & base.B2i32(bH&u == 84)
	V = bI
	goto n
V:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	s = 223
	aH = 73
	t = b + c
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t+6))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	U = base.B2i32(bz&s == aH) & base.B2i32(bA&s == 78) & base.B2i32(bB&s == aH) & base.B2i32(bC&s == 84)
	V = bD
	goto n
X:
	a2 = math.Float64frombits(uint64(0xfff0000000000000))
	goto Y
j:
	if base.F64_ne(a5, float64(-1)) != 0 {
		goto a
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		e = float64(-1)
		goto b
	}
	goto a
J:
	aT = H + 2
	p = m.Env.PyMem_Malloc(m, aT)
	a = m.M
	if p == 0 {
		goto a
	}
	ab = 0
	ac = p
	ad = aN
	ae = aM
	aU = 1
Z:
	switch i + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	g = bU
o:
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(g)
	if 127 < uint32(g) {
		goto c
	}
	aV = base.B2i32(g == 95) | base.B2i32(g == 46)
	if aU&aV != 0 {
		goto c
	}
	af = ac + base.B2i32(g != 95)
	aW = ab + 1
	if aT != aW {
		ab = aW
		ac = af
		ad = ad + 4
		ae = ae + 2
		aU = aV
		goto Z
	}
	if g == 95 {
		goto c
	}
	if g != 46 {
		goto ac
	}
c:
	m.Env.PyMem_Free(m, p)
	a = m.M
	goto a
M:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	f = bP
	goto i
L:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	f = bO
	goto i
ac:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aX)
	a4 = m.Env.PyOS_string_to_double(m, p, h+44, aX)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.Env.PyMem_Free(m, p)
	a = m.M
	if bV == af {
		e = a4
		goto b
	}
	a5 = a4
	goto j
ab:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	g = bT
	goto o
aa:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b+d+ab+-1))))
	g = bS
	goto o
I:
	ag = *(*float64)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		e = ag
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		e = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = ag
	goto b
}
func Fn11655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aR, b, aS, G, H, P, I, aT, aU, k, u, aV, aW, aX, v int32
	var Q, h, w, f, R, aY, S, aZ, T, a0, x, a1, a2, a3, U, V int32
	var a4, c, y, a5, W, a6, a7, a8, X, a9, ba, Y, bb, Z, aa, ab int32
	var ac, l, ad, ae, bc, bd, J, K, af, ag, be, z, A, r, L, N int32
	var o, ah, ai, aj, ak, B, d, e, bf, g, al, am, an, p, ao, ap int32
	var bg, bh, bi, aq, bj, bk, n, ar, as, at, au, bl, av, aw, ax, ay int32
	var az, aA, q, C, aB, aC, s, aD, aE, i, aF, aG, aH, aI, D, aJ int32
	var aK, E, aL, aM, aN, j, F, aO, aP, aQ, t int32
	var bm int64
	_, _, _ = aX, a3, a8
	O = 0
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	aS = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	if l3 == O {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 14543
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 124857
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+124398, b+16)
	a = m.M
a:
	aQ = m.G1
	Fn11507(m, aQ+14514, 189, aQ+2541)
	a = m.M
	t = 0
d:
	m.G0 = b + 96
	return t
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		t = j
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		t = j
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		t = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = j
	goto d
c:
	aN = m.G1
	Fn11507(m, aN+14514, 195, aN+2541)
	a = m.M
	j = w
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	y = 0
	if c == y {
		i = y
		goto e
	}
	a5 = m.G5
	if c != a5 {
		goto C
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 20011
	a6 = m.G4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, W+124562, b)
	a = m.M
	i = y
e:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if i == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
D:
	a4 = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	c = a4
	goto q
E:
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
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	f = m.Env.PySet_New(m, w)
	a = m.M
	if f == w {
		goto c
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	aY = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[229])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if T == R {
		goto D
	}
	a0 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	c = a0
	goto q
o:
	if l2 != 1 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	h = v
	goto i
p:
	I = 0
	aT = m.G1
	aU = Fn11625(m, l3, l1+l2<<2, b+72, I, b+80, l2, G, aT+14543, I)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aU < I {
		goto E
	}
	if l2 != 0 {
		h = k
		goto i
	}
	if k != 0 {
		h = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 14543
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 124857
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124398, b+48)
	a = m.M
	goto a
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	goto p
C:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G16
	ba = m.G1
	if X == a9 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[230])))
	bb = m.G35
	if X != bb {
		goto I
	}
H:
	Z = m.Env.PyDict_Size(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa <= 1073741823 {
		goto J
	}
	r = c
	L = Z
	N = 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	if r == 0 {
		i = y
		goto e
	}
	o = r
	ah = L
	ai = N
K:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	d = B
	e = B
u:
	bf = Fn11656(m, o, ah, b+92, b+84, b+88, ai)
	a = m.M
	switch bf + 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if e == an {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+87)))
	if bh&16 == 0 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if aq == 0 {
		goto v
	}
	bj = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, g)
	a = m.M
	n = bj
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n == 0 {
		q = g
		C = p
		goto l
	}
	ar = Fn11645(m, n, p)
	a = m.M
	if ar < 0 {
		q = g
		C = p
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	if ar == au {
		d = g
		e = p
		goto u
	}
	bl = m.Env.PySet_Add(m, f, g)
	a = m.M
	if bl == 0 {
		d = g
		e = p
		goto u
	}
	q = g
	C = p
l:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	s = C
O:
	if s == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	i = o
	goto e
y:
	o = l
	ah = 0
	ai = ac
	goto K
I:
	if Y == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ac = 0
	l = m.Env.PyObject_VectorcallMethod(m, Y, b+72, int32(-2147483647), ac)
	a = m.M
	if l != 0 {
		goto Q
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	i = ad
	goto e
J:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + ab
	r = c
	L = Z
	N = ab
	goto s
f:
	r = z
	L = A
	N = 0
	goto s
P:
	be = m.Env.PyObject_GetIter(m, c)
	a = m.M
	z = be
	A = 0
	goto f
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bc = m.G13
	if ae == bc {
		goto y
	}
	bd = m.G14
	if ae == bd {
		goto y
	}
	J = m.Env.PyObject_GetIter(m, l)
	a = m.M
	K = 0
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		z = J
		A = K
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		z = J
		A = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = J
	A = K
	goto f
L:
	if d == 0 {
		s = e
		goto O
	}
	q = d
	C = e
	goto l
M:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if d == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if e != 0 {
		goto R
	}
	j = f
	goto b
v:
	bk = m.Env.PyObject_GetAttr(m, h, g)
	a = m.M
	n = bk
	goto N
R:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(az <= 1073741823) {
		j = f
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		j = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = f
	goto b
}
