//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p109"
	"unsafe"
)

func Fn402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aZ, b, O, B, C, P, D, Q, E, R, a0, a1, S, a2, T int32
	var a3, U, p, a4, F, a5, q, V, G, H, W, I, X, a6, Y, a7 int32
	var Z, i, a8, aa, ab, a9, ba, bb, f, ac, bc, bd, ad, be, bf, ae int32
	var bg, bh, j, af, ag, ah, bi, ai, bj, J, bk, k, aj, ak, bl, bm int32
	var bn, al, e, bo, r, am, bp, an, bq, K, br, l, ao, ap, bs, bt int32
	var bu, aq, ar, as, at, au, d, bv, bw, L, N, av, aw, ax, ay, g int32
	var n, az, aA, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, c, aK, h int32
	var t, aL, aM, u, aN, aO, v, aP, aQ, aR, w, bx, by, bz, x, aS int32
	var aT, y, aU, aV, z, aW, aX, aY, o int32
	var bA, bB int64
	_, _, _ = a8, bb, bz
	A = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	if l3 == A {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto f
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
		goto p
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 62154
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 26280
	a8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	aa = i + 7019
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	if l2 < 2 {
		goto E
	}
	ab = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, i+98397, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aY = m.G1
	Fn363(m, aY+62146, 12, aY+2861)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 62154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 26280
	bx = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, w+98397, b+32)
	a = m.M
	goto f
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	if bd != 0 {
		goto G
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	ae = 14
	bg = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	j = Fn362(m, bh, b+68, -2147483647)
	a = m.M
	if j == ad {
		c = ae
		goto a
	}
	Fn404(m, j, 0)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		c = ae
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	ah = 14
	if ag == 0 {
		at = j
		au = ah
		goto r
	}
	c = ah
a:
	aK = m.G1
	Fn363(m, aK+62146, c, aK+2861)
	a = m.M
	h = 0
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto j
	}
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		o = h
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		o = h
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = h
	goto d
m:
	switch l2 + -2 {
	case 0:
		G = A
		goto t
	case 1:
		goto H
	default:
		goto B
	}
n:
	a0 = m.G1
	a1 = Fn403(m, l3, l1+l2<<2, b+64, b+80, l2, B, a0+62154)
	a = m.M
	if a1 < 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		p = S
		goto I
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto J
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
J:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	p = U
I:
	if 1 < uint32(l2) {
		f = p
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a4 == 0 {
		aR = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		f = p
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+F<<2)))
	if a5 == 0 {
		aR = F
		goto q
	}
	f = p
	goto b
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto n
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto o
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto p
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if G != 0 {
		f = G
		goto b
	}
	a6 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Y {
		goto P
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = Y + 1
P:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	f = Z
	goto b
H:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	G = q
	goto t
C:
	aa = i + 7679
	goto D
E:
	ab = 2
	goto F
e:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		h = aH
		goto s
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	h = aJ
	goto s
k:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G32
	if bv == bw {
		goto R
	}
	g = 0
	n = d
	az = b + 68
	aA = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	s = Fn362(m, n, az, aA)
	a = m.M
	if g == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if s != 0 {
		goto T
	}
	c = 20
	goto a
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	c = au
	goto a
G:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bj, J, bk)
	a = m.M
	if k == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		e = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	e = k
v:
	bo = m.Env.PyObject_SetItem(m, e, bi, ac)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo < 0 {
		goto V
	}
	if 1073741823 < r {
		goto w
	}
	am = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bp = m.G5
	if f == bp {
		goto e
	}
	an = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	br = *(*int32)(unsafe.Add(a, uint32(K)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bq, K, br)
	a = m.M
	if l == 0 {
		goto W
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		d = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	d = l
	goto k
U:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto x
	}
	bl = m.G8
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, ak, bm)
	a = m.M
	if bn != 0 {
		goto X
	}
	c = 15
	goto a
x:
	al = Fn369(m, J)
	a = m.M
	if al != 0 {
		e = al
		goto v
	}
	c = 15
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
V:
	if r <= 1073741823 {
		goto Y
	}
	c = 15
	goto a
W:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto y
	}
	bs = m.G8
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ap, bt)
	a = m.M
	if bu != 0 {
		goto Z
	}
	c = 20
	goto a
y:
	aq = Fn369(m, K)
	a = m.M
	if aq != 0 {
		d = aq
		goto k
	}
	c = 20
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	ar = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = 15
	if ar != 0 {
		c = as
		goto a
	}
	at = e
	au = as
	goto r
R:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	g = N
	n = L
	az = b + 64
	aA = 2
	goto S
T:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
}
func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aS, b, S, v, T, G, U, H, V, I, W, aT, aU, J, X int32
	var K, Y, L, Z, w, aV, aW, aX, aY, aZ, aa, ab, N, O, a0, P int32
	var Q, n, o, a1, a2, a3, a4, ac, a5, ad, x, p, e, a6, ae, a7 int32
	var a8, f, q, y, j, af, a9, ba, ag, ah, ai, k, c, aj, ak, al int32
	var am, bb, bc, bd, be, bf, an, ao, bg, ap, d, bh, aq, bi, bj, ar int32
	var bk, bl, bm, as, z, at, au, av, aw, ax, ay, az, aA, aB, bn, aC int32
	var g, h, i, aD, aE, r, s, aF, aG, l, A, aH, aI, B, aJ, aK int32
	var t, C, bo, bp, bq, D, aL, aM, E, aN, aO, F, aP, aQ, aR, u int32
	var br, bs int64
	_, _ = aX, bq
	R = 0
	aS = m.G0
	b = aS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == R {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto l
	}
	T = l1 + l2<<2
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 72539
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 26280
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, w+98397, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aR = m.G1
	Fn363(m, aR+72531, 106, aR+2861)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	if aM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 72539
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 26280
	bo = m.G26
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, C+98397, b+32)
	a = m.M
	goto c
A:
	t = o + 2
	goto b
B:
	t = o + 3
	goto b
C:
	t = l2 + O
	goto b
f:
	a5 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ae == 0 {
		goto D
	}
	a7 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	f = a7
E:
	q = 0
	if f == q {
		g = q
		h = q
		i = q
		goto a
	}
	y = 0
	j = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if j == y {
		g = y
		h = y
		i = y
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
F:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ba = m.G16
	if a9 != ba {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		k = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	k = p
o:
	c = m.Env.PyNumber_Add(m, j, k)
	a = m.M
	if c != 0 {
		goto H
	}
	g = 0
	h = k
	i = j
a:
	Fn353(m, f)
	a = m.M
	Fn353(m, i)
	a = m.M
	Fn353(m, h)
	a = m.M
	Fn353(m, g)
	a = m.M
	aD = m.G1
	Fn363(m, aD+72531, 110, aD+2861)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		l = q
		goto i
	}
	r = aE
	s = q
j:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		l = s
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		l = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = s
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		u = l
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		u = l
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		u = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = l
	goto e
p:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		Q = l2
		goto I
	}
	N = b + 80 + l2<<2
	O = 0
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a0 == 0 {
		goto C
	}
	P = O + 1
	if ab^P != 3 {
		N = N + 4
		O = P
		goto J
	}
	Q = l2 + P
I:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + Q<<2
	o = Q
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1 == 0 {
		t = o
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a2 != 0 {
		goto L
	}
	t = o + 1
	goto b
x:
	aY = m.G1
	aZ = Fn403(m, l3, T, b+64, b+80, l2, v, aY+72539)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto p
l:
	if l2 != 3 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	aT = m.G1
	aU = Fn403(m, l3, T, b+64, b+80, l2, v, aT+72539)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto p
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto m
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto n
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a3 == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a4 == 0 {
		goto B
	}
	ac = o + 4
	if ac != 3 {
		n = n + 16
		o = ac
		goto K
	}
	goto f
D:
	a8 = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	f = a8
	goto E
G:
	ah = m.Env.PySequence_Tuple(m, p)
	a = m.M
	if ah != 0 {
		k = ah
		goto o
	}
	ai = 0
	g = ai
	h = ai
	i = j
	goto a
H:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bb = m.G1
	bc = m.G5
	bd = m.G26
	if x != bc {
		goto S
	}
	az = bb + 59359
	aA = 0
	aB = bd
T:
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, bn, az)
	a = m.M
	g = c
	h = aA
	i = 0
	goto a
s:
	aC = 0
	g = c
	h = aC
	i = aC
	goto a
S:
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bf = m.G23
	if be != bf {
		goto U
	}
	an = m.Env.PyDict_Copy(m, x)
	a = m.M
	if an != 0 {
		d = an
		goto t
	}
	goto s
t:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+64))
	if aq == 0 {
		goto V
	}
	bi = m.G1
	bj = m.Env.Py_EnterRecursiveCall(m, bi+12836)
	a = m.M
	if bj == 0 {
		goto W
	}
	g = c
	h = d
	i = 0
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	bg = m.G23
	ap = Fn362(m, bg, b+68, -2147483647)
	a = m.M
	if ap == ao {
		goto s
	}
	d = ap
	goto t
X:
	az = bk + 47128
	aA = d
	aB = bl
	goto T
u:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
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
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto Y
	}
	r = e
	s = z
	goto j
V:
	as = m.Env.PyObject_Call(m, f, c, d)
	a = m.M
	if as != 0 {
		z = as
		goto u
	}
	g = c
	h = d
	i = 0
	goto a
W:
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, f, c, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ar != 0 {
		z = ar
		goto u
	}
	bk = m.G1
	bl = m.G28
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto X
	}
	g = c
	h = d
	i = 0
	goto a
Y:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		r = e
		s = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = e
	s = z
	goto j
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aW, b, d, Q, aX, v, R, D, S, E, T, aY, aZ, F, U int32
	var G, V, w, a0, a1, a2, a3, a4, W, H, I, X, a5, Y, Z, J int32
	var i, j, a6, a7, a8, a9, aa, ba, e, c, ab, o, bb, bc, K, L int32
	var ac, ad, ae, af, ag, p, k, ah, f, ai, aj, ak, al, am, an, l int32
	var ao, ap, aq, bd, N, be, q, ar, as, bf, bg, bh, at, au, av, aw int32
	var ax, ay, az, n, x, bi, O, aA, bj, bk, aB, aC, aD, aE, aF, aG int32
	var bl, r, s, aH, P, aI, h, g, aJ, aK, y, aL, aM, aN, aO, t int32
	var z, bm, bn, bo, A, aP, aQ, B, aR, aS, aT, aU, aV, u int32
	var bp int64
	_, _ = a2, bo
	C = 0
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == C {
		u = C
		goto d
	}
	Q = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bp = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto m
	}
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 42059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 26280
	a0 = m.G26
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+98397, b)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aV = m.G1
	Fn508(m, aV+42055, 722, aV+2099)
	a = m.M
	u = C
d:
	m.G0 = b + 80
	return u
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 42059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 26280
	bm = m.G26
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, z+98397, b+32)
	a = m.M
	goto e
A:
	t = i + 2
	goto a
B:
	t = i + 3
	goto a
g:
	ba = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ba == c {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
D:
	o = m.Env.PyDict_Copy(m, d)
	a = m.M
	if o == 0 {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G32
	if bb == bc {
		goto F
	}
	ag = b + 60
	p = c
	k = 0
	ah = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	f = m.Env.PyObject_VectorcallDict(m, p, ag, ah, o)
	a = m.M
	if k == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if f != 0 {
		goto H
	}
	P = 731
r:
	aI = m.G1
	Fn508(m, aI+42055, P, aI+2099)
	a = m.M
	h = 0
	g = e
b:
	if g == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aN {
		u = h
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		u = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = h
	goto d
s:
	W = (2 - l2) & 3
	if W == 0 {
		J = l2
		goto I
	}
	H = l2
	I = b + 72 + l2<<2
	X = W
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a5 == 0 {
		t = H
		goto a
	}
	Y = H + 1
	Z = X + -1
	if Z != 0 {
		H = Y
		I = I + 4
		X = Z
		goto J
	}
	J = Y
I:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = J
	j = b + 72 + J<<2
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		t = i
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto L
	}
	t = i + 1
	goto a
x:
	a3 = m.G1
	a4 = Fn641(m, l3, R, b+56, d, b+72, l2, v, a3+42059, 1)
	a = m.M
	if a4 < 0 {
		goto e
	}
	goto s
m:
	if l2 != 2 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto g
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aY = m.G1
	aZ = Fn641(m, l3, R, b+56, d, b+72, l2, v, aY+42059, 1)
	a = m.M
	if aZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto n
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto B
	}
	aa = i + 4
	if aa != 2 {
		i = aa
		j = j + 16
		goto K
	}
	goto g
c:
	aH = m.G1
	Fn508(m, aH+42055, r, aH+2099)
	a = m.M
	h = 0
	g = s
	goto b
t:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = aF
	s = bl
	goto c
l:
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	bi = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[11])))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aA {
		aB = O
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aA + 1
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[11])))
	aB = bk
R:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aB
	h = x
	g = e
	goto b
u:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		h = l
		g = e
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		h = l
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = l
	g = e
	goto b
S:
	ax = m.G1
	Fn508(m, ax+42055, 732, ax+2099)
	a = m.M
	goto u
E:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au <= 1073741823 {
		goto T
	}
	r = 731
	s = e
	goto c
C:
	aq = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[12])))
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[13])))
	be = *(*int32)(unsafe.Add(a, uint32(N)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bd, N, be)
	a = m.M
	if q == 0 {
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		n = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
	n = q
	goto l
F:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
V:
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
W:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ag = b + 56
	p = K
	k = L
	ah = 2
	goto G
H:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
X:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	goto u
U:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto w
	}
	bf = m.G8
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, as, bg)
	a = m.M
	if bh != 0 {
		goto Z
	}
	P = 734
	goto r
w:
	at = Fn509(m, N)
	a = m.M
	if at != 0 {
		n = at
		goto l
	}
	P = 734
	goto r
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
T:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	aw = 731
	if av != 0 {
		r = aw
		s = e
		goto c
	}
	aF = aw
	aG = c
	goto t
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(aC <= 1073741823) {
		r = 734
		s = e
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	aE = 734
	if aD != 0 {
		r = aE
		s = e
		goto c
	}
	aF = aE
	aG = n
	goto t
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G11
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G11
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceOr(m, l0, l1)
	a = m.M
	b = R
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	if l2 == 0 {
		goto j
	}
	H = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(H)
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	O = m.G26
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+98797, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G11
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto k
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto m
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
i:
	S = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aO, b, aP, B, C, L, aQ, aR, i, t, aS, aT, aU, u, N int32
	var D, g, v, aV, aW, aX, O, P, E, Q, R, S, T, U, w, x int32
	var aY, V, y, aZ, a0, a1, a2, W, a3, j, X, a4, a5, Y, f, Z int32
	var F, aa, ab, ac, a6, a7, a8, a9, ba, bb, bc, bd, r, n, d, o int32
	var ad, G, ae, af, H, ag, ah, ai, aj, be, c, bf, bg, ak, bh, al int32
	var am, an, bi, ao, ap, bj, bk, aq, bl, ar, as, bm, bn, at, au, bo int32
	var av, bp, aw, bq, ax, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var e, bC, ay, az, aA, aB, aC, aD, p, z, q, I, aE, aF, aG, aH int32
	var aI, J, k, l, aJ, aK, h, A, aL, aM, aN, s int32
	var bD int64
	var bE float64
	_, _, _ = aU, aX, bz
	K = 0
	aO = m.G0
	b = aO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	aP = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	if l3 == K {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 71391
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 99017
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+98397, b+16)
	a = m.M
b:
	aN = m.G1
	Fn849(m, aN+71370, 141, aN+2265)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		s = h
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		s = h
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = h
	goto e
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		h = l
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		h = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto c
h:
	if p == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aI = m.G1
	Fn849(m, aI+71370, I, aI+2265)
	a = m.M
	J = 0
	if z == J {
		h = J
		goto c
	}
	k = z
	l = J
	goto d
x:
	aD = m.G1
	Fn849(m, aD+71370, 144, aD+2265)
	a = m.M
	k = r
	l = 0
	goto d
p:
	h = 0
	goto c
q:
	aC = m.G1
	Fn849(m, aC+71370, 142, aC+2265)
	a = m.M
	goto p
k:
	if x&w != -1 {
		goto r
	}
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto r
	}
	V = m.G1
	Fn849(m, V+71370, 142, V+2265)
	a = m.M
	goto p
y:
	if -1 < g {
		goto z
	}
	E = 3
	Q = base.I32_div_u_s(0-g, E)
	R = Q*E + g
	S = R >> 31
	w = S - Q
	x = S&E + R
	goto k
A:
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
	g = m.Env.PyObject_Size(m, D)
	a = m.M
	switch g + 1 {
	case 0:
		goto q
	case 1:
		w = g
		x = g
		goto k
	default:
		goto y
	}
n:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	D = u
	goto l
o:
	aQ = m.G1
	aR = Fn934(m, l3, l1+l2<<2, b+80, b+88, l2, B, aQ+71391)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aR < 0 {
		goto A
	}
	if l2 != 0 {
		D = i
		goto l
	}
	if i != 0 {
		D = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 71391
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 99017
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+98397, b+48)
	a = m.M
	goto b
v:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto o
z:
	T = 3
	U = base.I32_div_u_s(g, T)
	w = U
	x = g - U*T
	goto k
r:
	y = m.Env.PyLong_FromSsize_t(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	if y == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a0 = m.G11
	if aZ != a0 {
		goto D
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[15])))
	f = y
	Z = a2
E:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F&1 == 0 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	d = f
	o = f
H:
	if x == 0 {
		goto I
	}
	ad = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15])))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= ae {
		c = G
		goto s
	}
	ah = G
	ai = ae
	aj = ad + 883532
J:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = be
s:
	bf = m.G5
	if d == bf {
		goto K
	}
	bg = m.G5
	if c == bg {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ak) {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = bh * (1 - ak&3)
	if al != 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
	e = c
a:
	if e != 0 {
		goto N
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	p = bC
	z = o
	q = c
	I = 144
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n == 0 {
		goto x
	}
	d = n
	o = r
	goto H
O:
	ba = m.G11
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, f, Z)
	a = m.M
	r = f
	n = bd
	goto f
P:
	a7 = m.G12
	if X != a7 {
		goto Q
	}
	bE = *(*float64)(unsafe.Add(a, uint32(j)+8))
	a8 = m.Env.PyFloat_FromDouble(m, base.F64_mul(bE, float64(4)))
	a = m.M
	r = j
	n = a8
	goto f
D:
	W = 0
	a3 = Fn957(m, b+92)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if !(W <= a3) {
		p = j
		z = 0
		q = W
		I = 142
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = m.G11
	a5 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	if X != a4 {
		goto P
	}
	f = j
	Z = Y
	goto E
F:
	if F&-8 != 8 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F&2 != 0 {
		goto R
	}
	ac = ab
S:
	a6 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ac)<<2)
	a = m.M
	r = f
	n = a6
	goto f
R:
	ac = 0 - ab
	goto S
Q:
	a9 = m.Env.PyNumber_Multiply(m, j, Y)
	a = m.M
	r = j
	n = a9
	goto f
I:
	af = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		c = H
		goto s
	}
	ah = H
	ai = ag
	aj = af + 883524
	goto J
K:
	bA = m.G5
	bB = m.Env.PyNumber_Add(m, bA, c)
	a = m.M
	e = bB
	goto a
m:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+48))
	if at == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto g
	}
	bo = m.G43
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if bo != av {
		e = av
		goto a
	}
	bp = m.G43
	aw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aw {
		goto g
	}
	bq = m.G43
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ax
	if ax != 0 {
		goto g
	}
	br = m.G43
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 43
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	bx = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, bw+98797, b)
	a = m.M
	p = d
	z = o
	q = c
	I = 144
	goto h
t:
	bl = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+48))
	if ar == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		goto m
	}
	bm = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	e = bm
	goto a
L:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bk&1 == 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
	e = d
	goto a
M:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(an) {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = bi * (1 - an&3)
	if ao != 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
	e = d
	goto a
T:
	bj = m.Env.PyLong_FromSsize_t(m, ao+al)
	a = m.M
	e = bj
	goto a
N:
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		k = o
		l = e
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		k = o
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = o
	l = e
	goto d
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aQ, b, R, q, S, A, T, B, U, C, V, D, aR, aS, E int32
	var W, F, X, G, Y, r, aT, aU, aV, H, aW, aX, Z, aa, I, J int32
	var aY, K, L, h, i, aZ, a0, a1, a2, ab, j, l, k, g, a3, a4 int32
	var a5, ac, ad, ae, s, N, a6, a7, a8, af, ag, a9, ba, d, ah, ai int32
	var aj, bb, bc, c, ak, O, al, am, an, bd, ao, be, ap, bf, bg, aq int32
	var ar, t, as, e, bh, at, bi, au, bj, bk, av, u, aw, ax, ay, az int32
	var n, aA, bl, P, v, aB, aC, f, aD, aE, aF, aG, aH, aI, o, w int32
	var bm, bn, bo, x, aJ, aK, y, aL, aM, z, aN, aO, aP, p int32
	var bp, bq int64
	_, _ = aV, bo
	Q = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == Q {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto m
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 72963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 26280
	aT = m.G26
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+98397, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aP = m.G1
	Fn1009(m, aP+72787, 911, aP+2354)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 72963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 26280
	bm = m.G26
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, w+98397, b+32)
	a = m.M
	goto b
x:
	o = i + 2
	goto a
y:
	o = i + 3
	goto a
z:
	o = l2 + J
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto A
	}
	a3 = m.G1
	a4 = m.G6
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.Env.PyErr_SetString(m, a5, a3+46945)
	a = m.M
p:
	aC = m.G1
	Fn1009(m, aC+72787, 912, aC+2354)
	a = m.M
	f = 0
f:
	if k == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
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
	if j == 0 {
		p = f
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		p = f
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = f
	goto d
q:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		L = l2
		goto B
	}
	I = b + 80 + l2<<2
	J = 0
C:
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if aY == 0 {
		goto z
	}
	K = J + 1
	if aa^K != 3 {
		I = I + 4
		J = K
		goto C
	}
	L = l2 + K
B:
	if uint32(l2) < 3 {
		goto e
	}
	h = b + 80 + L<<2
	i = L
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aZ == 0 {
		o = i
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a0 != 0 {
		goto E
	}
	o = i + 1
	goto a
u:
	H = 0
	aW = m.G1
	aX = Fn1155(m, l3, S, b+64, H, b+80, l2, q, aW+72963, H)
	a = m.M
	if aX < H {
		goto b
	}
	goto q
m:
	if l2 != 3 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto e
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aR = m.G1
	aS = Fn1155(m, l3, S, b+64, D, b+80, l2, q, aR+72963, D)
	a = m.M
	if aS < D {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto o
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a2 == 0 {
		goto y
	}
	ab = i + 4
	if ab != 3 {
		h = h + 16
		i = ab
		goto D
	}
	goto e
A:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[20])))
	if N != a6 {
		goto M
	}
	af = 24
N:
	ag = *(*int32)(unsafe.Add(a, uint32(s+af)))
	if ag == 0 {
		goto r
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, ad, -2147483646, 0)
	a = m.M
	d = a9
O:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if d == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto l
	}
	O = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		am = O
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto l
	}
	am = al
Q:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		goto p
	}
	bd = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[22])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if ap == 0 {
		goto R
	}
	bf = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, j)
	a = m.M
	aq = bf
S:
	ar = 0
	if ar <= aq {
		goto T
	}
	n = 913
g:
	aA = m.G1
	Fn1009(m, aA+72787, n, aA+2354)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	P = bl
	v = ar
U:
	if 1073741823 < P {
		f = v
		goto f
	}
	aB = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		f = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = v
	goto f
r:
	ba = m.Env.PyObject_VectorcallDict(m, s, ad, int32(-2147483646), int32(0))
	a = m.M
	d = ba
	goto O
M:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if a7&8 == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+28))
	af = a8
	goto N
R:
	bg = m.Env.PyObject_SetAttr(m, c, ao, j)
	a = m.M
	aq = bg
	goto S
T:
	t = 914
	as = 0
	e = m.Env.PyList_New(m, as)
	a = m.M
	if e == as {
		n = t
		goto g
	}
	bh = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[23])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if au == 0 {
		goto V
	}
	bj = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, c, at, e)
	a = m.M
	av = bj
W:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if av < 0 {
		goto X
	}
	if 1073741823 < u {
		goto t
	}
	aw = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax <= 1073741823 {
		goto Y
	}
	f = c
	goto f
V:
	bk = m.Env.PyObject_SetAttr(m, c, at, e)
	a = m.M
	av = bk
	goto W
X:
	if 1073741823 < u {
		n = t
		goto g
	}
	az = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		n = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = t
	goto g
Y:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	P = ay
	v = c
	goto U
}
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aV, b, aW, G, H, R, I, aX, aY, o, y, aZ, a0, a1, z int32
	var S, c, a2, J, T, a3, a4, e, a5, a6, a7, a8, A, a9, ba, bb int32
	var U, V, W, X, Y, Z, B, K, h, bc, bd, be, bf, aa, ab, ac int32
	var ad, r, s, ae, af, ag, bg, L, bh, w, ah, ai, bi, bj, bk, aj int32
	var p, ak, al, am, an, ao, ap, t, f, aq, ar, as, at, N, q, au int32
	var av, aw, ax, bl, bm, bn, bo, bp, bq, br, u, ay, az, aA, bs, aB int32
	var aC, aD, aE, i, bt, bu, bv, bw, aF, aG, aH, aI, aJ, bx, by, aK int32
	var bz, aL, bA, bB, bC, bD, v, aM, aN, g, aO, aP, aQ, C, D, d int32
	var j, k, l, aR, bE, O, P, E, aS, n, F, aT, aU, x int32
	var bF int64
	_, _, _ = a1, bb, bp
	Q = 0
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	aW = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	if l3 == Q {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto b
	}
	if G == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 14103
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 99017
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, A+98397, b+16)
	a = m.M
b:
	Y = m.G1
	Fn1009(m, Y+14076, 2836, Y+2354)
	a = m.M
	x = 0
e:
	m.G0 = b + 96
	return x
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		x = n
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		x = n
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	if aU != 0 {
		x = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = n
	goto e
j:
	if 1073741823 < O {
		n = E
		goto d
	}
	aS = O + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	if aS != 0 {
		n = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = E
	goto d
a:
	Fn975(m, j)
	a = m.M
	Fn975(m, k)
	a = m.M
	aR = m.G1
	Fn1009(m, aR+14076, l, aR+2354)
	a = m.M
	if d != 0 {
		goto F
	}
	n = 0
	goto d
k:
	d = e
	j = 0
	k = K
	l = B
	goto a
f:
	d = e
	j = C
	k = 0
	l = D
	goto a
l:
	if Z != 0 {
		goto G
	}
	g = e
c:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO <= 1073741823 {
		goto H
	}
	n = g
	goto d
I:
	W = 0
	X = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if W <= X {
		Z = X
		goto l
	}
	C = W
	D = 2838
	goto f
J:
	if o == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	a2 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < T {
		e = J
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = T + 1
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[25])))
	e = a4
K:
	a5 = m.G33
	if c == a5 {
		goto m
	}
	a6 = m.G34
	if c == a6 {
		goto m
	}
	a7 = m.G5
	if c != a7 {
		goto I
	}
m:
	a8 = m.G33
	Z = base.B2i32(c == a8)
	goto l
h:
	if l2 != 1 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	c = z
	goto g
i:
	I = 0
	aX = m.G1
	aY = Fn1155(m, l3, l1+l2<<2, b+80, I, b+92, l2, G, aX+14103, I)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aY < I {
		goto J
	}
	if l2 != 0 {
		c = o
		goto g
	}
	if o != 0 {
		c = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 14103
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 99017
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+98397, b+48)
	a = m.M
	goto b
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	goto i
n:
	d = e
	j = aQ
	k = s
	l = B
	goto a
o:
	aQ = 0
	goto n
p:
	d = f
	j = 0
	k = q
	l = N
	goto a
G:
	B = 2838
	K = 0
	h = Fn1176(m, c, -1, 1)
	a = m.M
	if h == K {
		goto k
	}
	bc = m.G33
	if h == bc {
		goto q
	}
	bd = m.G34
	if h == bd {
		goto q
	}
	be = m.G5
	if h != be {
		goto N
	}
q:
	bf = m.G33
	ab = base.B2i32(h == bf)
O:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ab != 0 {
		goto P
	}
	g = e
	goto c
N:
	aa = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aa < 0 {
		C = h
		D = B
		goto f
	}
	ab = aa
	goto O
P:
	r = Fn1176(m, c, -1, 1)
	a = m.M
	if r == 0 {
		goto k
	}
	s = Fn1176(m, r, -1, 1)
	a = m.M
	if s == 0 {
		d = e
		j = r
		k = K
		l = B
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	ag = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[26])))
	L = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[27])))
	bh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bg, L, bh)
	a = m.M
	if w == 0 {
		goto Q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		p = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
	p = w
t:
	ak = m.Env.PySequence_Contains(m, p, s)
	a = m.M
	if ak < 0 {
		aQ = p
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if ak == 1 {
		goto R
	}
	g = e
	goto c
Q:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto S
	}
	bi = m.G8
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ai, bj)
	a = m.M
	if bk == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	aj = Fn1012(m, L)
	a = m.M
	if aj == 0 {
		goto o
	}
	p = aj
	goto t
R:
	ap = 2839
	t = Fn1176(m, c, -1, 1)
	a = m.M
	if t == 0 {
		C = 0
		D = ap
		goto f
	}
	f = Fn1176(m, t, -1, 1)
	a = m.M
	if f == 0 {
		C = t
		D = ap
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	N = 2840
	q = Fn1176(m, c, -1, 1)
	a = m.M
	if q == 0 {
		au = 0
		d = f
		j = au
		k = au
		l = N
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if aw == 0 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax != 0 {
		goto U
	}
T:
	bl = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = m.G1
	bn = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, bm+62991, b)
	a = m.M
	goto p
U:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[28])))
	u = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, q, br)
	a = m.M
	if u == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aA = 0
	bs = Fn1244(m, c, -1, u, 1)
	a = m.M
	if bs < aA {
		d = f
		j = u
		k = aA
		l = N
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	aD = 2842
	aE = 0
	i = Fn1176(m, c, -1, 1)
	a = m.M
	if i == 0 {
		d = f
		j = aE
		k = 0
		l = aD
		goto a
	}
	bt = m.G33
	if i == bt {
		goto A
	}
	bu = m.G34
	if i == bu {
		goto A
	}
	bv = m.G5
	if i != bv {
		goto V
	}
A:
	bw = m.G33
	aH = base.B2i32(i == bw)
W:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if aH != 0 {
		g = f
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G22
	if bx != by {
		goto X
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aK <= bz>>1 {
		goto Y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+aL<<2)))
	v = bB
C:
	if v != 0 {
		goto Z
	}
	d = f
	j = aE
	k = 0
	l = 2843
	goto a
V:
	aF = 0
	aG = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aF <= aG {
		aH = aG
		goto W
	}
	d = f
	j = i
	k = aF
	l = aD
	goto a
X:
	bD = Fn1246(m, c)
	a = m.M
	v = bD
	goto C
Y:
	bC = Fn1245(m, c)
	a = m.M
	v = bC
	goto C
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		g = f
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		g = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = f
	goto c
H:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	O = aP
	P = g
	E = g
	goto j
F:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	O = bE
	P = d
	E = 0
	goto j
}
func Fn3400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a8, b, a9, J, K, Y, ba, bb, p, A, bc, bd, be, B, Z int32
	var q, aa, d, ab, C, bf, bg, bh, ac, ad, ae, bi, bj, af, ag, D int32
	var bk, ah, ai, c, L, j, g, bl, bm, aj, bn, N, ak, O, al, am int32
	var P, Q, an, ao, bo, bp, bq, ap, aq, ar, as, R, h, at, au, av int32
	var br, S, bs, v, aw, ax, bt, bu, bv, ay, i, bw, bx, T, U, az int32
	var aA, aB, aC, w, aD, u, aE, e, aF, aG, aH, aI, aJ, aK, by, bz int32
	var bA, bB, aL, aM, aN, aO, bC, V, aP, bD, bE, E, aQ, aR, f, aS int32
	var F, aT, bF, bG, aU, aV, aW, k, l, r, n, aX, aY, aZ, a0, x int32
	var y, a1, bH, W, G, H, a2, s, t, a3, a4, o, I, a5, a6, a7 int32
	var z int32
	var bI int64
	_, _ = be, bh
	X = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	a9 = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == X {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 44244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 99017
	bf = m.G26
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, C+98397, b)
	a = m.M
a:
	a7 = m.G1
	Fn3282(m, a7+44232, 208, a7+1950)
	a = m.M
	z = 0
c:
	m.G0 = b + 64
	return z
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		z = o
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		z = o
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		z = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = o
	goto c
D:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = m.G22
	if ae == bi {
		goto E
	}
	bj = m.G16
	if ae != bj {
		goto F
	}
E:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		ag = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = af + 1
	ag = 0
G:
	ai = 0
	c = q
	L = ag
H:
	j = ai
	g = 0
n:
	if L != 0 {
		goto I
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bl != bm {
		goto J
	}
	if aj <= j {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bn+j<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if ak < 1073741824 {
		am = ak
		P = N
		goto o
	}
	Q = N
p:
	R = j + 1
	h = Q
K:
	if g == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	av = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[30])))
	S = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[31])))
	bs = *(*int32)(unsafe.Add(a, uint32(S)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, br, S, bs)
	a = m.M
	if v == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		i = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
	i = v
q:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bx = m.G32
	if bw == bx {
		goto M
	}
	w = i
	aD = -2147483647
	u = 0
	aE = b + 60
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	e = Fn3280(m, w, aE, aD)
	a = m.M
	if u == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	aJ = 211
	aK = 0
	if e != 0 {
		goto O
	}
	k = h
	l = aJ
	r = c
	n = aK
e:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if n == 0 {
		x = k
		y = l
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		x = k
		y = l
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	if a0 != 0 {
		x = k
		y = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	x = k
	y = l
f:
	a1 = m.G1
	Fn3282(m, a1+44232, y, a1+1950)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	W = bH
	G = x
	H = 0
P:
	if 1073741823 < W {
		s = G
		t = H
		goto i
	}
	a2 = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		s = G
		t = H
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = G
	t = H
i:
	if s == 0 {
		o = t
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		o = t
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		o = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = t
	goto b
Q:
	if p == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
j:
	aa = 0
	d = m.Env.PyList_New(m, aa)
	a = m.M
	if d != 0 {
		goto D
	}
	ab = m.G1
	Fn3282(m, ab+44232, 209, ab+1950)
	a = m.M
	o = aa
	goto b
l:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	q = B
	goto j
m:
	ba = m.G1
	bb = Fn3370(m, l3, l1+l2<<2, b+56, b+52, l2, J, ba+44244)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb < 0 {
		goto Q
	}
	if l2 != 0 {
		q = p
		goto j
	}
	if p != 0 {
		q = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 44244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 99017
	bc = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, A+98397, b+32)
	a = m.M
	goto a
B:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto m
t:
	k = aU
	l = aV
	r = aW
	n = 0
	goto e
F:
	D = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if D == 0 {
		x = 0
		y = 210
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	if ah != 0 {
		ai = -1
		c = D
		L = ah
		goto H
	}
	aU = 0
	aV = 210
	aW = D
	goto t
u:
	k = h
	l = 211
	r = c
	n = 0
	goto e
v:
	k = f
	l = 213
	r = c
	n = aK
	goto e
d:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar <= 1073741823 {
		goto T
	}
	s = g
	t = d
	goto i
I:
	an = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if an != 0 {
		R = j
		h = an
		goto K
	}
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto d
	}
	bo = m.G37
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = Fn3304(m, ao, bp)
	a = m.M
	if bq != 0 {
		goto U
	}
	aU = g
	aV = 210
	aW = c
	goto t
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
	Q = P
	goto p
J:
	if aj <= j {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		Q = O
		goto p
	}
	am = al
	P = O
	goto o
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
T:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	W = as
	G = g
	H = d
	goto P
L:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto V
	}
	bt = m.G8
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ax, bu)
	a = m.M
	if bv == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ay = Fn3285(m, S)
	a = m.M
	if ay == 0 {
		goto u
	}
	i = ay
	goto q
M:
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
W:
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aA + 1
X:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	w = T
	aD = 2
	u = U
	aE = b + 56
	goto N
O:
	by = m.G33
	if e == by {
		goto y
	}
	bz = m.G34
	if e == bz {
		goto y
	}
	bA = m.G5
	if e != bA {
		goto Y
	}
y:
	bB = m.G33
	aM = base.B2i32(e == bB)
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aM == 0 {
		goto aa
	}
	f = h
k:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS <= F {
		goto A
	}
	if F <= aS>>1 {
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F + 1
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bF+F<<2))) = f
	j = R
	g = f
	goto n
Y:
	aL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aL {
		aM = aL
		goto Z
	}
	k = h
	l = aJ
	r = c
	n = e
	goto e
aa:
	bC = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[32])))
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aP {
		E = V
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aP + 1
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[32])))
	E = bE
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		f = E
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		f = E
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = E
	goto k
A:
	bG = m.Env.PyList_Append(m, d, f)
	a = m.M
	if bG != -1 {
		j = R
		g = f
		goto n
	}
	goto v
	goto v
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, W, aZ, u, X, F, Y, G, Z, a0, a1, H, aa, I, ab int32
	var v, a2, a3, a4, a5, a6, ac, J, K, ad, a7, ae, af, L, k, l int32
	var a8, a9, ba, bb, ag, q, n, g, bc, N, j, bd, ah, O, ai, P int32
	var aj, be, o, c, d, bf, bg, Q, ak, al, bh, bi, w, am, R, an int32
	var p, ao, x, ap, aq, ar, as, at, au, av, bj, bk, bl, S, bm, e int32
	var aw, ax, ay, bn, az, bo, T, aA, aB, U, aC, aD, V, aE, aF, bp int32
	var bq, br, bs, bt, y, z, aG, aH, h, i, A, aI, aJ, B, aK, aL int32
	var aM, aN, r, aO, f, aP, aQ, aR, aS, s, C, bu, bv, bw, D, aT int32
	var aU, E, aV, aW, aX, t int32
	var bx int64
	_, _ = a4, bw
	aY = m.G0
	b = aY - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	W = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	bx = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto o
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 16552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 26280
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+98397, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	aX = m.G1
	Fn3615(m, aX+16529, 47, aX+3112)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 16552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 26280
	bu = m.G26
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+98397, b+32)
	a = m.M
	goto c
B:
	s = k + 2
	goto a
C:
	s = k + 3
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(g)+92))
	N = bc
D:
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	if j == 0 {
		goto E
	}
	bd = m.G5
	if j != bd {
		goto F
	}
E:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto D
	}
	O = 0
	o = O
	c = O
	d = O
G:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	if bg < 0 {
		goto H
	}
	Q = m.G34
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ak < 1073741824 {
		R = Q
		an = ak
		goto p
	}
	p = Q
q:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+92))
	x = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = o
	if x == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		f = p
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		f = p
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = p
b:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if q == 0 {
		t = f
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		t = f
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		t = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	t = f
	goto e
s:
	ac = (2 - l2) & 3
	if ac == 0 {
		L = l2
		goto I
	}
	J = l2
	K = b + 80 + l2<<2
	ad = ac
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a7 == 0 {
		s = J
		goto a
	}
	ae = J + 1
	af = ad + -1
	if af != 0 {
		J = ae
		K = K + 4
		ad = af
		goto J
	}
	L = ae
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = L
	l = b + 80 + L<<2
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a8 == 0 {
		s = k
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a9 != 0 {
		goto L
	}
	s = k + 1
	goto a
y:
	a5 = m.G1
	a6 = Fn3716(m, l3, X, b+64, b+80, l2, u, a5+16552)
	a = m.M
	if a6 < 0 {
		goto c
	}
	goto s
n:
	if l2 != 2 {
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	a0 = m.G1
	a1 = Fn3716(m, l3, X, b+64, b+80, l2, u, a0+16552)
	a = m.M
	if a1 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
z:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
L:
	ba = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if ba == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bb == 0 {
		goto C
	}
	ag = k + 4
	if ag != 2 {
		k = ag
		l = l + 16
		goto K
	}
	goto f
F:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
Q:
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
R:
	be = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	o = j
	c = P
	d = be
	goto G
S:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	bj = m.G26
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn3717(m, g, bk)
	a = m.M
	if bl != 0 {
		goto T
	}
	Fn3718(m, g, c, o, d)
	a = m.M
	h = 51
	i = av
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if i == 0 {
		r = h
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		r = h
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		r = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = h
h:
	aO = m.G1
	Fn3615(m, aO+16529, r, aO+3112)
	a = m.M
	f = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
	p = R
	goto q
H:
	al = m.Env.PyObject_IsSubclass(m, n, q)
	a = m.M
	if al == -1 {
		goto S
	}
	bh = m.G34
	bi = m.G33
	if al != 0 {
		goto U
	}
	w = bh
V:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		p = w
		goto q
	}
	R = w
	an = am
	goto p
U:
	w = bi
	goto V
T:
	S = m.G1
	Fn3615(m, S+16529, 51, S+3112)
	a = m.M
	Fn3714(m, g, b+64, b+92, b+88)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	e = Fn3611(m, bm)
	a = m.M
	if e == 0 {
		goto t
	}
	aw = m.Env.PyObject_IsInstance(m, n, e)
	a = m.M
	if aw == -1 {
		goto t
	}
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
		goto W
	}
	bn = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < az {
		goto X
	}
	bo = m.G34
	*(*int32)(unsafe.Add(a, uint32(bo))) = az + 1
X:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	Fn3718(m, g, c, o, d)
	a = m.M
	bp = m.G34
	f = bp
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3718(m, g, c, o, d)
	a = m.M
	z = 53
	if y == 0 {
		h = z
		i = e
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		h = z
		i = e
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		h = z
		i = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = z
	i = e
	goto g
W:
	bq = m.Env.PyThreadState_Get(m)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3640(m, bq, br, bs, bt)
	a = m.M
	Fn3718(m, g, c, o, d)
	a = m.M
	r = 55
	goto h
}
func Fn3724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aZ, b, a0, C, D, P, a1, a2, h, v, a3, a4, a5, w, Q int32
	var x, R, a6, E, a7, o, S, y, a8, a9, ba, T, U, V, bb, bc int32
	var bd, W, X, d, i, be, Y, bf, bg, bh, Z, bi, bj, bk, bl, p int32
	var q, aa, ab, F, G, ac, ad, g, j, z, A, e, ae, af, ag, ah int32
	var ai, aj, ak, bm, bn, bo, bp, al, am, an, ao, ap, aq, ar, as, bq int32
	var H, br, r, at, au, bs, bt, bu, av, aw, ax, ay, az, aA, aB, f int32
	var aC, bv, I, bw, s, aD, aE, bx, by, bz, aF, l, bA, bB, J, K int32
	var aG, aH, aI, aJ, aK, t, n, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, L, N, c, aW, k, B, aX, aY, u int32
	var bC int64
	_, _ = a5, ba
	O = 0
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	a0 = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == O {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 65419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 99017
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, y+98397, b)
	a = m.M
b:
	X = m.G1
	Fn3615(m, X+65396, 58, X+3112)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		u = k
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		u = k
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		u = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = k
	goto c
a:
	aW = m.G1
	Fn3615(m, aW+65396, c, aW+3112)
	a = m.M
	k = 0
	goto d
e:
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		goto A
	}
	be = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Y {
		goto B
	}
	bf = m.G15
	*(*int32)(unsafe.Add(a, uint32(bf))) = Y + 1
B:
	bg = m.G15
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bg
	bh = m.G17
	Z = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Z {
		goto C
	}
	bi = m.G17
	*(*int32)(unsafe.Add(a, uint32(bi))) = Z + 1
C:
	bj = m.G17
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G32
	if bk == bl {
		goto D
	}
	g = 0
	j = d
	z = b + 68
	A = -2147483646
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	e = Fn3612(m, j, z, A)
	a = m.M
	if g == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ak = 59
	if e == 0 {
		c = ak
		goto a
	}
	bm = m.G33
	if e == bm {
		goto p
	}
	bn = m.G34
	if e == bn {
		goto p
	}
	bo = m.G5
	if e != bo {
		goto E
	}
p:
	bp = m.G33
	am = base.B2i32(e == bp)
F:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if am == 0 {
		goto G
	}
	ap = m.G34
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		k = ap
		goto d
	}
	ar = m.G34
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	k = ar
	goto d
H:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto r
	}
	bb = m.G8
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, V, bc)
	a = m.M
	if bd != 0 {
		goto I
	}
	c = 59
	goto a
J:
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
h:
	R = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[37])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a6, E, a7)
	a = m.M
	if o == 0 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		d = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	d = o
	goto e
l:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = w
	goto h
m:
	a1 = m.G1
	a2 = Fn3716(m, l3, l1+l2<<2, b+64, b+60, l2, C, a1+65419)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 < 0 {
		goto J
	}
	if l2 != 0 {
		x = h
		goto h
	}
	if h != 0 {
		x = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 65419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 99017
	a3 = m.G26
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, v+98397, b+32)
	a = m.M
	goto b
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto m
r:
	W = Fn3618(m, E)
	a = m.M
	if W != 0 {
		d = W
		goto e
	}
	c = 59
	goto a
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
i:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = L
	goto a
j:
	aC = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[37])))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[39])))
	bw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bv, I, bw)
	a = m.M
	if s == 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		l = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	l = s
s:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = m.G32
	if bA == bB {
		goto N
	}
	aK = b + 68
	t = f
	n = 0
	aL = -2147483646
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aM = Fn3612(m, t, aK, aL)
	a = m.M
	if n == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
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
	if aM != 0 {
		k = aM
		goto d
	}
	c = 61
	goto a
A:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az <= 1073741823 {
		goto P
	}
	c = 59
	goto a
D:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
R:
	F = 3
	G = b + 64
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		g = q
		j = p
		z = G
		A = F
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		g = q
		j = p
		z = G
		A = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = q
	j = p
	z = G
	A = F
	goto f
S:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		c = ak
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = 59
	if ax == 0 {
		L = ay
		N = e
		goto i
	}
	c = ay
	goto a
E:
	al = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if al < 0 {
		goto S
	}
	am = al
	goto F
G:
	as = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[37])))
	H = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[38])))
	br = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bq, H, br)
	a = m.M
	if r == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		f = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	f = r
	goto j
T:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto v
	}
	bs = m.G8
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, au, bt)
	a = m.M
	if bu != 0 {
		goto U
	}
	c = 61
	goto a
v:
	av = Fn3618(m, H)
	a = m.M
	if av != 0 {
		f = av
		goto j
	}
	c = 61
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
P:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	aB = 59
	if aA == 0 {
		L = aB
		N = d
		goto i
	}
	c = aB
	goto a
w:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if aT <= 1073741823 {
		goto V
	}
	c = 61
	goto a
M:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto W
	}
	bx = m.G8
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aE, by)
	a = m.M
	if bz == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aF = Fn3618(m, I)
	a = m.M
	if aF == 0 {
		goto w
	}
	l = aF
	goto s
N:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aG + 1
X:
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aH + 1
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aK = b + 64
	t = J
	n = K
	aL = 3
	goto O
V:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = 61
	if aU != 0 {
		c = aV
		goto a
	}
	L = aV
	N = f
	goto i
}
func Fn3893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, bc, b, u, bd, R, e, S, be, bf, bg, bh, T, bi, bj, bk int32
	var U, bl, bm, V, bn, W, X, Y, Z, n, aa, bo, bp, E, F, ab int32
	var ac, bq, z, A, B, G, H, c, ad, ae, x, I, br, C, bs, af int32
	var ag, ah, ai, bt, J, bu, y, aj, ak, bv, bw, bx, al, d, by, am int32
	var K, bz, an, bA, bB, g, ao, bC, bD, ap, bE, bF, bG, bH, bI, L int32
	var N, aq, ar, as, at, v, o, au, av, bJ, bK, bL, p, aw, bM, ax int32
	var ay, az, aA, aB, aC, aD, aE, f, O, aF, aG, aH, bN, bO, bP, bQ int32
	var aI, aJ, aK, bR, aL, bS, aM, bT, aN, bU, bV, aO, aP, aQ, aR, bW int32
	var aS, bX, aT, bY, aU, bZ, b0, aV, h, i, j, k, aW, aX, aY, aZ int32
	var a0, a1, q, r, s, t, D, a2, a3, a4, a5, a6, a7, a8, a9, w int32
	var P, b1, ba, l, bb int32
	_, _, _ = bg, bk, bG
	Q = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bd != 0 {
		bb = Q
		goto w
	}
	if l2 != 0 {
		goto x
	}
	aY = 260
y:
	aZ = aY
	a0 = 0
z:
	a1 = 0
	q = a1
	r = aZ
	s = a0
	t = a1
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	if s == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if t == 0 {
		w = r
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		w = r
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		w = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	w = r
b:
	P = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b1 == P {
		l = P
		goto a
	}
	ba = m.G1
	Fn3895(m)
	a = m.M
	Fn3770(m, ba+34517, w, ba+3699)
	a = m.M
	l = P
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3783(m, l0)
	a = m.M
	bb = l
w:
	m.G0 = b + 64
	return bb
x:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if e == 0 {
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = S + 89567
		be = m.G50
		bf = *(*int32)(unsafe.Add(a, uint32(be)))
		bg = m.Env.PyErr_Format(m, bf, S+9653, b)
		a = m.M
		aZ = 263
		a0 = R
		goto z
	}
	bh = m.G5
	if e == bh {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 22052
		bi = m.G4
		bj = *(*int32)(unsafe.Add(a, uint32(bi)))
		bk = m.Env.PyErr_Format(m, bj, T+98657, b+16)
		a = m.M
		aY = 263
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = m.G23
	bm = m.G1
	if U == bl {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[40])))
	bn = m.G18
	if U != bn {
		goto B
	}
A:
	W = m.Env.PyDict_Size(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		B = e
		G = W
		H = 1
		goto k
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X + Y
	B = e
	G = W
	H = Y
k:
	if B != 0 {
		c = B
		ad = G
		ae = H
		goto l
	}
	w = 263
	goto b
l:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
C:
	I = 0
	br = Fn3894(m, c, ad, b+60, I, b+56, ae)
	a = m.M
	switch br + 1 {
	case 0:
		h = I
		i = 263
		j = x
		k = I
		goto c
	case 1:
		goto D
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bs
	if C == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[41])))
	J = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[42])))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bt, J, bu)
	a = m.M
	if y == ah {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		d = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj + 1
	d = y
m:
	by = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	K = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if an == 0 {
		goto F
	}
	bA = m.T0[an].(func(*base.Module, int32, int32) int32)(m, K, am)
	a = m.M
	g = bA
G:
	ao = 261
	if g != 0 {
		goto H
	}
	h = d
	i = ao
	j = x
	k = 0
c:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		q = h
		r = i
		s = j
		t = k
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		q = h
		r = i
		s = j
		t = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = h
	r = i
	s = j
	t = k
	goto e
n:
	c = n
	ad = 0
	ae = Z
	goto l
B:
	if V == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	Z = 0
	n = m.Env.PyObject_VectorcallMethod(m, V, b+44, int32(-2147483647), Z)
	a = m.M
	if n != 0 {
		goto J
	}
	w = 263
	goto b
d:
	B = z
	G = A
	H = 0
	goto k
I:
	bq = m.Env.PyObject_GetIter(m, e)
	a = m.M
	z = bq
	A = 0
	goto d
J:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bo = m.G16
	if aa == bo {
		goto n
	}
	bp = m.G22
	if aa == bp {
		goto n
	}
	E = m.Env.PyObject_GetIter(m, n)
	a = m.M
	F = 0
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		z = E
		A = F
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		z = E
		A = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = E
	A = F
	goto d
o:
	aV = 0
	h = aV
	i = 260
	j = x
	k = aV
	goto c
K:
	bW = m.G33
	aS = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aS {
		goto L
	}
	bX = m.G33
	*(*int32)(unsafe.Add(a, uint32(bX))) = aS + 1
L:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = m.G33
	if 1073741823 < aT {
		l = bY
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	bZ = m.G33
	if aU != 0 {
		l = bZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b0 = m.G33
	l = b0
	goto a
p:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	if aO == aR {
		goto C
	}
	goto K
D:
	bR = m.G34
	aL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aL {
		goto M
	}
	bS = m.G34
	*(*int32)(unsafe.Add(a, uint32(bS))) = aL + 1
M:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = m.G34
	if 1073741823 < aM {
		l = bT
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	bU = m.G34
	if aN != 0 {
		l = bU
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bV = m.G34
	l = bV
	goto a
E:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto N
	}
	bv = m.G8
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, ak, bw)
	a = m.M
	if bx == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	al = Fn3773(m, J)
	a = m.M
	if al == 0 {
		goto o
	}
	d = al
	goto m
F:
	bB = m.Env.PyObject_GetAttr(m, K, am)
	a = m.M
	g = bB
	goto G
H:
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if bD == 0 {
		ap = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 20079
		bE = m.G9
		bF = *(*int32)(unsafe.Add(a, uint32(bE)))
		bG = m.Env.PyErr_Format(m, bF, ap+59457, b+32)
		a = m.M
		h = d
		i = ao
		j = x
		k = g
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = m.G32
	if bH == bI {
		goto O
	}
	v = d
	o = 0
	au = -2147483647
	av = b + 48
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	bL = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[44])))
	if p != 0 {
		goto Q
	}
	aF = v
	aG = o
	aH = g
R:
	h = aF
	i = 260
	j = aG
	k = aH
	goto c
O:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
S:
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
T:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	v = L
	o = N
	au = 2
	av = b + 44
	goto P
U:
	bN = m.G33
	if f == bN {
		goto s
	}
	bO = m.G34
	if f == bO {
		goto s
	}
	bP = m.G5
	if f != bP {
		goto V
	}
s:
	bQ = m.G33
	aO = base.B2i32(f == bQ)
	goto p
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aw + 1
W:
	bM = m.Env.PyObject_Vectorcall(m, v, av, au, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	if o == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f != 0 {
		goto U
	}
	O = 0
	aF = O
	aG = O
	aH = O
	goto R
V:
	aI = 0
	aJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aI <= aJ {
		aO = aJ
		goto p
	}
	aK = 0
	h = aK
	i = 260
	j = aK
	k = aI
	goto c
}
func Fn5308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, C, aV, D, E, P, F, Q, aW, aX, R, aY, S, aZ, T int32
	var k, U, a0, V, a1, W, l, a2, G, a3, H, X, I, Y, a4, n int32
	var a5, Z, a6, J, o, a7, a8, a9, p, i, e, ba, bb, bc, q, aa int32
	var bd, ab, ac, r, K, be, bf, bg, ad, ae, bh, bi, c, af, ag, g int32
	var L, ah, N, bj, f, ai, bk, bl, s, aj, ak, al, am, an, ao, ap int32
	var aq, bm, ar, bn, as, bo, bp, at, au, av, aw, O, ax, ay, az, d int32
	var aA, h, t, aB, aC, u, aD, aE, v, aF, aG, w, aH, aI, aJ, x int32
	var bq, br, bs, y, aK, aL, z, aM, aN, A, aO, aP, B, aQ, aR, aS int32
	var j int32
	var aT, bt, bu int64
	_, _ = a9, bs
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	C = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bt = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	a7 = m.G26
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, o+98397, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aS = m.G1
	Fn5253(m, aS+75184, 213, aS+1630)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 26280
	bq = m.G26
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, x+98397, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto z
	}
	ba = m.G1
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+46945)
	a = m.M
	d = 220
a:
	aA = m.G1
	Fn5253(m, aA+75184, d, aA+1630)
	a = m.M
	h = 0
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = h
	goto c
l:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	a4 = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(a4)))
	if n < 1073741824 {
		goto C
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
q:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	p = J
	i = J
	goto d
m:
	aW = m.G1
	aX = Fn5293(m, l3, l1+l2<<2, b+64, b+96, l2, D, aW+77850)
	a = m.M
	if aX < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		k = R
		goto D
	}
	aY = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < S {
		goto E
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S + 1
E:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	k = T
D:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		l = U
		goto F
	}
	a0 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < V {
		goto G
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = V + 1
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	l = W
F:
	if 1 < uint32(l2) {
		p = l
		i = k
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a2 == 0 {
		aJ = l2
		goto o
	}
	G = l2 + 1
	if G == 2 {
		p = l
		i = k
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if a3 == 0 {
		aJ = G
		goto o
	}
	p = l
	i = k
	goto d
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto n
C:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if n == 1073741823 {
		goto q
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = n + 2
	goto q
z:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
J:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = b + 68
	ac = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	if K != be {
		goto K
	}
	ad = 24
L:
	ae = *(*int32)(unsafe.Add(a, uint32(r+ad)))
	if ae == 0 {
		goto r
	}
	bh = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, ab, -2147483646, 0)
	a = m.M
	c = bh
M:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	g = 220
	if c == 0 {
		d = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		N = L
		goto N
	}
	ah = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	N = ah
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bj = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[50])))
	if f == 0 {
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
P:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[51])))
	s = m.Env.PyObject_VectorcallMethod(m, bl, b+64, int32(-2147483646), f)
	a = m.M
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
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if s == 0 {
		d = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[52])))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if as == 0 {
		goto Q
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, q, ar, i)
	a = m.M
	at = bo
R:
	if 0 <= at {
		goto S
	}
	d = 221
	goto a
r:
	bi = m.Env.PyObject_VectorcallDict(m, r, ab, int32(-2147483646), int32(0))
	a = m.M
	c = bi
	goto M
K:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ad = bg
	goto L
O:
	if 1073741823 < N {
		d = g
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		ay = O
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = g
		goto a
	}
	ay = ax
T:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = g
	goto a
Q:
	bp = m.Env.PyObject_SetAttr(m, q, ar, i)
	a = m.M
	at = bp
	goto R
S:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		h = au
		goto p
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	h = aw
	goto p
}
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, C, aV, D, E, P, F, Q, aW, aX, R, aY, S, aZ, T int32
	var k, U, a0, V, a1, W, l, a2, G, a3, H, X, I, Y, a4, n int32
	var a5, Z, a6, J, o, a7, a8, a9, p, i, e, ba, bb, bc, q, aa int32
	var bd, ab, ac, r, K, be, bf, bg, ad, ae, bh, bi, c, af, ag, g int32
	var L, ah, N, bj, f, ai, bk, bl, s, aj, ak, al, am, an, ao, ap int32
	var aq, bm, ar, bn, as, bo, bp, at, au, av, aw, O, ax, ay, az, d int32
	var aA, h, t, aB, aC, u, aD, aE, v, aF, aG, w, aH, aI, aJ, x int32
	var bq, br, bs, y, aK, aL, z, aM, aN, A, aO, aP, B, aQ, aR, aS int32
	var j int32
	var aT, bt, bu int64
	_, _ = a9, bs
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	C = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bt = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	a7 = m.G26
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, o+98397, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aS = m.G1
	Fn5253(m, aS+75235, 235, aS+1630)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 26280
	bq = m.G26
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, x+98397, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto z
	}
	ba = m.G1
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+46945)
	a = m.M
	d = 242
a:
	aA = m.G1
	Fn5253(m, aA+75235, d, aA+1630)
	a = m.M
	h = 0
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = h
	goto c
l:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	a4 = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(a4)))
	if n < 1073741824 {
		goto C
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
q:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	p = J
	i = J
	goto d
m:
	aW = m.G1
	aX = Fn5293(m, l3, l1+l2<<2, b+64, b+96, l2, D, aW+77850)
	a = m.M
	if aX < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		k = R
		goto D
	}
	aY = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < S {
		goto E
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S + 1
E:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	k = T
D:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		l = U
		goto F
	}
	a0 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < V {
		goto G
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = V + 1
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	l = W
F:
	if 1 < uint32(l2) {
		p = l
		i = k
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a2 == 0 {
		aJ = l2
		goto o
	}
	G = l2 + 1
	if G == 2 {
		p = l
		i = k
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if a3 == 0 {
		aJ = G
		goto o
	}
	p = l
	i = k
	goto d
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto n
C:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if n == 1073741823 {
		goto q
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = n + 2
	goto q
z:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
J:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = b + 68
	ac = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	if K != be {
		goto K
	}
	ad = 24
L:
	ae = *(*int32)(unsafe.Add(a, uint32(r+ad)))
	if ae == 0 {
		goto r
	}
	bh = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, ab, -2147483646, 0)
	a = m.M
	c = bh
M:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	g = 242
	if c == 0 {
		d = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		N = L
		goto N
	}
	ah = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	N = ah
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bj = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[50])))
	if f == 0 {
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
P:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[51])))
	s = m.Env.PyObject_VectorcallMethod(m, bl, b+64, int32(-2147483646), f)
	a = m.M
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
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if s == 0 {
		d = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[52])))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if as == 0 {
		goto Q
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, q, ar, i)
	a = m.M
	at = bo
R:
	if 0 <= at {
		goto S
	}
	d = 243
	goto a
r:
	bi = m.Env.PyObject_VectorcallDict(m, r, ab, int32(-2147483646), int32(0))
	a = m.M
	c = bi
	goto M
K:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ad = bg
	goto L
O:
	if 1073741823 < N {
		d = g
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		ay = O
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = g
		goto a
	}
	ay = ax
T:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = g
	goto a
Q:
	bp = m.Env.PyObject_SetAttr(m, q, ar, i)
	a = m.M
	at = bp
	goto R
S:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		h = au
		goto p
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	h = aw
	goto p
}
func Fn5796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a0, b, a1, E, F, Q, a2, a3, h, A, a4, a5, a6, B, R int32
	var o, a7, S, a8, T, a9, C, ba, bb, bc, U, V, bd, d, W, be int32
	var G, bf, r, X, Y, bg, bh, bi, Z, e, bj, aa, bk, ab, bl, bm int32
	var i, ac, ad, ae, af, ag, ah, ai, aj, bn, H, bo, s, ak, al, bp int32
	var bq, br, am, an, ao, ap, c, aq, bs, I, bt, t, ar, as, bu, bv int32
	var bw, at, f, bx, au, by, av, bz, bA, p, aw, ax, bB, bC, J, K int32
	var ay, az, aA, aB, u, q, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, L, N, aN, aO, aP, O, v, w, x, y, aQ, aR, j, k, l int32
	var aS, aT, aU, aV, g, aW, n, D, aX, aY, aZ, z int32
	var bD int64
	_, _ = a6, bc
	P = 0
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	a1 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == P {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 49744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 99017
	ba = m.G26
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, C+98397, b)
	a = m.M
b:
	aZ = m.G1
	Fn5664(m, aZ+49722, 535, aZ+1996)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
k:
	if d != 0 {
		goto D
	}
	g = 538
a:
	aW = m.G1
	Fn5664(m, aW+49722, g, aW+1996)
	a = m.M
	n = 0
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		z = n
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		z = n
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		z = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	z = n
	goto c
E:
	bd = m.Env.PyObject_GetAttr(m, o, S)
	a = m.M
	d = bd
	goto k
F:
	if h == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	a7 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[54])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if T == 0 {
		goto E
	}
	a9 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, o, S)
	a = m.M
	d = a9
	goto k
i:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	o = B
	goto e
j:
	a2 = m.G1
	a3 = Fn5760(m, l3, l1+l2<<2, b+64, b+60, l2, E, a2+49744)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 < 0 {
		goto F
	}
	if l2 != 0 {
		o = h
		goto e
	}
	if h != 0 {
		o = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 49744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 99017
	a4 = m.G26
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, A+98397, b+32)
	a = m.M
	goto b
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto j
D:
	W = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[55])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[56])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, be, G, bf)
	a = m.M
	if r == 0 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		e = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
	e = r
l:
	bj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[57])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ab == 0 {
		goto J
	}
	bl = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, e, aa)
	a = m.M
	i = bl
K:
	if i != 0 {
		goto L
	}
	L = 0
	N = e
M:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aP = 538
	O = 0
	if N == O {
		j = aP
		k = L
		l = O
		goto f
	}
	v = aP
	w = L
	x = N
	y = O
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		j = v
		k = w
		l = y
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		j = v
		k = w
		l = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = v
	k = w
	l = y
f:
	if k == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if l == 0 {
		g = j
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		g = j
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		g = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = j
	goto a
o:
	L = aM
	N = 0
	goto M
p:
	aM = 0
	goto o
I:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto N
	}
	bg = m.G8
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, Y, bh)
	a = m.M
	if bi == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn5667(m, G)
	a = m.M
	if Z == 0 {
		goto p
	}
	e = Z
	goto l
J:
	bm = m.Env.PyObject_GetAttr(m, e, aa)
	a = m.M
	i = bm
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ae = m.Env.PyObject_IsInstance(m, d, i)
	a = m.M
	if ae == -1 {
		aM = i
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if ae == 0 {
		goto O
	}
	aj = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[55])))
	H = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[58])))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bn, H, bo)
	a = m.M
	if s == 0 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		c = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	c = s
t:
	aq = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[55])))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[56])))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bs, I, bt)
	a = m.M
	if t == 0 {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		f = t
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	f = t
u:
	bx = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[59])))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if av == 0 {
		goto R
	}
	bz = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	p = bz
S:
	if p != 0 {
		goto T
	}
	v = 539
	w = 0
	x = c
	y = f
	goto n
O:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		n = an
		goto d
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	n = ap
	goto d
P:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto v
	}
	bp = m.G8
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, al, bq)
	a = m.M
	if br != 0 {
		goto U
	}
	g = 539
	goto a
v:
	am = Fn5667(m, H)
	a = m.M
	if am != 0 {
		c = am
		goto t
	}
	g = 539
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
w:
	aL = 0
	v = 539
	w = aL
	x = c
	y = aL
	goto n
Q:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto V
	}
	bu = m.G8
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, as, bv)
	a = m.M
	if bw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	at = Fn5667(m, I)
	a = m.M
	if at == 0 {
		goto w
	}
	f = at
	goto u
R:
	bA = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	p = bA
	goto S
T:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G32
	if bB == bC {
		goto W
	}
	u = c
	q = 0
	aC = b + 68
	aD = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aE = Fn5662(m, u, aC, aD)
	a = m.M
	if q == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto y
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if aE != 0 {
		n = aE
		goto d
	}
	g = 539
	goto a
W:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
Z:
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
	u = J
	q = K
	aC = b + 64
	aD = 3
	goto X
}
func Fn5891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, B, a5, C, D, T, a6, a7, h, a8, U, a9, V, E, W int32
	var ba, X, bb, Y, F, Z, bc, aa, bd, ab, G, ac, be, ad, bf, ae int32
	var H, af, I, ag, ah, J, p, bg, ai, bh, bi, bj, q, bk, aj, bl int32
	var K, bm, i, bn, ak, al, bo, bp, bq, am, an, r, ao, ap, s, aq int32
	var ar, t, as, at, au, L, N, O, P, av, br, Q, bs, j, aw, ax int32
	var bt, bu, bv, ay, d, bw, az, bx, aA, by, bz, f, u, aB, bA, bB int32
	var k, l, aC, aD, R, S, aE, aF, c, e, v, w, bC, g, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, n, x, aV int32
	var aW, y, aX, aY, z, aZ, a0, A, a1, a2, o int32
	var a3, bD, bE int64
	_ = bq
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bD = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bE
	if l3 == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C <= -1 {
		goto b
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 24957
	bn = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	if -1 < l2 {
		goto z
	}
	ak = i + 7679
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if -1 < l2 {
		goto B
	}
	al = i + 26280
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bo = m.G26
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, i+98397, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	au = m.G1
	Fn5825(m, au+24933, 2391, au+1659)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
g:
	av = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[63])))
	Q = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[64])))
	bs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, br, Q, bs)
	a = m.M
	if j == 0 {
		goto D
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		d = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aw + 1
	d = j
q:
	bw = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[65])))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aA == 0 {
		goto E
	}
	by = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	f = by
F:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto G
	}
	if 1073741823 < u {
		goto r
	}
	aB = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = m.G32
	if bA == bB {
		goto H
	}
	c = 0
	e = f
	v = b + 48 | 4
	w = -2147483648
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	bC = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[66])))
	if g == 0 {
		goto I
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
J:
	aH = m.Env.PyObject_Vectorcall(m, e, v, w, g)
	a = m.M
	if c == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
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
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if aH == 0 {
		goto a
	}
	n = aH
K:
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == 0 {
		o = n
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		o = n
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = n
	goto c
L:
	if h == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
o:
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		goto y
	}
p:
	a6 = m.G1
	a7 = Fn5880(m, l3, l1+l2<<2, b+48, b+32, l2, C, a6+24957)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a7 < 0 {
		goto L
	}
	if h != 0 {
		E = h
		goto O
	}
	a8 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < U {
		goto P
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = U + 1
P:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	E = V
O:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W != 0 {
		F = W
		goto Q
	}
	ba = m.G33
	X = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < X {
		goto R
	}
	bb = m.G33
	*(*int32)(unsafe.Add(a, uint32(bb))) = X + 1
R:
	Y = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	F = Y
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z != 0 {
		G = Z
		goto S
	}
	bc = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < aa {
		goto T
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = aa + 1
T:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	G = ab
S:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ac != 0 {
		L = E
		N = ac
		O = F
		P = G
		goto g
	}
	be = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ad {
		goto U
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad + 1
U:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	L = E
	N = ae
	O = F
	P = G
	goto g
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	bg = m.G33
	ai = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ai {
		goto W
	}
	bh = m.G33
	*(*int32)(unsafe.Add(a, uint32(bh))) = ai + 1
W:
	bi = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	bj = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	if q < 1073741824 {
		goto X
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
u:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	bm = m.G33
	L = p
	N = K
	O = bm
	P = K
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
	p = J
	goto m
M:
	I = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		p = I
		goto m
	}
	ah = ag
	J = I
	goto v
N:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if af < 1073741824 {
		ah = af
		J = H
		goto v
	}
	p = H
	goto m
X:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	if q == 1073741823 {
		goto u
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = q + 2
	goto u
z:
	ak = i + 7019
	goto A
B:
	al = i + 99017
	goto C
a:
	aU = m.G1
	Fn5825(m, aU+24933, 2514, aU+1659)
	a = m.M
	n = 0
	goto K
D:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto Y
	}
	bt = m.G8
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ax, bu)
	a = m.M
	if bv == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	ay = Fn5832(m, Q)
	a = m.M
	if ay == 0 {
		goto a
	}
	d = ay
	goto q
E:
	bz = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	f = bz
	goto F
w:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto a
G:
	if 1073741823 < u {
		goto a
	}
	aS = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto a
	}
	aT = d
	goto w
H:
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
aa:
	R = 1
	S = b + 48
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		c = l
		e = k
		v = S
		w = R
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		c = l
		e = k
		v = S
		w = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = l
	e = k
	v = S
	w = R
	goto h
I:
	if c == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR == 0 {
		aT = e
		goto w
	}
	goto a
	goto a
}
func Fn5938(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, x, y, a4, z, A, c, B, C, a5, D, E, d, F, G, a6 int32
	var H, I, e, J, K, a7, L, N, f, O, P, a8, Q, R, g, S int32
	var T, a9, U, V, h, W, X, ba, Y, Z, i, aa, ab, bb, ac, ad int32
	var j, ae, af, bc, ag, ah, k, ai, aj, bd, ak, al, l, am, an, be int32
	var ao, ap, n, aq, ar, bf, as, at, o, au, av, bg, aw, ax, p, ay int32
	var az, bh, aA, aB, q, aC, aD, bi, aE, aF, r, aG, aH, bj, aI, aJ int32
	var s, aK, aL, bk, aM, aN, t, aO, aP, bl, aQ, aR, u, aS, aT, bm int32
	var aU, aV, v, aW, aX, bn, aY, aZ, w, a0, a1, bo, a2, a3 int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
	} else {
		a4 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a4))) = y + 1
	}
	if b == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
	} else {
		a5 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a5))) = C + 1
	}
	if c == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
	} else {
		a6 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a6))) = G + 1
	}
	if d == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = I
			if I != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
	} else {
		a7 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a7))) = K + 1
	}
	if e == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = N
			if N != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		a8 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a8))) = P + 1
	}
	if f == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		a9 = m.G5
		*(*int32)(unsafe.Add(a, uint32(a9))) = T + 1
	}
	if g == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		ba = m.G5
		*(*int32)(unsafe.Add(a, uint32(ba))) = X + 1
	}
	if h == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		bb = m.G5
		*(*int32)(unsafe.Add(a, uint32(bb))) = ab + 1
	}
	if i == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		bc = m.G5
		*(*int32)(unsafe.Add(a, uint32(bc))) = af + 1
	}
	if j == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		bd = m.G5
		*(*int32)(unsafe.Add(a, uint32(bd))) = aj + 1
	}
	if k == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		be = m.G5
		*(*int32)(unsafe.Add(a, uint32(be))) = an + 1
	}
	if l == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
	} else {
		bf = m.G5
		*(*int32)(unsafe.Add(a, uint32(bf))) = ar + 1
	}
	if n == 0 {
	} else {
		as = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < as {
		} else {
			at = as + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = at
			if at != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = au
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
	} else {
		bg = m.G5
		*(*int32)(unsafe.Add(a, uint32(bg))) = av + 1
	}
	if o == 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aw {
		} else {
			ax = aw + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ax
			if ax != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
	} else {
		bh = m.G5
		*(*int32)(unsafe.Add(a, uint32(bh))) = az + 1
	}
	if p == 0 {
	} else {
		aA = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aA {
		} else {
			aB = aA + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aB
			if aB != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
	} else {
		bi = m.G5
		*(*int32)(unsafe.Add(a, uint32(bi))) = aD + 1
	}
	if q == 0 {
	} else {
		aE = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aE {
		} else {
			aF = aE + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aF
			if aF != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
	} else {
		bj = m.G5
		*(*int32)(unsafe.Add(a, uint32(bj))) = aH + 1
	}
	if r == 0 {
	} else {
		aI = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aI {
		} else {
			aJ = aI + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aJ
			if aJ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
	} else {
		bk = m.G5
		*(*int32)(unsafe.Add(a, uint32(bk))) = aL + 1
	}
	if s == 0 {
	} else {
		aM = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < aM {
		} else {
			aN = aM + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = aN
			if aN != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
	} else {
		bl = m.G5
		*(*int32)(unsafe.Add(a, uint32(bl))) = aP + 1
	}
	if t == 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < aQ {
		} else {
			aR = aQ + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = aR
			if aR != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
	} else {
		bm = m.G5
		*(*int32)(unsafe.Add(a, uint32(bm))) = aT + 1
	}
	if u == 0 {
	} else {
		aU = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < aU {
		} else {
			aV = aU + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = aV
			if aV != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
	} else {
		bn = m.G5
		*(*int32)(unsafe.Add(a, uint32(bn))) = aX + 1
	}
	if v == 0 {
	} else {
		aY = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < aY {
		} else {
			aZ = aY + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = aZ
			if aZ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
	} else {
		bo = m.G5
		*(*int32)(unsafe.Add(a, uint32(bo))) = a1 + 1
	}
	if w == 0 {
	} else {
		a2 = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < a2 {
		} else {
			a3 = a2 + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = a3
			if a3 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a5, b, S, T, d, G, a6, H, I, U, V, W, a7, a8, X int32
	var a9, Y, ba, Z, q, aa, bb, ab, bc, ac, r, ad, bd, ae, be, af int32
	var s, ag, J, K, ah, bf, ai, aj, L, g, h, bg, bh, bi, bj, ak int32
	var N, al, bk, am, bl, bm, bn, t, bo, an, bp, O, bq, i, j, k int32
	var ao, u, P, ap, br, aq, ar, e, bs, v, bt, bu, bv, bw, as, at int32
	var au, av, c, aw, ax, ay, az, aA, bx, l, by, bz, bA, bB, bC, w int32
	var aB, aC, n, aD, aE, aF, aG, aH, aI, f, x, aJ, aK, y, aL, aM int32
	var z, aN, aO, A, aP, aQ, aR, aS, o, B, bD, bE, bF, C, aT, aU int32
	var D, aV, aW, E, aX, aY, F, aZ, a0, a1, a2, a3, p int32
	var a4, bG, bH, Q int64
	_, _, _ = bs, bv, bF
	R = 0
	a5 = m.G0
	b = a5 - 112
	m.G0 = b
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	S = 1
	if S < l2 {
		goto u
	}
	T = S
v:
	d = m.Env.PyTuple_FromArray(m, l1+4, T+-1)
	a = m.M
	if d == 0 {
		p = R
		goto b
	}
	G = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	bG = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto o
	}
	if H == 0 {
		goto n
	}
	if l2 == 0 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
w:
	V = 1
	if l2 < V {
		goto y
	}
	W = V
z:
	a7 = m.G1
	a8 = Fn7424(m, l3, l1+l2<<2, b+64, b+96, W, H, a7+70721)
	a = m.M
	if a8 < 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X != 0 {
		q = X
		goto A
	}
	a9 = m.G34
	Y = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Y {
		goto B
	}
	ba = m.G34
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y + 1
B:
	Z = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	q = Z
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aa != 0 {
		r = aa
		goto C
	}
	bb = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ab {
		goto D
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ab + 1
D:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	r = ac
C:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad != 0 {
		s = ad
		goto E
	}
	bd = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ae {
		goto F
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ae + 1
F:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	s = af
E:
	if 0 < l2 {
		i = s
		j = q
		k = r
		goto c
	}
	ag = (1 - l2) & 3
	if ag == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 96 + l2<<2
	ah = ag
H:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if bf == 0 {
		o = J
		goto d
	}
	ai = J + 1
	aj = ah + -1
	if aj != 0 {
		J = ai
		K = K + 4
		ah = aj
		goto H
	}
	L = ai
G:
	if uint32(l2+2) < 3 {
		i = s
		j = q
		k = r
		goto c
	}
	g = L
	h = b + 96 + L<<2
I:
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if bg == 0 {
		o = g
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bh != 0 {
		goto J
	}
	o = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 70721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 99017
	bD = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, B+98397, b+32)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a1 {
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
	Fn7271(m, a3+70692, 90, a3+1091)
	a = m.M
	p = R
b:
	m.G0 = b + 112
	return p
u:
	T = l2
	goto v
K:
	o = g + 2
	goto d
L:
	o = g + 3
	goto d
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aR {
		p = f
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		p = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = f
	goto b
q:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	f = aI
	goto a
m:
	aD = m.G1
	Fn7271(m, aD+70692, 90, aD+1091)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		f = 0
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	aG = 0
	if aF != 0 {
		f = aG
		goto a
	}
	aH = n
	aI = aG
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
Q:
	bx = m.G2
	l = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	w = Fn7447(m, by, bx+3932, bz, c, bA, bB, bC)
	a = m.M
	if w == 0 {
		n = c
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		f = w
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aH = c
		aI = w
		goto q
	}
	f = w
	goto a
s:
	bw = *(*int32)(unsafe.Add(a, uint32(u)+152))
	as = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if as != 0 {
		c = as
		goto r
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		n = at
		goto m
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	n = av
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 70721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 99017
	bt = m.G26
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, v+98397, b)
	a = m.M
	goto e
c:
	ao = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[75])))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[76])))
	if ap < 1 {
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if br != 28 {
		goto s
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[76]))) = ar
	e = *(*int32)(unsafe.Add(a, uint32(aq+938804+ar<<2)+1904))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	bs = m.Env.PyObject_Init(m, e, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto r
n:
	if l2 < 1 {
		goto R
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	bk = m.G34
	am = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < am {
		goto T
	}
	bl = m.G34
	*(*int32)(unsafe.Add(a, uint32(bl))) = am + 1
T:
	bm = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	if t < 1073741824 {
		goto U
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
t:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	bq = m.G34
	i = O
	j = bq
	k = O
	goto c
y:
	W = l2
	goto z
J:
	bi = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bi == 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bj == 0 {
		goto L
	}
	ak = g + 4
	if ak != 1 {
		g = ak
		h = h + 16
		goto I
	}
	i = s
	j = q
	k = r
	goto c
U:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	if t == 1073741823 {
		goto t
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = t + 2
	goto t
}
func Fn7625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bs, t, bt, ab, C, ac, b, c, ad, bu, bv, bw, ae, af, ag, H int32
	var ah, bx, by, I, ai, D, aj, ak, bz, al, J, bA, am, bB, bC, h int32
	var K, u, bD, an, bE, ao, bF, bG, ap, bH, bI, bJ, bK, aq, ar, r int32
	var as, at, bL, au, bM, av, bN, bO, l, aw, ax, bP, ay, bQ, az, bR int32
	var bS, aA, bT, bU, bV, bW, aB, aC, s, aD, aE, bX, L, bY, N, aF int32
	var aG, E, aH, aI, i, j, k, aJ, aK, aL, aM, aN, aO, aP, aQ, v int32
	var bZ, y, O, b0, d, b1, e, b2, b3, b4, b5, aR, b6, aS, P, aT int32
	var Q, R, aU, aV, S, aW, b7, z, aX, T, U, aY, b8, aZ, V, w int32
	var b9, ca, cb, F, W, a0, X, a1, cc, a2, Y, a3, cd, a4, A, Z int32
	var ce, aa, cf, n, a5, a6, cg, a7, f, a8, g, a9, ba, bb, bc, B int32
	var bd, be, bf, bg, o, p, q, bh, bi, bj, bk, bl, bm, bn, ch, ci int32
	var x, cj, ck, bo, bp, bq, G, br int32
	_ = bw
	bs = m.G0
	t = bs - 32
	m.G0 = t
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bt != 0 {
		br = 0
		goto D
	}
	ab = 163
	if l2 == 0 {
		v = ab
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = 0
	b = m.Env.PyList_New(m, ac)
	a = m.M
	if b == ac {
		v = ab
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if c != 0 {
		goto E
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ad + 89567
	bu = m.G50
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, ad+9653, t+16)
	a = m.M
	ae = 0
	i = 164
	j = ae
	k = ae
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if c == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		v = i
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		v = i
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		v = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = i
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bZ == 0 {
		goto F
	}
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if O != 0 {
		goto G
	}
	d = 0
H:
	b1 = m.G37
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	if d == e {
		n = O
		goto I
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	if -1 < b3 {
		goto k
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if b4&64 == 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if -1 < aR {
		goto t
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if b6&64 == 0 {
		goto t
	}
	aS = 1
	if d == e {
		z = aS
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if P == 0 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if 1 <= aT {
		goto K
	}
	aX = 0
L:
	aa = aX
u:
	if aa == 0 {
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)+88))
	n = cf
I:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = a5
	if n != 0 {
		goto M
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	o = a7
	p = cg
	q = a5
d:
	if p == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn + 43988
	ch = m.G6
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	x = m.Env.PyObject_CallFunction(m, ci, bn+26280, t)
	a = m.M
	if x != 0 {
		goto N
	}
	Fn7510(m, n)
	a = m.M
g:
	bq = m.G1
	Fn7522(m, bq+34517, v, bq+2806)
	a = m.M
F:
	G = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7532(m, l0)
	a = m.M
	br = G
D:
	m.G0 = t + 32
	return br
E:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
O:
	ag = -1
	H = 0
P:
	ah = ag + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx <= ah {
		goto Q
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(by+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
R:
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = I
	if D == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[77])))
	J = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if am == 0 {
		goto S
	}
	bB = m.T0[am].(func(*base.Module, int32, int32) int32)(m, J, al)
	a = m.M
	h = bB
T:
	K = 0
	u = 163
	if h != 0 {
		goto U
	}
	i = u
	j = 0
	k = K
	goto a
q:
	i = u
	j = 0
	k = h
	goto a
h:
	i = u
	j = 0
	k = l
	goto a
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		G = b
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		G = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = b
	goto o
S:
	bC = m.Env.PyObject_GetAttr(m, J, al)
	a = m.M
	h = bC
	goto T
U:
	bD = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[78])))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bE)+64))
	if ao == 0 {
		goto V
	}
	bF = m.G1
	bG = m.Env.Py_EnterRecursiveCall(m, bF+12836)
	a = m.M
	if bG != 0 {
		goto q
	}
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, h, an, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ap != 0 {
		r = ap
		goto v
	}
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH != 0 {
		goto q
	}
	bI = m.G1
	bJ = m.G28
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+47128)
	a = m.M
	goto q
v:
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
	bL = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[77])))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if av == 0 {
		goto W
	}
	bN = m.T0[av].(func(*base.Module, int32, int32) int32)(m, r, au)
	a = m.M
	l = bN
X:
	if l != 0 {
		goto Y
	}
	i = u
	j = r
	k = K
	goto a
V:
	aq = 0
	ar = m.Env.PyObject_Call(m, h, an, aq)
	a = m.M
	if ar != 0 {
		r = ar
		goto v
	}
	i = u
	j = aq
	k = h
	goto a
W:
	bO = m.Env.PyObject_GetAttr(m, r, au)
	a = m.M
	l = bO
	goto X
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	bP = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[79])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bQ)+64))
	if az == 0 {
		goto Z
	}
	bR = m.G1
	bS = m.Env.Py_EnterRecursiveCall(m, bR+12836)
	a = m.M
	if bS != 0 {
		goto h
	}
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, l, ay, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aA != 0 {
		s = aA
		goto y
	}
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT != 0 {
		goto h
	}
	bU = m.G1
	bV = m.G28
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.Env.PyErr_SetString(m, bW, bU+47128)
	a = m.M
	goto h
y:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bX <= L {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L + 1
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bY+L<<2))) = s
	E = 0
r:
	if E == 0 {
		ag = ah
		H = H + 4
		goto P
	}
	i = u
	j = s
	k = K
	goto a
Z:
	aB = 0
	aC = m.Env.PyObject_Call(m, l, ay, aB)
	a = m.M
	if aC == aB {
		goto h
	}
	s = aC
	goto y
aa:
	N = m.Env.PyList_Append(m, b, s)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		E = N
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		E = N
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	E = N
	goto r
G:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = b0
	goto H
k:
	ce = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aa = ce
	goto u
t:
	if aR&67108864 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= T {
		goto ab
	}
	Z = 0
A:
	aa = Z
	goto u
c:
	aX = z
	goto L
J:
	S = d
ac:
	if S == 0 {
		goto ad
	}
	aW = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aW != e {
		S = aW
		goto ac
	}
	z = aS
	goto c
K:
	Q = P + 16
	R = aT + -1
ae:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	aV = base.B2i32(aU == e)
	if aU == e {
		z = aV
		goto c
	}
	if R != 0 {
		Q = Q + 4
		R = R + -1
		goto ae
	}
	z = aV
	goto c
ad:
	b7 = m.G30
	z = base.B2i32(e == b7)
	goto c
ab:
	U = e + 16
	aY = T
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if d == b8 {
		goto ag
	}
	aZ = aY + -1
	if aZ != 0 {
		U = U + 4
		aY = aZ
		goto af
	}
	V = 0
ah:
	w = *(*int32)(unsafe.Add(a, uint32(e+16+V<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+84))
	if -1 < ca {
		goto e
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if cb&64 == 0 {
		goto e
	}
	F = 1
	if d == w {
		A = F
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if W == 0 {
		goto ai
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if a0 < 1 {
		goto e
	}
	X = W + 16
	a1 = a0
aj:
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if cc == w {
		A = F
		goto f
	}
	a2 = a1 + -1
	if a2 == 0 {
		goto e
	}
	X = X + 4
	a1 = a2
	goto aj
ag:
	Z = 1
	goto A
f:
	Z = A
	goto A
ak:
	A = 0
	goto f
e:
	a4 = V + 1
	if a4 != T {
		V = a4
		goto ah
	}
	goto ak
ai:
	Y = d
al:
	if Y == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	if a3 != w {
		Y = a3
		goto al
	}
	A = F
	goto f
am:
	cd = m.G30
	if w == cd {
		A = F
		goto f
	}
	goto e
M:
	f = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
an:
	g = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	if g == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a9 + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ba + 1
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb + 1
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(y)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	if g == 0 {
		o = 0
		p = B
		q = f
		goto d
	}
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		o = g
		p = B
		q = f
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		o = g
		p = B
		q = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = g
	p = B
	q = f
	goto d
C:
	if g != 0 {
		goto aq
	}
	o = 0
	p = B
	q = f
	goto d
N:
	m.Env.PyException_SetCause(m, x, n)
	a = m.M
	cj = m.G6
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetObject(m, ck, x)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
}
func Fn7655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, z, P, a5, Q, R, p, a6, a7, S, T, U, V, W, c, X int32
	var Y, Z, u, a8, a9, ba, bb, d, G, H, aa, bc, ab, I, bd, ac int32
	var be, bf, j, bg, bh, q, ad, ae, bi, bj, k, af, ag, bk, ah, bl int32
	var ai, bm, bn, aj, ak, al, am, bo, an, J, bp, ao, bq, br, e, bs int32
	var ap, bt, aq, bu, bv, ar, as, at, au, v, bw, bx, by, bz, b, bA int32
	var av, K, bB, aw, bC, bD, l, bE, bF, r, ax, ay, bG, bH, n, az int32
	var aA, bI, aB, bJ, aC, bK, bL, aD, aE, aF, bM, aG, L, bN, aH, bO int32
	var bP, f, bQ, aI, bR, aJ, bS, bT, aK, aL, aM, A, aN, aO, B, C int32
	var D, aP, aQ, g, h, i, aR, aS, aT, aU, aV, w, x, aW, N, E int32
	var F, aX, s, t, aY, aZ, a0, a1, o, y, a2, a3 int32
	var a4 int64
	_ = a6
	O = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[80])))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[81])))
	if P < 1 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if a5 != 20 {
		goto e
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[81]))) = R
	p = *(*int32)(unsafe.Add(a, uint32(Q+941956+R<<2)+2088))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(p))) = a4
	a6 = m.Env.PyObject_Init(m, p, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < X {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = X + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
v:
	u = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	ba = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	d = Fn7645(m, u+809696, 0, a8, c, a9, ba, bb)
	a = m.M
	if d != 0 {
		goto w
	}
	G = 697
	H = c
f:
	aa = m.G1
	Fn7660(m, aa+20498, G, aa+1735)
	a = m.M
	o = H
	y = 0
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	return y
w:
	bc = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[86])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ac == 0 {
		goto x
	}
	be = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, I, ab)
	a = m.M
	j = be
y:
	if j != 0 {
		goto z
	}
	N = 708
h:
	E = 0
	F = N
d:
	aX = m.G1
	Fn7660(m, aX+20498, F, aX+1735)
	a = m.M
	s = E
	t = 0
i:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		o = c
		y = t
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		o = c
		y = t
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		o = c
		y = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = c
	y = t
	goto b
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+152))
	S = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if S != 0 {
		c = S
		goto s
	}
	T = 616
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		G = T
		H = U
		goto f
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	G = T
	H = W
	goto f
x:
	bf = m.Env.PyObject_GetAttr(m, I, ab)
	a = m.M
	j = bf
	goto y
z:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[87])))
	q = m.Env.PyNumber_Add(m, bh, j)
	a = m.M
	if q != 0 {
		goto A
	}
	g = 0
	h = j
	i = 708
a:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		w = g
		x = i
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		w = g
		x = i
		goto c
	}
	aT = g
	aU = h
	aV = i
B:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	w = aT
	x = aV
c:
	aW = m.G1
	Fn7660(m, aW+20498, x, aW+1735)
	a = m.M
	s = w
	t = 0
	goto i
A:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[87])))
	k = m.Env.PyNumber_Add(m, q, bj)
	a = m.M
	if k != 0 {
		goto C
	}
	B = 0
	C = q
	D = 708
D:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		w = B
		x = D
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		w = B
		x = D
		goto c
	}
	aT = B
	aU = C
	aV = D
	goto B
C:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bk = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[86])))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if ai == 0 {
		goto E
	}
	bm = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, d, ah, k)
	a = m.M
	aj = bm
F:
	ak = 0
	if ak <= aj {
		goto G
	}
	g = ak
	h = k
	i = 708
	goto a
E:
	bn = m.Env.PyObject_SetAttr(m, d, ah, k)
	a = m.M
	aj = bn
	goto F
G:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bo = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[88])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ao == 0 {
		goto H
	}
	bq = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, J, an)
	a = m.M
	e = bq
I:
	if e != 0 {
		goto J
	}
	N = 709
	goto h
H:
	br = m.Env.PyObject_GetAttr(m, J, an)
	a = m.M
	e = br
	goto I
J:
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[88])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if aq == 0 {
		goto K
	}
	bu = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, d, ap, e)
	a = m.M
	ar = bu
L:
	as = 0
	if as <= ar {
		goto M
	}
	g = as
	h = e
	i = 709
	goto a
K:
	bv = m.Env.PyObject_SetAttr(m, d, ap, e)
	a = m.M
	ar = bv
	goto L
M:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	v = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[89])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	by = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[84])))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	b = Fn7645(m, v+809712, 0, bw, c, bx, by, bz)
	a = m.M
	if b == 0 {
		N = 711
		goto h
	}
	bA = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[86])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aw == 0 {
		goto N
	}
	bC = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, K, av)
	a = m.M
	l = bC
O:
	if l != 0 {
		goto P
	}
	E = b
	F = 721
	goto d
N:
	bD = m.Env.PyObject_GetAttr(m, K, av)
	a = m.M
	l = bD
	goto O
P:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[91])))
	r = m.Env.PyNumber_Add(m, bF, l)
	a = m.M
	if r == 0 {
		g = b
		h = l
		i = 721
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[87])))
	n = m.Env.PyNumber_Add(m, r, bH)
	a = m.M
	if n == 0 {
		B = b
		C = r
		D = 721
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[86])))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if aC == 0 {
		goto Q
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, b, aB, n)
	a = m.M
	aD = bK
R:
	if 0 <= aD {
		goto S
	}
	g = b
	h = n
	i = 721
	goto a
Q:
	bL = m.Env.PyObject_SetAttr(m, b, aB, n)
	a = m.M
	aD = bL
	goto R
S:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[88])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aH == 0 {
		goto T
	}
	bO = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, L, aG)
	a = m.M
	f = bO
U:
	if f != 0 {
		goto V
	}
	E = b
	F = 722
	goto d
T:
	bP = m.Env.PyObject_GetAttr(m, L, aG)
	a = m.M
	f = bP
	goto U
V:
	bQ = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[88])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aJ == 0 {
		goto W
	}
	bS = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, b, aI, f)
	a = m.M
	aK = bS
X:
	if 0 <= aK {
		goto Y
	}
	g = b
	h = f
	i = 722
	goto a
W:
	bT = m.Env.PyObject_SetAttr(m, b, aI, f)
	a = m.M
	aK = bT
	goto X
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		E = b
		F = 724
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = b
	s = b
	t = A
	goto i
}
func Fn8102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, a5, b, W, q, G, H, X, I, Y, J, Z, K, a6, a7, aa int32
	var r, ab, L, ac, s, ad, N, a8, t, a9, ba, bb, u, ae, af, v int32
	var ag, ah, w, ai, O, P, Q, aj, x, ak, R, y, al, z, A, am int32
	var bc, bd, S, be, k, an, j, bf, ao, ap, aq, bg, bh, bi, B, ar int32
	var as, C, at, au, av, aw, bj, bk, bl, ax, c, ay, bm, T, bn, l int32
	var az, aA, bo, bp, bq, aB, d, br, bs, U, V, aC, aD, aE, aF, e int32
	var f, aG, aH, bt, i, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, h, g, aU, aV, aW, aX, aY, n, D, aZ, a0, E, a1, a2, F int32
	var a3, a4, o int32
	var bu, bv int64
	_, _, _ = bb, bf, bi
	p = 0
	a5 = m.G0
	b = a5 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	W = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == p {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 18368
	bf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	ao = j + 7019
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 1 {
		goto E
	}
	ap = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	if l2 < 1 {
		goto G
	}
	aq = j + 26280
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	bg = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, j+98397, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	av = m.G1
	Fn7935(m, av+18358, 65, av+1860)
	a = m.M
	o = 0
d:
	m.G0 = b + 112
	return o
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		o = n
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		o = n
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = n
	goto d
a:
	aY = m.G1
	Fn7935(m, aY+18358, 76, aY+1860)
	a = m.M
	n = 0
	goto q
k:
	ay = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[94])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[96])))
	bn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bm, T, bn)
	a = m.M
	if l == 0 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
	d = l
r:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G32
	if br == bs {
		goto J
	}
	e = 0
	f = c
	aG = b + 80 | 4
	aH = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bt = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[97])))
	if i == 0 {
		goto L
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
M:
	aJ = m.Env.PyObject_Vectorcall(m, f, aG, aH, i)
	a = m.M
	if e == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if aJ == 0 {
		goto a
	}
	n = aJ
	goto q
N:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto O
	}
	bj = m.G8
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aw, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ax = Fn7933(m, S)
	a = m.M
	if ax == 0 {
		goto a
	}
	c = ax
	goto k
e:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[94])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[95])))
	be = *(*int32)(unsafe.Add(a, uint32(S)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bd, S, be)
	a = m.M
	if k == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	c = k
	goto k
m:
	switch l2 + -1 {
	case 0:
		O = 0
		P = p
		goto v
	case 1:
		ah = p
		goto w
	case 2:
		goto P
	default:
		goto B
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
n:
	K = 0
	a6 = m.G1
	a7 = Fn8095(m, l3, l1+l2<<2, b+80, K, b+64, l2, G, a6+18368, K)
	a = m.M
	if a7 < K {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 0 {
		L = aa
		goto Q
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	L = r
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		N = ac
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	N = s
S:
	if l2 != 0 {
		z = L
		A = N
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 != 0 {
		z = L
		A = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 18368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 99017
	a9 = m.G26
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+98397, b+32)
	a = m.M
	goto f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto o
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto p
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if O != 0 {
		R = O
		goto Y
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	R = x
Y:
	if P != 0 {
		z = R
		A = P
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = R
	A = y
	goto e
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	O = w
	P = ah
	goto v
P:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	ah = v
	goto w
C:
	ao = j + 7679
	goto D
E:
	ap = 1
	goto F
G:
	aq = j + 99017
	goto H
b:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if g == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
I:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	bo = m.G8
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aA, bp)
	a = m.M
	if bq != 0 {
		goto ad
	}
	h = c
	g = 0
	goto b
y:
	aB = Fn7933(m, T)
	a = m.M
	if aB != 0 {
		d = aB
		goto r
	}
	h = c
	g = 0
	goto b
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
af:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	e = V
	f = U
	aG = b + 80
	aH = 2
	goto K
L:
	if e == 0 {
		h = f
		g = d
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		h = f
		g = d
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		h = f
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	g = d
	goto b
}
func Fn8713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, U, aZ, u, V, F, W, G, X, a0, a1, H, Y, I, Z int32
	var v, a2, a3, a4, a5, a6, aa, J, K, ab, a7, ac, ad, L, l, n int32
	var a8, a9, ba, bb, ae, e, c, af, bc, bd, be, bf, ag, ah, ai, N int32
	var j, aj, w, ak, al, O, i, p, am, bg, x, an, ao, bh, P, bi int32
	var q, ap, aq, bj, bk, bl, ar, f, bm, bn, Q, R, as, at, au, av int32
	var r, o, aw, ax, bo, bp, y, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, d, h, aN, bq, S, T, z, aO, k int32
	var A, aP, aQ, B, aR, aS, s, C, br, bs, bt, D, aT, aU, E, aV int32
	var aW, aX, t int32
	var bu int64
	_, _ = a4, bt
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 41133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 26280
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+98397, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aX = m.G1
	Fn8617(m, aX+41127, 164, aX+2566)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 41133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 26280
	br = m.G26
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, C+98397, b+32)
	a = m.M
	goto c
A:
	s = l + 2
	goto b
B:
	s = l + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
C:
	bc = m.G33
	if e == bc {
		goto p
	}
	bd = m.G34
	if e == bd {
		goto p
	}
	be = m.G5
	if e != be {
		goto D
	}
p:
	bf = m.G33
	ah = base.B2i32(e == bf)
E:
	if ah != 0 {
		goto F
	}
	g = c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		k = g
		goto i
	}
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	S = g
	T = aF
	z = g
G:
	if 1073741823 < T {
		k = z
		goto i
	}
	aO = T + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	if aO != 0 {
		k = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	k = z
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = k
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		t = k
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		t = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto e
q:
	aa = (2 - l2) & 3
	if aa == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 56 + l2<<2
	ab = aa
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a7 == 0 {
		s = J
		goto b
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		J = ac
		K = K + 4
		ab = ad
		goto I
	}
	L = ac
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = L
	n = b + 56 + L<<2
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8 == 0 {
		s = l
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a9 != 0 {
		goto K
	}
	s = l + 1
	goto b
x:
	a5 = m.G1
	a6 = Fn8695(m, l3, V, b+64, b+56, l2, u, a5+41133)
	a = m.M
	if a6 < 0 {
		goto c
	}
	goto q
n:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a0 = m.G1
	a1 = Fn8695(m, l3, V, b+64, b+56, l2, u, a0+41133)
	a = m.M
	if a1 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto o
K:
	ba = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ba == 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bb == 0 {
		goto B
	}
	ae = l + 4
	if ae != 2 {
		l = ae
		n = n + 16
		goto J
	}
	goto f
a:
	aN = m.G1
	Fn8617(m, aN+41127, h, aN+2566)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	S = d
	T = bq
	z = 0
	goto G
D:
	ag = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ag {
		ah = ag
		goto E
	}
	d = c
	h = 166
	goto a
k:
	d = i
	h = 168
	goto a
r:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	d = aK
	h = aM
	goto a
P:
	if x <= 1073741823 {
		goto Q
	}
	d = i
	h = al
	goto a
R:
	if 1073741823 < w {
		d = c
		h = ai
		goto a
	}
	aG = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = 166
	if aG == 0 {
		aK = c
		aL = j
		aM = aH
		goto r
	}
	d = c
	h = aH
	goto a
F:
	ai = 166
	N = 0
	j = Fn8703(m, e, N, N)
	a = m.M
	if j == N {
		d = c
		h = ai
		goto a
	}
	aj = Fn8714(m, j, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj < 0 {
		goto R
	}
	if 1073741823 < w {
		goto s
	}
	ak = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if aj == 0 {
		g = c
		goto g
	}
	al = 167
	O = 0
	i = Fn8703(m, e, O, O)
	a = m.M
	if i == O {
		d = c
		h = al
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	am = 0
	bg = Fn8704(m, e, am, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg < am {
		goto P
	}
	if 1073741823 < x {
		goto t
	}
	an = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ao = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[100])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[101])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, P, bi)
	a = m.M
	if q == 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		f = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	f = q
u:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = m.G32
	if bm == bn {
		goto T
	}
	r = f
	o = 0
	aw = b + 68
	ax = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	y = Fn8616(m, r, aw, ax)
	a = m.M
	if o == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if y == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		g = i
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		g = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = i
	goto g
S:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto V
	}
	bj = m.G8
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aq, bk)
	a = m.M
	if bl == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ar = Fn8626(m, P)
	a = m.M
	if ar == 0 {
		goto k
	}
	f = ar
	goto u
T:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
W:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
X:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	r = Q
	o = R
	aw = b + 64
	ax = 3
	goto U
Q:
	aI = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = 167
	if aI != 0 {
		d = i
		h = aJ
		goto a
	}
	aK = i
	aL = c
	aM = aJ
	goto r
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, U, aZ, u, V, F, W, G, X, a0, a1, H, Y, I, Z int32
	var v, a2, a3, a4, a5, a6, aa, J, K, ab, a7, ac, ad, L, l, n int32
	var a8, a9, ba, bb, ae, e, c, af, bc, bd, be, bf, ag, ah, ai, N int32
	var j, aj, w, ak, al, O, i, p, am, bg, x, an, ao, bh, P, bi int32
	var q, ap, aq, bj, bk, bl, ar, f, bm, bn, Q, R, as, at, au, av int32
	var r, o, aw, ax, bo, bp, y, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, d, h, aN, bq, S, T, z, aO, k int32
	var A, aP, aQ, B, aR, aS, s, C, br, bs, bt, D, aT, aU, E, aV int32
	var aW, aX, t int32
	var bu int64
	_, _ = a4, bt
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto n
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5340
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 26280
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+98397, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aX = m.G1
	Fn8617(m, aX+5334, 204, aX+2566)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 5340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 26280
	br = m.G26
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, C+98397, b+32)
	a = m.M
	goto c
A:
	s = l + 2
	goto b
B:
	s = l + 3
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
C:
	bc = m.G33
	if e == bc {
		goto p
	}
	bd = m.G34
	if e == bd {
		goto p
	}
	be = m.G5
	if e != be {
		goto D
	}
p:
	bf = m.G33
	ah = base.B2i32(e == bf)
E:
	if ah != 0 {
		goto F
	}
	g = c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		k = g
		goto i
	}
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	S = g
	T = aF
	z = g
G:
	if 1073741823 < T {
		k = z
		goto i
	}
	aO = T + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	if aO != 0 {
		k = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	k = z
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = k
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		t = k
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		t = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto e
q:
	aa = (2 - l2) & 3
	if aa == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 56 + l2<<2
	ab = aa
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a7 == 0 {
		s = J
		goto b
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		J = ac
		K = K + 4
		ab = ad
		goto I
	}
	L = ac
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = L
	n = b + 56 + L<<2
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8 == 0 {
		s = l
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a9 != 0 {
		goto K
	}
	s = l + 1
	goto b
x:
	a5 = m.G1
	a6 = Fn8695(m, l3, V, b+64, b+56, l2, u, a5+5340)
	a = m.M
	if a6 < 0 {
		goto c
	}
	goto q
n:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a0 = m.G1
	a1 = Fn8695(m, l3, V, b+64, b+56, l2, u, a0+5340)
	a = m.M
	if a1 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto o
K:
	ba = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ba == 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bb == 0 {
		goto B
	}
	ae = l + 4
	if ae != 2 {
		l = ae
		n = n + 16
		goto J
	}
	goto f
a:
	aN = m.G1
	Fn8617(m, aN+5334, h, aN+2566)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	S = d
	T = bq
	z = 0
	goto G
D:
	ag = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ag {
		ah = ag
		goto E
	}
	d = c
	h = 206
	goto a
k:
	d = i
	h = 208
	goto a
r:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	d = aK
	h = aM
	goto a
P:
	if x <= 1073741823 {
		goto Q
	}
	d = i
	h = al
	goto a
R:
	if 1073741823 < w {
		d = c
		h = ai
		goto a
	}
	aG = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = 206
	if aG == 0 {
		aK = c
		aL = j
		aM = aH
		goto r
	}
	d = c
	h = aH
	goto a
F:
	ai = 206
	N = 0
	j = Fn8703(m, e, N, N)
	a = m.M
	if j == N {
		d = c
		h = ai
		goto a
	}
	aj = Fn8714(m, c, j)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj < 0 {
		goto R
	}
	if 1073741823 < w {
		goto s
	}
	ak = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if aj == 0 {
		g = c
		goto g
	}
	al = 207
	O = 0
	i = Fn8703(m, e, O, O)
	a = m.M
	if i == O {
		d = c
		h = al
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	am = 0
	bg = Fn8704(m, e, am, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg < am {
		goto P
	}
	if 1073741823 < x {
		goto t
	}
	an = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ao = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[100])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[103])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, P, bi)
	a = m.M
	if q == 0 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		f = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	f = q
u:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = m.G32
	if bm == bn {
		goto T
	}
	r = f
	o = 0
	aw = b + 68
	ax = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	y = Fn8616(m, r, aw, ax)
	a = m.M
	if o == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if y == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		g = i
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		g = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = i
	goto g
S:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto V
	}
	bj = m.G8
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aq, bk)
	a = m.M
	if bl == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ar = Fn8626(m, P)
	a = m.M
	if ar == 0 {
		goto k
	}
	f = ar
	goto u
T:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
W:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
X:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	r = Q
	o = R
	aw = b + 64
	ax = 3
	goto U
Q:
	aI = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = 207
	if aI != 0 {
		d = i
		h = aJ
		goto a
	}
	aK = i
	aL = c
	aM = aJ
	goto r
}
func Fn9225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, a6, b, S, T, B, C, U, D, V, E, a7, a8, W, p, X int32
	var F, Y, a9, Z, ba, aa, G, bb, q, bc, bd, be, r, ab, ac, s int32
	var ad, H, I, ae, t, af, ag, bf, ah, bg, ai, J, K, aj, bh, bi int32
	var L, bj, i, ak, f, bk, al, am, an, bl, bm, bn, u, ao, ap, v int32
	var aq, ar, as, at, bo, bp, bq, au, c, br, bs, N, O, av, aw, ax int32
	var ay, j, g, az, aA, aB, k, aC, aD, aE, aF, aG, bt, P, bu, l int32
	var aH, aI, bv, bw, bx, aJ, d, by, bz, Q, R, aK, aL, aM, aN, h int32
	var aO, n, aP, aQ, aR, aS, aT, aU, aV, aW, w, aX, aY, aZ, e, x int32
	var a0, a1, y, a2, a3, z, a4, a5, o int32
	var bA, bB int64
	_, _, _ = be, bk, bn
	A = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == A {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 17680
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	al = f + 7019
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 1 {
		goto B
	}
	am = 2
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	if l2 < 1 {
		goto D
	}
	an = f + 26280
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bl = m.G26
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, f+98397, b)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	as = m.G1
	Fn9099(m, as+17668, 258, as+1117)
	a = m.M
	o = 0
b:
	m.G0 = b + 96
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		o = e
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		o = e
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = e
	goto b
i:
	aZ = m.G1
	Fn9099(m, aZ+17668, 261, aZ+1117)
	a = m.M
	e = 0
	goto c
j:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G32
	if br == bs {
		goto F
	}
	j = c
	g = 0
	az = b + 68
	aA = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aB = 0
	k = Fn9083(m, j, az, aA, aB)
	a = m.M
	if g == aB {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if k == 0 {
		goto i
	}
	aG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[106])))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[108])))
	bu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bt, P, bu)
	a = m.M
	if l == 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
	d = l
r:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G32
	if by == bz {
		goto I
	}
	h = 0
	aO = b + 68
	n = d
	aP = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aQ = 0
	aR = Fn9083(m, n, aO, aP, aQ)
	a = m.M
	if h == aQ {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if aR != 0 {
		w = aR
		goto K
	}
t:
	aW = m.G1
	Fn9099(m, aW+17668, 262, aW+1117)
	a = m.M
	w = 0
K:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		e = w
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		e = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = w
	goto c
L:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto M
	}
	bo = m.G8
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, at, bp)
	a = m.M
	if bq == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	au = Fn9102(m, L)
	a = m.M
	if au == 0 {
		goto i
	}
	c = au
	goto j
m:
	aj = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[106])))
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[107])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bi, L, bj)
	a = m.M
	if i == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
	c = i
	goto j
n:
	switch l2 + -1 {
	case 0:
		H = A
		goto u
	case 1:
		goto N
	default:
		goto y
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
o:
	E = 0
	a7 = m.G1
	a8 = Fn9199(m, l3, l1+l2<<2, b+64, E, b+80, l2, B, a7+17680, E)
	a = m.M
	if a8 < E {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W != 0 {
		F = W
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(T)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	F = p
O:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != 0 {
		G = Y
		goto Q
	}
	a9 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Z {
		goto R
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z + 1
R:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	G = aa
Q:
	if l2 != 0 {
		J = G
		K = F
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bb != 0 {
		J = G
		K = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 17680
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	bc = m.G26
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, q+98397, b+32)
	a = m.M
	goto d
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto o
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if H != 0 {
		ag = H
		goto V
	}
	t = *(*int32)(unsafe.Add(a, uint32(T)+8))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	ag = t
V:
	bf = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ah {
		goto X
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ah + 1
X:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	J = ai
	K = ag
	goto m
N:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	H = s
	goto u
z:
	al = f + 7679
	goto A
B:
	am = 1
	goto C
D:
	an = f + 99017
	goto E
F:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	j = N
	g = O
	az = b + 64
	aA = 3
	goto G
H:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ab
	}
	bv = m.G8
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aI, bw)
	a = m.M
	if bx == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aJ = Fn9102(m, P)
	a = m.M
	if aJ == 0 {
		goto t
	}
	d = aJ
	goto r
I:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL + 1
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	h = R
	aO = b + 64
	n = Q
	aP = 3
	goto J
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aK, b, aL, x, y, J, z, aM, aN, h, q, aO, aP, aQ, r int32
	var K, g, L, aR, A, aS, n, N, s, aT, aU, aV, O, P, Q, aW int32
	var aX, aY, R, d, aZ, S, a0, T, a1, a2, e, t, U, a3, a4, B int32
	var C, V, W, X, Y, o, Z, j, aa, D, c, ab, ac, ad, ae, a5 int32
	var af, ag, a6, a7, a8, a9, ba, ah, ai, aj, ak, E, al, k, bb, F int32
	var am, bc, bd, an, be, bf, bg, u, ao, ap, aq, ar, as, at, bh, au int32
	var bi, av, bj, bk, l, aw, ax, bl, bm, ay, bn, az, bo, bp, bq, br int32
	var aA, aB, aC, G, aD, aE, i, aF, bs, H, v, aG, f, w, aH, aI int32
	var aJ, p int32
	var bt int64
	var bu float64
	_, _ = aQ, aV
	I = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aL = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	if l3 == I {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 6021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 99017
	aT = m.G26
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+98397, b)
	a = m.M
b:
	aJ = m.G1
	Fn9099(m, aJ+6009, 856, aJ+1117)
	a = m.M
	p = 0
e:
	m.G0 = b + 64
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		p = f
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		p = f
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = f
	goto e
m:
	if 1073741823 < H {
		f = v
		goto c
	}
	aG = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		f = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = v
	goto c
a:
	aF = m.G1
	Fn9099(m, aF+6009, i, aF+1117)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bs
	v = 0
	goto m
x:
	G = 862
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		i = G
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		i = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = G
	goto a
d:
	bh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[112])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if av == 0 {
		goto y
	}
	bj = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	l = bj
z:
	if l != 0 {
		goto A
	}
	i = 864
	goto a
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
B:
	k = m.Env.PyList_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto x
	}
	bb = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		an = F
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[113])))
	an = bd
C:
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(be))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if u != 0 {
		goto D
	}
	i = 862
	goto a
f:
	if E == 0 {
		goto d
	}
	goto n
g:
	ak = m.G1
	Fn9099(m, ak+6009, 859, ak+1117)
	a = m.M
	f = 0
	goto c
h:
	aZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[111])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if T == 0 {
		goto E
	}
	a1 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	e = a1
F:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto G
	}
	if 1073741823 < t {
		goto q
	}
	U = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G32
	if a3 == a4 {
		goto H
	}
	o = e
	Z = b + 60
	j = 0
	aa = -2147483648
I:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = Fn9083(m, o, Z, aa, D)
	a = m.M
	if j == D {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if c == 0 {
		goto g
	}
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[115])))
	if g == af {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = m.G11
	if ag != a6 {
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a7&-6 != 8 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = base.B2i32(a8 == 11)
	goto f
K:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto L
	}
	aW = m.G8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, Q, aX)
	a = m.M
	if aY == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	R = Fn9102(m, A)
	a = m.M
	if R == 0 {
		goto g
	}
	d = R
	goto h
M:
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
j:
	L = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[106])))
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[110])))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aR, A, aS)
	a = m.M
	if n == 0 {
		goto K
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		d = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	d = n
	goto h
k:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	g = r
	goto j
l:
	z = 0
	aM = m.G1
	aN = Fn9199(m, l3, l1+l2<<2, b+56, z, b+52, l2, x, aM+6021, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < z {
		goto M
	}
	if l2 != 0 {
		g = h
		goto j
	}
	if h != 0 {
		g = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 6021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 99017
	aO = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+98397, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto l
E:
	a2 = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	e = a2
	goto F
G:
	if 1073741823 < t {
		goto s
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aj = m.G1
	Fn9099(m, aj+6009, 859, aj+1117)
	a = m.M
	f = 0
	goto c
H:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
P:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
Q:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto t
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	o = B
	Z = b + 56
	j = C
	aa = 1
	goto I
J:
	a9 = m.G12
	if ag == a9 {
		bu = *(*float64)(unsafe.Add(a, uint32(g)+8))
		E = base.F64_eq(bu, float64(11))
		goto f
	}
	ba = m.Env.PyObject_RichCompare(m, g, af, int32(2))
	a = m.M
	ah = Fn9218(m, ba)
	a = m.M
	if 0 <= ah {
		E = ah
		goto f
	}
	i = 861
	goto a
D:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
y:
	bk = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	l = bk
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bl = m.G5
	if l == bl {
		goto R
	}
	bm = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[112])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if az == 0 {
		goto S
	}
	bo = m.G33
	bp = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, bo)
	a = m.M
	aA = bp
T:
	if !(0 <= aA) {
		i = 865
		goto a
	}
R:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB <= 1073741823 {
		goto U
	}
	f = c
	goto c
S:
	bq = m.G33
	br = m.Env.PyObject_SetAttr(m, c, ay, bq)
	a = m.M
	aA = br
	goto T
U:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	H = aC
	v = c
	goto m
}
func Fn10014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, z, aW, r, R, A, S, B, T, C, U, D, V, E, aX int32
	var aY, F, W, G, X, H, Y, I, Z, s, aZ, a0, a1, J, a2, a3 int32
	var aa, ab, K, ac, L, a4, ad, ae, N, g, h, a5, a6, a7, a8, af int32
	var ag, j, k, l, d, n, a9, ba, c, O, ah, P, bb, e, ai, bc int32
	var bd, t, aj, ak, al, am, an, ao, ap, aq, be, ar, bf, as, bg, bh int32
	var o, at, au, av, aw, ax, ay, Q, az, aA, aB, aC, i, aD, aE, f int32
	var aF, aG, aH, aI, aJ, aK, p, u, bi, bj, bk, v, aL, aM, w, aN int32
	var aO, x, aP, aQ, y, aR, aS, aT, q int32
	var aU, bl, bm int64
	_, _ = a1, bk
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 26280
	aZ = m.G26
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, s+98397, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aT = m.G1
	Fn9809(m, aT+74383, 214, aT+3661)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	bi = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, u+98397, b+32)
	a = m.M
	goto c
A:
	p = h + 2
	goto b
B:
	p = h + 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[119])))
	c = Fn9801(m, ba, b+68, -2147483647, n)
	a = m.M
	if c == n {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto C
	}
	ah = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	P = ah
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bb = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[120])))
	if e == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
E:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[121])))
	t = m.Env.PyObject_VectorcallMethod(m, bd, b+64, int32(-2147483647), e)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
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
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[122])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if as == 0 {
		goto F
	}
	bg = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	o = bg
G:
	if o != 0 {
		goto H
	}
	at = m.G1
	Fn9809(m, at+74383, 216, at+3661)
	a = m.M
	i = 0
j:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		f = i
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		f = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = i
k:
	if l == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if j == 0 {
		q = f
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		q = f
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		q = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = f
	goto e
v:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		N = l2
		goto I
	}
	K = b + 96 + l2<<2
	ac = ab
	L = l2
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == 0 {
		p = L
		goto b
	}
	ad = L + 1
	ae = ac + -1
	if ae != 0 {
		K = K + 4
		ac = ae
		L = ad
		goto J
	}
	N = ad
I:
	if uint32(l2+-1) < 3 {
		goto f
	}
	g = b + 96 + N<<2
	h = N
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a5 == 0 {
		p = h
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a6 != 0 {
		goto L
	}
	p = h + 1
	goto b
x:
	J = 0
	a2 = m.G1
	a3 = Fn9997(m, l3, R, b+64, J, b+96, l2, r, a2+77850, J)
	a = m.M
	if a3 < J {
		goto c
	}
	goto v
n:
	if l2 != 4 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto f
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aX = m.G1
	aY = Fn9997(m, l3, R, b+64, E, b+96, l2, r, aX+77850, E)
	a = m.M
	if aY < E {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto v
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a8 == 0 {
		goto B
	}
	af = 4
	ag = h + af
	if ag != af {
		g = g + 16
		h = ag
		goto K
	}
	goto f
a:
	aC = m.G1
	Fn9809(m, aC+74383, 215, aC+3661)
	a = m.M
	if d == 0 {
		f = n
		goto k
	}
	i = n
	goto j
D:
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aA = Q
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto a
	}
	aA = az
U:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
F:
	bh = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	o = bh
	goto G
H:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		i = aw
		goto j
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	i = ay
	goto j
}
func Fn10228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, J, aM, p, K, x, L, y, N, aN, O, aO, z, P, A int32
	var Q, q, aP, aQ, aR, aS, R, aT, S, B, C, T, aU, U, V, D int32
	var h, i, aV, aW, aX, aY, W, k, j, g, aZ, a0, a1, X, Y, Z int32
	var r, E, a2, a3, a4, aa, ab, a5, a6, d, ac, ad, ae, a7, a8, e int32
	var af, F, ag, ah, ai, G, a9, ba, c, aj, ak, bb, bc, l, bd, be int32
	var s, al, am, an, ao, ap, aq, ar, as, at, au, H, av, aw, ax, ay int32
	var bf, az, t, I, aA, aB, f, aC, aD, aE, aF, n, u, bg, bh, bi int32
	var v, aG, aH, w, aI, aJ, aK, o int32
	var bj int64
	_, _ = aR, bi
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 72963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 26280
	aP = m.G26
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+98397, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aK = m.G1
	Fn10176(m, aK+72902, 78, aK+1462)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 72963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 26280
	bg = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+98397, b+32)
	a = m.M
	goto c
y:
	n = h + 2
	goto b
z:
	n = h + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto A
	}
	aZ = m.G1
	a0 = m.G6
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.Env.PyErr_SetString(m, a1, aZ+46945)
	a = m.M
m:
	aB = m.G1
	Fn10176(m, aB+72902, 79, aB+1462)
	a = m.M
	f = 0
g:
	if j == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		o = f
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		o = f
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = f
	goto e
n:
	S = (2 - l2) & 3
	if S == 0 {
		D = l2
		goto B
	}
	B = l2
	C = b + 56 + l2<<2
	T = S
C:
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if aU == 0 {
		n = B
		goto b
	}
	U = B + 1
	V = T + -1
	if V != 0 {
		B = U
		C = C + 4
		T = V
		goto C
	}
	D = U
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = D
	i = b + 56 + D<<2
D:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV == 0 {
		n = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aW != 0 {
		goto E
	}
	n = h + 1
	goto b
v:
	aS = m.G1
	R = 0
	aT = Fn10222(m, l3, K, b+64, b+56, l2, p, aS+72963, R)
	a = m.M
	if aT < R {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aN = m.G1
	O = 0
	aO = Fn10222(m, l3, K, b+64, b+56, l2, p, aN+72963, O)
	a = m.M
	if aO < O {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto l
E:
	aX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aX == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aY == 0 {
		goto z
	}
	W = h + 4
	if W != 2 {
		h = W
		i = i + 16
		goto D
	}
	goto f
A:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[125])))
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[126])))
	if E != a2 {
		goto K
	}
	aa = 24
L:
	ab = *(*int32)(unsafe.Add(a, uint32(r+aa)))
	if ab == 0 {
		goto o
	}
	a5 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, Y, -2147483646, 0)
	a = m.M
	d = a5
M:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto j
	}
	F = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ah = F
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag
O:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[128])))
	c = Fn10173(m, ba, b+68, -2147483647)
	a = m.M
	if c == G {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[128])))
	l = Fn10173(m, bc, b+68, -2147483647)
	a = m.M
	if l == ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if s == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at <= 1073741823 {
		goto R
	}
	f = e
	goto g
o:
	a6 = m.Env.PyObject_VectorcallDict(m, r, Y, int32(-2147483646), int32(0))
	a = m.M
	d = a6
	goto M
K:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if a3&8 == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = a4
	goto L
u:
	if 1073741823 < I {
		f = t
		goto g
	}
	aA = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		f = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = t
	goto g
R:
	az = at + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	t = e
	I = az
	goto u
a:
	ay = m.G1
	Fn10176(m, ay+72902, 80, ay+1462)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	t = G
	I = bf
	goto u
Q:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	H = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		aw = H
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av
S:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, J, aR, n, K, w, L, x, N, aS, aT, y, O, z, P int32
	var o, aU, aV, aW, aX, aY, Q, A, B, R, aZ, S, T, C, h, i int32
	var a0, a1, a2, a3, U, a4, V, D, E, a5, a6, W, a7, a8, a9, ba int32
	var e, bb, X, bc, Y, bd, be, d, bf, Z, bg, aa, bh, bi, ab, bj int32
	var bk, bl, bm, ac, ad, j, ae, af, ag, ah, p, F, bn, bo, bp, ai int32
	var aj, bq, br, c, ak, al, am, an, bs, bt, ao, ap, aq, G, H, ar int32
	var as, f, bu, at, bv, bw, au, bx, by, bz, bA, av, aw, q, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, I, aG, g, r, aH, aI, s, aJ, aK int32
	var k, t, bB, bC, bD, u, aL, aM, v, aN, aO, aP, l int32
	var bE int64
	_, _ = aW, bD
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bE = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57265
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 26280
	aU = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, o+98397, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aP = m.G1
	Fn10268(m, aP+56737, 32, aP+1693)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 57265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 26280
	bB = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, t+98397, b+32)
	a = m.M
	goto c
A:
	k = h + 2
	goto b
B:
	k = h + 3
	goto b
f:
	a4 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[132])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if W == 0 {
		goto C
	}
	a7 = m.G15
	a8 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, a7, V)
	a = m.M
	e = a8
D:
	if e == 0 {
		goto a
	}
	bb = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[133])))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if Y == 0 {
		goto E
	}
	bd = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, D, X)
	a = m.M
	d = bd
F:
	if d == 0 {
		goto g
	}
	bf = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[134])))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	if aa == 0 {
		goto G
	}
	bh = m.G1
	bi = m.Env.Py_EnterRecursiveCall(m, bh+12836)
	a = m.M
	if bi != 0 {
		goto g
	}
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, d, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ab != 0 {
		j = ab
		goto n
	}
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj != 0 {
		goto g
	}
	bk = m.G1
	bl = m.G28
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+47128)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if d == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto a
	}
	I = d
p:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a:
	aG = m.G1
	Fn10268(m, aG+56737, 34, aG+1693)
	a = m.M
	g = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		l = g
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		l = g
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		l = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = g
	goto e
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto H
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aZ == 0 {
		k = A
		goto b
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto I
	}
	C = S
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = C
	i = b + 56 + C<<2
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a0 == 0 {
		k = h
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a1 != 0 {
		goto K
	}
	k = h + 1
	goto b
x:
	aX = m.G1
	aY = Fn10315(m, l3, K, b+64, b+56, l2, n, aX+57265)
	a = m.M
	if aY < 0 {
		goto c
	}
	goto q
l:
	if l2 != 2 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aS = m.G1
	aT = Fn10315(m, l3, K, b+64, b+56, l2, n, aS+57265)
	a = m.M
	if aT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
y:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto m
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a2 == 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a3 == 0 {
		goto B
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto J
	}
	goto f
C:
	a9 = m.G15
	ba = m.Env.PyObject_GetAttr(m, a9, V)
	a = m.M
	e = ba
	goto D
E:
	be = m.Env.PyObject_GetAttr(m, D, X)
	a = m.M
	d = be
	goto F
n:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ag = b + 68
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[135])))
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[136])))
	if F != bn {
		goto P
	}
	ai = 24
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(p+ai)))
	if aj == 0 {
		goto s
	}
	bq = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, ag, -2147483646, 0)
	a = m.M
	c = bq
R:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G16
	if bs != bt {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		f = c
		goto T
	}
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	H = ap
	ar = c
U:
	if 1073741823 < H {
		goto v
	}
	as = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	f = ar
T:
	bu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bu)+64))
	if at == 0 {
		goto V
	}
	bv = m.G1
	bw = m.Env.Py_EnterRecursiveCall(m, bv+12836)
	a = m.M
	if bw != 0 {
		goto k
	}
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, E, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if au != 0 {
		q = au
		goto w
	}
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx != 0 {
		goto k
	}
	by = m.G1
	bz = m.G28
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.Env.PyErr_SetString(m, bA, by+47128)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB == 0 {
		I = f
		goto p
	}
	goto a
G:
	ac = 0
	ad = m.Env.PyObject_Call(m, d, Z, ac)
	a = m.M
	if ad == ac {
		goto g
	}
	j = ad
	goto n
s:
	br = m.Env.PyObject_VectorcallDict(m, p, ag, int32(-2147483646), int32(0))
	a = m.M
	c = br
	goto R
P:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if bo&8 == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ai = bp
	goto Q
W:
	if 1073741823 < G {
		goto a
	}
	az = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	I = c
	goto p
S:
	aq = m.Env.PySequence_Tuple(m, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		goto W
	}
	H = G
	ar = aq
	goto U
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		g = q
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		g = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	goto i
V:
	av = 0
	aw = m.Env.PyObject_Call(m, E, f, av)
	a = m.M
	if aw == av {
		goto k
	}
	q = aw
	goto w
}
func Fn10628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, Y, a4, Z, I, J, aa, K, ab, a5, a6, ac, s, ad, L int32
	var a7, t, a8, a9, ba, u, ae, af, v, ag, N, w, ah, x, ai, O int32
	var bb, e, P, y, bc, bd, be, Q, n, bf, aj, ak, al, bg, bh, bi int32
	var z, am, an, ao, bj, ap, bk, f, aq, o, ar, as, k, bl, R, l int32
	var bm, at, S, au, T, av, bn, g, p, h, q, U, bo, bp, bq, aw int32
	var A, ax, ay, az, aA, aB, aC, aD, i, aE, aF, aG, aH, V, aI, aJ int32
	var W, aK, aL, X, aM, aN, aO, aP, B, C, D, aQ, aR, j, d, E int32
	var aS, aT, F, aU, aV, aW, aX, aY, c, G, aZ, a0, H, a1, a2, r int32
	var br int64
	_, _, _ = ba, bf, bi
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	br = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 62750
	bf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aj = n + 7019
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto D
	}
	ak = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto F
	}
	al = n + 26280
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bg = m.G26
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, n+98397, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	ao = m.G1
	Fn10523(m, ao+62720, 24, ao+1780)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		r = c
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		r = c
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		r = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = c
	goto d
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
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
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aY = m.G1
	Fn10523(m, aY+62720, j, aY+1780)
	a = m.M
	c = 0
	goto a
H:
	bj = m.G5
	if P == bj {
		goto q
	}
	ap = 0
	bk = m.Env.PyObject_IsInstance(m, e, P)
	a = m.M
	switch bk + 1 {
	case 0:
		j = 68
		d = ap
		goto b
	case 1:
		goto q
	default:
	}
	f = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	if f != 0 {
		goto I
	}
	j = 69
	d = ap
	goto b
r:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	bc = m.G5
	if e != bc {
		goto H
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[139])))
	Q = m.Env.PyObject_GetIter(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if Q != 0 {
		c = Q
		goto a
	}
	j = 66
	d = y
	goto b
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = bb
	P = O
	goto r
n:
	switch l2 + -1 {
	case 0:
		N = 0
		goto s
	case 1:
		goto J
	default:
		goto A
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
o:
	a5 = m.G1
	a6 = Fn10618(m, l3, l1+l2<<2, b+64, b+80, l2, I, a5+62750)
	a = m.M
	if a6 < 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac != 0 {
		L = ac
		goto K
	}
	s = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	L = s
K:
	if l2 != 0 {
		O = L
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a7 != 0 {
		O = L
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 62750
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 99017
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, t+98397, b+32)
	a = m.M
	goto e
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	goto o
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if N != 0 {
		e = w
		P = N
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	O = x
	goto k
J:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	N = v
	goto s
B:
	aj = n + 7679
	goto C
D:
	ak = 1
	goto E
F:
	al = n + 99017
	goto G
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		j = B
		d = C
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		j = B
		d = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = B
	d = C
	goto b
q:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(k)+92))
	R = bl
R:
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	if l == 0 {
		goto S
	}
	bm = m.G5
	if l != bm {
		goto T
	}
S:
	at = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if at != 0 {
		R = at
		goto R
	}
	S = 0
	g = S
	p = S
	h = S
U:
	q = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if q != 0 {
		goto V
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bo = m.G26
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = Fn10629(m, k, bp)
	a = m.M
	if bq != 0 {
		goto W
	}
	Fn10630(m, k, g, p, h)
	a = m.M
	j = 72
	d = U
	goto b
I:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if o == 0 {
		B = 69
		C = 0
		D = f
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		c = o
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	goto a
T:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
Y:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
Z:
	bn = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	g = T
	p = l
	h = bn
	goto U
W:
	aD = m.G1
	Fn10523(m, aD+62720, 72, aD+1780)
	a = m.M
	Fn10627(m, k, b+92, b+64, b+88)
	a = m.M
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	aF = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aF == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	Fn10630(m, k, g, p, h)
	a = m.M
	c = aF
	goto a
V:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = p
	if A == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		c = q
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		c = q
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = q
	goto a
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10630(m, k, g, p, h)
	a = m.M
	aP = 74
	if aO == 0 {
		j = aP
		d = i
		goto b
	}
	B = aP
	C = i
	D = aO
	goto t
}
func Fn11144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, V, a5, u, W, F, X, G, Y, a6, a7, H, Z, I, aa int32
	var v, a8, a9, ba, bb, bc, ab, J, K, ac, bd, ad, ae, L, j, k int32
	var be, bf, bg, bh, af, c, ag, l, bi, ah, bj, ai, bk, aj, bl, bm int32
	var n, ak, w, al, am, bn, N, bo, p, an, ao, bp, bq, br, ap, aq int32
	var ar, as, g, bs, bt, O, P, at, au, av, aw, o, q, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, d, aG, aH, aI, Q, R, r, bu, aJ, bv int32
	var aK, bw, bx, h, x, aL, aM, aN, aO, aP, aQ, aR, aS, e, f, aT int32
	var S, y, by, z, T, U, aU, i, A, aV, aW, B, aX, aY, s, C int32
	var bz, bA, bB, D, aZ, a0, E, a1, a2, a3, t int32
	var bC int64
	_, _ = ba, bB
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bC = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5020
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 26280
	a8 = m.G26
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+98397, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	a3 = m.G1
	Fn10864(m, a3+4995, 525, a3+1359)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 5020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 26280
	bz = m.G26
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, C+98397, b+32)
	a = m.M
	goto c
A:
	s = j + 2
	goto b
B:
	s = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
C:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	if ah&150994944 == 0 {
		goto D
	}
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[142])))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto E
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	n = bl
F:
	ak = 537
	if n == 0 {
		e = ak
		f = c
		goto a
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
H:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	S = w
	y = c
n:
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	z = S
	T = y
	U = by
I:
	if 1073741823 < U {
		i = z
		goto h
	}
	aU = U + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aU
	if aU != 0 {
		i = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	i = z
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		t = i
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		t = i
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = i
	goto e
o:
	ab = (2 - l2) & 3
	if ab == 0 {
		L = l2
		goto J
	}
	J = l2
	K = b + 72 + l2<<2
	ac = ab
K:
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if bd == 0 {
		s = J
		goto b
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		J = ad
		K = K + 4
		ac = ae
		goto K
	}
	L = ad
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = L
	k = b + 72 + L<<2
L:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be == 0 {
		s = j
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bf != 0 {
		goto M
	}
	s = j + 1
	goto b
x:
	bb = m.G1
	bc = Fn11049(m, l3, W, b+56, b+72, l2, u, bb+5020)
	a = m.M
	if bc < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a6 = m.G1
	a7 = Fn11049(m, l3, W, b+56, b+72, l2, u, a6+5020)
	a = m.M
	if a7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto m
M:
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bh == 0 {
		goto B
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto L
	}
	goto f
a:
	aT = m.G1
	Fn10864(m, aT+4995, e, aT+1359)
	a = m.M
	S = 0
	y = f
	goto n
p:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	e = aQ
	f = aR
	goto a
q:
	aG = m.Env.PyObject_Size(m, d)
	a = m.M
	if aG != -1 {
		goto R
	}
	e = 545
	f = d
	goto a
j:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G32
	if bs == bt {
		goto S
	}
	o = 0
	q = g
	ax = b + 60
	ay = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	az = Fn10857(m, q, ax, ay)
	a = m.M
	if o == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if az != 0 {
		goto U
	}
	e = 542
	f = c
	goto a
G:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = ak
		f = c
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = 537
	if ar == 0 {
		aQ = as
		aR = c
		aS = n
		goto p
	}
	e = as
	f = c
	goto a
D:
	if ah&67108864 != 0 {
		d = c
		goto q
	}
	am = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[143])))
	N = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[144])))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bn, N, bo)
	a = m.M
	if p == 0 {
		goto V
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto j
E:
	bm = m.Env.PyObject_GetAttr(m, l, ai)
	a = m.M
	n = bm
	goto F
V:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto s
	}
	bp = m.G8
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, ao, bq)
	a = m.M
	if br != 0 {
		goto W
	}
	e = 542
	f = c
	goto a
s:
	ap = Fn10871(m, N)
	a = m.M
	if ap != 0 {
		g = ap
		goto j
	}
	e = 542
	f = c
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
S:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
X:
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
Y:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	o = P
	q = O
	ax = b + 56
	ay = 2
	goto T
U:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	d = az
	goto q
R:
	if aG < 2 {
		goto Z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH <= 1073741823 {
		goto aa
	}
	i = d
	goto h
Z:
	Q = 547
	R = 0
	r = Fn11145(m, d, R, R)
	a = m.M
	if r == R {
		e = Q
		f = d
		goto a
	}
	bu = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[142])))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aK == 0 {
		goto ab
	}
	bw = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l, aJ)
	a = m.M
	h = bw
ac:
	if h == 0 {
		goto v
	}
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	S = x
	y = d
	goto n
aa:
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	z = d
	T = d
	U = aI
	goto I
ab:
	bx = m.Env.PyObject_GetAttr(m, l, aJ)
	a = m.M
	h = bx
	goto ac
v:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if h == 0 {
		e = Q
		f = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		e = Q
		f = d
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = 547
	if aO != 0 {
		e = aP
		f = d
		goto a
	}
	aQ = aP
	aR = d
	aS = h
	goto p
}
func Fn11285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a1, b, a2, K, L, W, a3, a4, o, A, a5, a6, a7, B, X int32
	var q, Y, C, Z, a8, aa, ab, w, a9, D, ba, bb, bc, ac, ad, ae int32
	var bd, af, ag, ah, ai, aj, ak, al, c, am, be, E, bf, an, bg, ao int32
	var bh, bi, g, F, ap, bj, bk, aq, bl, ar, bm, bn, N, bo, as, O int32
	var bp, at, bq, br, e, bs, G, bt, au, bu, av, bv, bw, f, bx, aw int32
	var ax, ay, H, az, by, aA, aB, r, bz, bA, aC, aD, aE, aF, h, aG int32
	var aH, bB, x, bC, bD, bE, bF, bG, d, aI, aJ, aK, aL, bH, bI, P int32
	var bJ, bK, bL, bM, y, aM, aN, aO, bN, aP, bO, bP, aQ, bQ, Q, I int32
	var aR, bR, aS, bS, bT, R, i, j, k, l, n, aT, S, T, U, s int32
	var t, u, aU, aV, v, p, aW, aX, J, aY, aZ, z int32
	var bU, a0 int64
	_, _, _, _, _ = a7, a9, bc, bz, bQ
	V = 0
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	a2 = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == V {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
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
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 68110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 99017
	ba = m.G26
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, D+98397, b)
	a = m.M
b:
	al = m.G1
	Fn10864(m, al+68019, 2051, al+1359)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
d:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		z = p
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aY {
		z = p
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	if aZ != 0 {
		z = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = p
	goto c
e:
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		v = t
		p = u
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		v = t
		p = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = t
	p = u
	goto d
l:
	if S == 0 {
		v = T
		p = U
		goto d
	}
	s = S
	t = T
	u = U
	goto e
a:
	Fn10823(m, j)
	a = m.M
	Fn10823(m, l)
	a = m.M
	aT = m.G1
	Fn10864(m, aT+68019, n, aT+1359)
	a = m.M
	S = i
	T = k
	U = 0
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		E = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = be
u:
	bf = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[148])))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ao == 0 {
		goto v
	}
	bh = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, E, an)
	a = m.M
	g = bh
w:
	F = 0
	if g != 0 {
		goto x
	}
	ap = 0
	i = ap
	j = ap
	k = c
	l = F
	n = 2060
	goto a
n:
	ae = 0
	bd = *(*int32)(unsafe.Add(a, uint32(C)+152))
	af = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, C, ae)
	a = m.M
	if af != 0 {
		c = af
		goto m
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		aj = ag
		goto y
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	aj = ai
y:
	ak = 0
	i = ak
	j = ae
	k = aj
	l = ak
	n = 2051
	goto a
z:
	if o == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
f:
	Y = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[146])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[147])))
	if Z < 1 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if a8 != 12 {
		goto n
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[147]))) = ab
	w = *(*int32)(unsafe.Add(a, uint32(aa+985892+ab<<2)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	a9 = m.Env.PyObject_Init(m, w, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, w)
	a = m.M
	c = w
	goto m
i:
	if l2 != 1 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	q = B
	goto f
j:
	a3 = m.G1
	a4 = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, K, a3+68110)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 < 0 {
		goto z
	}
	if l2 != 0 {
		q = o
		goto f
	}
	if o != 0 {
		q = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 68110
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 99017
	a5 = m.G26
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, A+98397, b+32)
	a = m.M
	goto b
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = W + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto j
v:
	bi = m.Env.PyObject_GetAttr(m, E, an)
	a = m.M
	g = bi
	goto w
x:
	bj = m.G5
	if g == bj {
		goto C
	}
	bk = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[159])))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ar == 0 {
		goto D
	}
	bm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, g, aq)
	a = m.M
	N = bm
E:
	if N != 0 {
		S = g
		T = c
		U = N
		goto l
	}
	i = g
	j = 0
	k = c
	l = F
	n = 2062
	goto a
C:
	bo = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[149])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if at == 0 {
		goto F
	}
	bq = m.T0[at].(func(*base.Module, int32, int32) int32)(m, O, as)
	a = m.M
	e = bq
G:
	bs = m.G5
	G = 2063
	if e != 0 {
		goto H
	}
	i = bs
	j = 0
	k = c
	l = F
	n = G
	goto a
D:
	bn = m.Env.PyObject_GetAttr(m, g, aq)
	a = m.M
	N = bn
	goto E
F:
	br = m.Env.PyObject_GetAttr(m, O, as)
	a = m.M
	e = br
	goto G
H:
	bt = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[150])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if av == 0 {
		goto I
	}
	bv = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	f = bv
J:
	bx = m.G5
	if f == 0 {
		i = bx
		j = e
		k = c
		l = F
		n = G
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[151])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[152])))
	if az < 1 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if by != 20 {
		goto p
	}
	aA = m.G1
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[152]))) = aB
	r = *(*int32)(unsafe.Add(a, uint32(aA+985892+aB<<2)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(r))) = a0
	bz = m.Env.PyObject_Init(m, r, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, r)
	a = m.M
	h = r
K:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
M:
	bB = m.G2
	x = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[153])))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[154])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[155])))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[156])))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[157])))
	d = Fn11068(m, bC, bB+5987, bD, h, bE, bF, bG)
	a = m.M
	if d == 0 {
		y = h
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bI)
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if bH == P {
		goto N
	}
	bJ = m.G1
	bK = m.G39
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+51096)
	a = m.M
	bM = m.G5
	i = bM
	j = d
	k = c
	l = P
	n = G
	goto a
I:
	bw = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	f = bw
	goto J
h:
	i = R
	j = 0
	k = c
	l = f
	n = aM
	goto a
N:
	aQ = m.G5
	bQ = Fn10880(m, d, aQ, b+64)
	a = m.M
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(Q)
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == Q {
		i = aQ
		j = d
		k = c
		l = Q
		n = G
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = m.G5
	if 1073741823 < aR {
		s = bR
		t = c
		u = I
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	bS = m.G5
	if aS != 0 {
		s = bS
		t = c
		u = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bT = m.G5
	s = bT
	t = c
	u = I
	goto e
g:
	aM = 2063
	aN = m.G1
	Fn10864(m, aN+33934, aM, aN+1359)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	bN = m.G5
	if 1073741823 < aO {
		R = bN
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	bO = m.G5
	if aP != 0 {
		R = bO
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bP = m.G5
	R = bP
	goto h
p:
	bA = *(*int32)(unsafe.Add(a, uint32(H)+152))
	aC = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if aC != 0 {
		h = aC
		goto K
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		y = aD
		goto g
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	y = aF
	goto g
}
func Fn11783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aO, b, aP, D, E, J, aQ, aR, j, x, aS, aT, aU, y, K int32
	var c, L, N, aV, F, aW, r, O, z, aX, aY, aZ, P, Q, R, a0 int32
	var a1, a2, S, h, a3, a4, G, H, T, U, V, W, X, s, n, Y int32
	var Z, g, aa, ab, ac, ad, ae, a5, a6, af, a7, a8, a9, e, ba, bb int32
	var bc, bd, ag, ah, ai, aj, ak, al, be, bf, am, A, an, ao, ap, aq int32
	var d, ar, bg, bh, as, bi, bj, bk, f, bl, bm, bn, bo, at, au, av int32
	var aw, bp, bq, B, ax, ay, az, aA, k, aB, o, p, q, aC, t, u int32
	var v, aD, aE, aF, aG, aH, aI, l, i, aJ, aK, C, aL, aM, aN, w int32
	var br int64
	_, _ = aU, aZ
	I = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aP = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == I {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 52920
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 99017
	aX = m.G26
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, z+98397, b)
	a = m.M
a:
	aN = m.G1
	Fn11639(m, aN+52913, 306, aN+3007)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		w = i
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		w = i
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		w = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = i
	goto d
o:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if e == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if u == 0 {
		l = t
		i = v
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		l = t
		i = v
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		l = t
		i = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	i = v
	goto c
b:
	aC = m.G1
	Fn11639(m, aC+52913, q, aC+3007)
	a = m.M
	t = o
	u = p
	v = 0
	goto o
q:
	if aj != 0 {
		goto z
	}
	d = c
f:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = m.G23
	bh = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[164])))
	if ar == bg {
		goto A
	}
	bi = m.G18
	if ar != bi {
		goto B
	}
A:
	bj = Fn11784(m, g, as)
	a = m.M
	f = bj
C:
	if f != 0 {
		goto D
	}
	o = d
	p = 0
	q = 317
	goto b
g:
	ai = m.G1
	Fn11639(m, ai+52913, 309, ai+3007)
	a = m.M
	l = c
	i = 0
	goto c
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = m.G32
	if a3 == a4 {
		goto E
	}
	X = b + 68
	s = h
	n = 0
	Y = -2147483648
F:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	g = Fn11643(m, s, X, Y)
	a = m.M
	if n == Z {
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
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if g == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G23
	a6 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[165])))
	if ae == a5 {
		goto G
	}
	a7 = m.G18
	if ae != a7 {
		goto H
	}
G:
	a8 = Fn11784(m, g, af)
	a = m.M
	e = a8
I:
	if e != 0 {
		goto J
	}
	o = c
	p = 0
	q = 312
	goto b
K:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto L
	}
	a0 = m.G8
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, R, a1)
	a = m.M
	if a2 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	S = Fn11659(m, F)
	a = m.M
	if S == 0 {
		goto g
	}
	h = S
	goto h
M:
	if j == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
N:
	N = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[162])))
	F = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[163])))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aV, F, aW)
	a = m.M
	if r == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		h = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	h = r
	goto h
l:
	if l2 != 1 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	c = y
	goto j
m:
	aQ = m.G1
	aR = Fn11735(m, l3, l1+l2<<2, b+64, b+60, l2, D, aQ+52920)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR < 0 {
		goto M
	}
	if l2 != 0 {
		c = j
		goto j
	}
	if j != 0 {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 52920
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 99017
	aS = m.G26
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, x+98397, b+32)
	a = m.M
	goto a
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto m
E:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
Q:
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
R:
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
	X = b + 64
	s = G
	n = H
	Y = 1
	goto F
H:
	a9 = m.Env.PyObject_GetItem(m, g, af)
	a = m.M
	e = a9
	goto I
J:
	ba = m.G33
	if e == ba {
		goto t
	}
	bb = m.G34
	if e == bb {
		goto t
	}
	bc = m.G5
	if e != bc {
		goto S
	}
t:
	bd = m.G33
	aj = base.B2i32(e == bd)
	goto q
S:
	ag = 0
	ah = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ag <= ah {
		aj = ah
		goto q
	}
	o = c
	p = ag
	q = 313
	goto b
z:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	al = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	am = 0
	A = m.Env.PyObject_VectorcallMethod(m, bf, b+64, int32(-2147483645), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if A == 0 {
		o = c
		p = am
		q = 314
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		d = A
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		d = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = A
	goto f
B:
	bk = m.Env.PyObject_GetItem(m, g, as)
	a = m.M
	f = bk
	goto C
D:
	bl = m.G33
	if f == bl {
		goto v
	}
	bm = m.G34
	if f == bm {
		goto v
	}
	bn = m.G5
	if f != bn {
		goto U
	}
v:
	bo = m.G33
	au = base.B2i32(f == bo)
V:
	if au != 0 {
		goto W
	}
	k = d
k:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
X:
	t = k
	u = f
	v = k
	goto o
U:
	at = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= at {
		au = at
		goto V
	}
	o = d
	p = f
	q = 318
	goto b
W:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	B = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483645), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if B == 0 {
		o = d
		p = f
		q = 319
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		k = B
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		k = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = B
	goto k
}
