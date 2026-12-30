//go:build !arm64 && !amd64

package p123

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p122"
	"unsafe"
)

func Fn367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a3, p, b, a4, a5, C, W, a6, a7, a8, a9, X, ba, bb, k, t int32
	var bc, bd, Y, Z, D, aa, u, be, ab, ac, ad, v, ae, af, ag, E int32
	var ah, bf, ai, F, aj, ak, bg, bh, bi, bj, h, G, g, bk, al, bl int32
	var H, am, I, an, ao, J, K, ap, l, L, aq, ar, bm, bn, bo, N int32
	var as, c, O, w, at, au, av, bp, P, bq, q, aw, ax, br, bs, bt int32
	var ay, i, bu, az, aA, aB, bv, aC, bw, aD, bx, aE, by, bz, bA, r int32
	var aF, aG, bB, bC, bD, aH, bE, aI, n, aJ, aK, aL, aM, aN, Q, aO int32
	var bF, R, bG, bH, x, bI, bJ, s, o, aP, aQ, aR, y, aS, aT, aU int32
	var bK, aV, z, aW, aX, S, aY, bL, aZ, A, a0, a1, T, U, d, e int32
	var f, V, bM, a2, j, B int32
	var bN float64
	a3 = m.G0
	p = a3 - 16
	m.G0 = p
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		B = 0
	}
d:
	m.G0 = p + 16
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn275(m, l0)
	a = m.M
	B = j
	goto d
a:
	Fn233(m, f)
	a = m.M
	Fn233(m, d)
	a = m.M
	V = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bM == V {
		j = V
		goto b
	}
	a2 = m.G1
	Fn369(m)
	a = m.M
	Fn249(m, a2+21029, e, a2+3523)
	a = m.M
	j = V
	goto b
e:
	d = T
	e = U
	f = 0
	goto a
l:
	d = 0
	e = 125
	f = c
	goto a
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		aZ = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aY + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = bL
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	B = aZ
	goto d
m:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		aV = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aV = bK
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = aV
	goto d
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bF = m.G5
	if aO != bF {
		aR = N
		y = aO
		aS = c
		aT = O
		goto m
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bH
	x = 130
	bI = m.G9
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	s = Fn253(m, bJ, p+12, -2147483647)
	a = m.M
	if s == R {
		d = R
		e = x
		f = c
		goto a
	}
	o = 0
	Fn294(m, s, o, o, o)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		d = o
		e = x
		f = c
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		d = o
		e = x
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = o
	e = x
	f = c
	goto a
h:
	if Q == 0 {
		goto y
	}
	goto n
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		j = aL
		goto b
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	j = aN
	goto b
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	n = l
	goto c
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	if w == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	av = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[0])))
	P = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	bq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bp, P, bq)
	a = m.M
	if q == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		i = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aw + 1
	i = q
q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = Fn368(m, bu, i)
	a = m.M
	if 0 <= az {
		goto D
	}
	d = i
	e = 125
	f = c
	goto a
r:
	aq = m.T0[L].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aq != 0 {
		N = ap
		as = aq
		c = l
		O = L
		goto p
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		n = l
		goto c
	}
	bm = m.G25
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = Fn270(m, ar, bn)
	a = m.M
	if bo != 0 {
		goto B
	}
	d = 0
	e = 123
	f = l
	goto a
j:
	bk = m.G14
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if G != bk {
		goto E
	}
	if al <= h {
		n = g
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bl+h<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if am < 1073741824 {
		ao = am
		J = H
		goto s
	}
	K = H
t:
	N = h + 1
	as = K
	c = g
	O = 0
	goto p
k:
	if ag != 0 {
		ap = af
		l = v
		L = ag
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = af
	G = bj
	g = v
	goto j
F:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = bh
	y = bg
	aS = ac
	aT = bi
	goto m
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if l2 != 0 {
		goto G
	}
	d = ae
	e = 133
	f = v
	goto a
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	if l2 != 0 {
		goto F
	}
	d = ad
	e = 132
	f = ac
	goto a
v:
	a5 = m.G5
	if l2 == a5 {
		goto H
	}
	C = 0
	W = 121
	if l2 == C {
		T = C
		U = W
		goto e
	}
	a6 = m.G1
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+36591)
	a = m.M
	T = C
	U = W
	goto e
H:
	a9 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < X {
		goto I
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = X + 1
I:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = m.G14
	if t == bc {
		goto J
	}
	bd = m.G13
	if t != bd {
		goto K
	}
J:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		h = Y
		G = t
		g = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	h = Y
	G = t
	g = k
	goto j
K:
	D = 0
	aa = 123
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u == D {
		T = D
		U = aa
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(be)+112))
	if ab == 0 {
		d = D
		e = aa
		f = u
		goto a
	}
	ap = -1
	l = u
	L = ab
	goto r
G:
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		ai = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = bf
L:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(J))) = ao + 1
	K = J
	goto t
E:
	if al <= h {
		n = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g+h<<2+16)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		K = I
		goto t
	}
	ao = an
	J = I
	goto s
C:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto M
	}
	br = m.G22
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ax, bs)
	a = m.M
	if bt == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ay = Fn269(m, P)
	a = m.M
	if ay == 0 {
		goto l
	}
	i = ay
	goto q
D:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if az == 0 {
		goto N
	}
	bv = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aC {
		goto O
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aC + 1
O:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = m.G5
	if 1073741823 < aD {
		j = bx
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	by = m.G5
	if aE != 0 {
		j = by
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bz = m.G5
	j = bz
	goto b
N:
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	if r == aF {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bB = m.G26
	if aG == bB {
		bC = *(*int32)(unsafe.Add(a, uint32(r)+8))
		Q = bC & 1
		goto h
	}
	bD = m.G10
	if aG == bD {
		bN = *(*float64)(unsafe.Add(a, uint32(r)+8))
		Q = base.F64_eq(bN, float64(0))
		goto h
	}
	aH = 0
	bE = m.Env.PyObject_RichCompare(m, r, aF, int32(2))
	a = m.M
	aI = Fn363(m, bE)
	a = m.M
	if aH <= aI {
		Q = aI
		goto h
	}
	d = aH
	e = 128
	f = c
	goto a
}
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, H, aJ, I, w, x, J, y, K, aK, aL, L, o, N, z int32
	var aM, p, aN, aO, aP, q, O, P, r, Q, A, B, R, s, S, c int32
	var aQ, T, U, aR, C, aS, h, V, e, aT, W, X, Y, aU, aV, aW int32
	var t, Z, aa, ab, ac, aX, aY, aZ, ad, d, a0, a1, D, E, ae, af int32
	var ag, ah, f, i, ai, aj, j, ak, al, am, an, a2, a3, F, G, ao int32
	var ap, aq, ar, g, as, k, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, l, u, aE, aF, v, aG, aH, n int32
	var a4 int64
	_, _, _ = aP, aT, aW
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 56982
	aT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	W = e + 6745
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto z
	}
	X = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto B
	}
	Y = e + 27635
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, e+124861, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ab = m.G1
	Fn249(m, ab+56975, 326, ab+3523)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = l
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		n = l
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto b
c:
	aD = m.G1
	Fn249(m, aD+56975, 328, aD+3523)
	a = m.M
	l = 0
	goto o
h:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G12
	if a0 == a1 {
		goto D
	}
	f = 0
	i = d
	ai = b + 60
	aj = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	j = Fn253(m, i, ai, aj)
	a = m.M
	if f == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if j == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G12
	if a2 == a3 {
		goto F
	}
	g = 0
	as = b + 60
	k = c
	at = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	au = Fn253(m, k, as, at)
	a = m.M
	if g == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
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
	if au == 0 {
		goto c
	}
	l = au
	goto o
H:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto I
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, ac, aY)
	a = m.M
	if aZ == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ad = Fn269(m, C)
	a = m.M
	if ad == 0 {
		goto h
	}
	d = ad
	goto i
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
J:
	U = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	C = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aR, C, aS)
	a = m.M
	if h == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	d = h
	goto i
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto s
	case 1:
		goto K
	default:
		goto w
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aK = m.G1
	aL = Fn346(m, l3, l1+l2<<2, b+56, b+72, l2, w, aK+56982)
	a = m.M
	if aL < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		z = L
		goto L
	}
	o = *(*int32)(unsafe.Add(a, uint32(I)+8))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
L:
	if l2 != 0 {
		c = z
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		c = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 56982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+124861, b+32)
	a = m.M
	goto e
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto m
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		c = A
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(I)+8))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	c = s
	goto d
K:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	A = r
	goto s
x:
	W = e + 7219
	goto y
z:
	X = 1
	goto A
B:
	Y = e + 125320
	goto C
D:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
S:
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	f = E
	i = D
	ai = b + 56
	aj = 2
	goto E
F:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
V:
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
	g = G
	as = b + 56
	k = F
	at = 2
	goto G
}
func Fn955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, F, aH, w, x, G, y, H, aI, aJ, I, aK, J, aL, K int32
	var z, aM, o, aN, aO, aP, p, L, N, q, O, A, B, P, aQ, Q int32
	var aR, R, h, S, aS, aT, C, aU, i, T, g, aV, U, V, W, aW int32
	var aX, aY, r, X, Y, Z, aa, aZ, a0, a1, ab, c, a2, a3, s, e int32
	var ac, ad, ae, af, a4, ag, D, a5, ah, j, f, k, ai, aj, ak, d int32
	var al, am, an, ao, ap, aq, ar, a6, a7, as, at, E, au, av, aw, ax int32
	var ay, t, az, aA, aB, l, u, aC, aD, v, aE, aF, n int32
	var a8 int64
	_, _, _ = aP, aV, aY
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a8 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 66871
	aV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	U = g + 6745
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 1 {
		goto y
	}
	V = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	if l2 < 1 {
		goto A
	}
	W = g + 27635
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+124861, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Z = m.G1
	Fn911(m, Z+66849, 35, Z+4364)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = l
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		n = l
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto c
a:
	aB = m.G1
	Fn911(m, aB+66849, 47, aB+4364)
	a = m.M
	l = 0
	goto n
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G12
	if a2 != a3 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
D:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
E:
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	a4 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[11])))
	if ag == 0 {
		goto F
	}
	j = s
	f = ag
	k = e
	ai = b + 56
	aj = 1
G:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
H:
	d = m.Env.PyObject_Vectorcall(m, j, ai, aj, f)
	a = m.M
	if k == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if d == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	as = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	E = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		av = E
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
J:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if as == 0 {
		goto a
	}
	l = as
	goto n
K:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto L
	}
	aZ = m.G22
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, aa, a0)
	a = m.M
	if a1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ab = Fn908(m, C)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto h
d:
	S = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[10])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if i == 0 {
		goto K
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
	goto h
k:
	switch l2 + -1 {
	case 0:
		A = 0
		goto r
	case 1:
		goto M
	default:
		goto v
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
l:
	aI = m.G1
	aJ = Fn950(m, l3, l1+l2<<2, b+56, b+72, l2, w, aI+66871)
	a = m.M
	if aJ < 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I != 0 {
		z = I
		goto N
	}
	aK = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < J {
		goto O
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = J + 1
O:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	z = K
N:
	if l2 != 0 {
		h = z
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		h = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 66871
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, o+124861, b+32)
	a = m.M
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto l
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto m
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		h = A
		goto d
	}
	aQ = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto S
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
S:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	h = R
	goto d
M:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	A = q
	goto r
w:
	U = g + 7219
	goto x
y:
	V = 1
	goto z
A:
	W = g + 125320
	goto B
s:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	t = s
	goto s
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a5 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[11])))
	if ah == D {
		t = c
		goto s
	}
	j = c
	f = ah
	k = D
	ai = b + 60
	aj = -2147483648
	goto G
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, u, aB, i, v, I, aC, aD, w, J, x, y, z, K, L int32
	var A, N, B, aE, O, P, aF, aG, C, Q, D, R, aH, S, aI, aJ int32
	var T, aK, U, aL, V, j, aM, aN, W, aO, aP, aQ, aR, X, aS, aT int32
	var Y, Z, E, F, aU, aa, ab, G, c, d, aV, aW, aX, aY, ac, H int32
	var ad, aZ, e, a0, ae, a1, af, a2, ag, f, a3, ah, a4, k, ai, aj int32
	var ak, al, l, am, an, a5, n, ao, a6, ap, a7, a8, o, a9, ba, bb int32
	var g, p, bc, bd, be, q, aq, ar, r, as, at, s, au, av, t, aw int32
	var ax, ay, h int32
	var az, bf, bg int64
	_, _ = bb, be
	aA = m.G0
	b = aA - 128
	m.G0 = b
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	u = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	bf = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125320
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+124861, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ay = m.G1
	Fn1387(m, ay+71771, 200, ay+4222)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 71807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, p+124861, b+32)
	a = m.M
	goto b
s:
	g = d + 2
	goto a
t:
	g = d + 3
	goto a
e:
	a3 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ah {
		goto u
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah + 1
u:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	a5 = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		h = a5
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = m.G5
	if 1073741823 < ao {
		h = a6
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	a7 = m.G5
	if ap != 0 {
		h = a7
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a8 = m.G5
	h = a8
	goto d
k:
	if l2 != 1 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	aZ = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if e < 1073741824 {
		goto w
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
n:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
o:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = ag
	goto e
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if aD&4 == 0 {
		goto x
	}
	w = l2 << 2
	J = l1 + w
	x = b + 64 + w
	y = 0
y:
	z = y << 2
	K = *(*int32)(unsafe.Add(a, uint32(l3+16+z)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if L == 0 {
		goto z
	}
	A = b + 96 + w
	N = L
	B = x + 4
A:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if aE == K {
		goto B
	}
	O = 4
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if P != 0 {
		A = A + O
		N = P
		B = B + O
		goto A
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aF = m.G1
	aG = Fn1434(m, K, b+64, x, b+124, aF+71807)
	a = m.M
	switch aG + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto C
	}
p:
	S = y + 1
	if S != i {
		y = S
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T != 0 {
		j = T
		goto E
	}
	aK = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < U {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = U + 1
F:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	j = V
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < W {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = W + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ != 0 {
		goto I
	}
	aR = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < X {
		goto J
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = X + 1
J:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
I:
	if 0 < l2 {
		f = j
		goto e
	}
	Y = (1 - l2) & 3
	if Y == 0 {
		G = l2
		goto K
	}
	Z = Y
	E = b + 96 + l2<<2
	F = l2
L:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if aU == 0 {
		g = F
		goto a
	}
	aa = F + 1
	ab = Z + -1
	if ab != 0 {
		Z = ab
		E = E + 4
		F = aa
		goto L
	}
	G = aa
K:
	if uint32(l2+2) < 3 {
		f = j
		goto e
	}
	c = b + 96 + G<<2
	d = G
M:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV == 0 {
		g = d
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aW != 0 {
		goto N
	}
	g = d + 1
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto l
x:
	aI = m.G1
	aJ = Fn1435(m, l3, b+64, b+96, l2, i, aI+71807, 1)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto D
C:
	D = *(*int32)(unsafe.Add(a, uint32(J+z)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
P:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+aH<<2))) = D
	goto p
B:
	C = *(*int32)(unsafe.Add(a, uint32(J+z)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	goto p
N:
	aX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aX == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aY == 0 {
		goto t
	}
	ac = d + 4
	if ac != 1 {
		c = c + 16
		d = ac
		goto M
	}
	f = j
	goto e
R:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	if 1073741821 < e {
		goto o
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = e + 3
	goto o
w:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	if e != 1073741823 {
		goto R
	}
	goto n
	goto n
}
func Fn1446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, u, aB, i, v, I, aC, aD, w, J, x, y, z, K, L int32
	var A, N, B, aE, O, P, aF, aG, C, Q, D, R, aH, S, aI, aJ int32
	var T, aK, U, aL, V, j, aM, aN, W, aO, aP, aQ, aR, X, aS, aT int32
	var Y, Z, E, F, aU, aa, ab, G, c, d, aV, aW, aX, aY, ac, H int32
	var ad, aZ, e, a0, ae, a1, af, a2, ag, f, a3, ah, a4, k, ai, aj int32
	var ak, al, l, am, an, a5, n, ao, a6, ap, a7, a8, o, a9, ba, bb int32
	var g, p, bc, bd, be, q, aq, ar, r, as, at, s, au, av, t, aw int32
	var ax, ay, h int32
	var az, bf, bg int64
	_, _ = bb, be
	aA = m.G0
	b = aA - 128
	m.G0 = b
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	u = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	bf = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125320
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+124861, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ay = m.G1
	Fn1387(m, ay+71723, 265, ay+4222)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 71807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, p+124861, b+32)
	a = m.M
	goto b
s:
	g = d + 2
	goto a
t:
	g = d + 3
	goto a
e:
	a3 = m.G17
	ah = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ah {
		goto u
	}
	a4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah + 1
u:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	a5 = m.G17
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		h = a5
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = m.G17
	if 1073741823 < ao {
		h = a6
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	a7 = m.G17
	if ap != 0 {
		h = a7
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a8 = m.G17
	h = a8
	goto d
k:
	if l2 != 1 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	aZ = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if e < 1073741824 {
		goto w
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
n:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
o:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = ag
	goto e
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if aD&4 == 0 {
		goto x
	}
	w = l2 << 2
	J = l1 + w
	x = b + 64 + w
	y = 0
y:
	z = y << 2
	K = *(*int32)(unsafe.Add(a, uint32(l3+16+z)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if L == 0 {
		goto z
	}
	A = b + 96 + w
	N = L
	B = x + 4
A:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if aE == K {
		goto B
	}
	O = 4
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if P != 0 {
		A = A + O
		N = P
		B = B + O
		goto A
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aF = m.G1
	aG = Fn1434(m, K, b+64, x, b+124, aF+71807)
	a = m.M
	switch aG + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto C
	}
p:
	S = y + 1
	if S != i {
		y = S
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T != 0 {
		j = T
		goto E
	}
	aK = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < U {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = U + 1
F:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	j = V
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < W {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = W + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ != 0 {
		goto I
	}
	aR = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < X {
		goto J
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = X + 1
J:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
I:
	if 0 < l2 {
		f = j
		goto e
	}
	Y = (1 - l2) & 3
	if Y == 0 {
		G = l2
		goto K
	}
	Z = Y
	E = b + 96 + l2<<2
	F = l2
L:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if aU == 0 {
		g = F
		goto a
	}
	aa = F + 1
	ab = Z + -1
	if ab != 0 {
		Z = ab
		E = E + 4
		F = aa
		goto L
	}
	G = aa
K:
	if uint32(l2+2) < 3 {
		f = j
		goto e
	}
	c = b + 96 + G<<2
	d = G
M:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV == 0 {
		g = d
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aW != 0 {
		goto N
	}
	g = d + 1
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto l
x:
	aI = m.G1
	aJ = Fn1435(m, l3, b+64, b+96, l2, i, aI+71807, 1)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto D
C:
	D = *(*int32)(unsafe.Add(a, uint32(J+z)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
P:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+aH<<2))) = D
	goto p
B:
	C = *(*int32)(unsafe.Add(a, uint32(J+z)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	goto p
N:
	aX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aX == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aY == 0 {
		goto t
	}
	ac = d + 4
	if ac != 1 {
		c = c + 16
		d = ac
		goto M
	}
	f = j
	goto e
R:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	if 1073741821 < e {
		goto o
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = e + 3
	goto o
w:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	if e != 1073741823 {
		goto R
	}
	goto n
	goto n
}
func Fn1713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aP, b, aQ, y, z, K, aR, aS, j, A, L, B, N, k, aT int32
	var O, P, aU, aV, aW, Q, R, C, S, D, v, n, T, U, aX, E int32
	var aY, o, V, W, aZ, a0, a1, X, c, Y, a2, F, a3, p, Z, aa int32
	var a4, a5, a6, ab, d, a7, a8, G, H, ac, ad, ae, af, q, l, ag int32
	var ah, ai, e, aj, ak, al, am, a9, ba, w, g, an, ao, ap, aq, bb int32
	var ar, I, bc, as, at, h, r, s, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, i, f, aH, aI, aJ, aK, aL, t, x, aM, aN int32
	var aO, u int32
	var bd int64
	_ = aW
	J = 0
	aP = m.G0
	b = aP - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	aQ = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	if l3 == J {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto b
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 748
	aT = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	if -1 < l2 {
		goto y
	}
	O = k + 7219
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if -1 < l2 {
		goto A
	}
	P = k + 27635
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, k+124861, b)
	a = m.M
b:
	aO = m.G1
	Fn1615(m, aO+705, 82, aO+1428)
	a = m.M
	u = 0
c:
	m.G0 = b + 32
	return u
k:
	U = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[17])))
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aX, E, aY)
	a = m.M
	if o == 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		c = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
	c = o
l:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[17])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a2, F, a3)
	a = m.M
	if p == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		d = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	d = p
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G12
	if a7 == a8 {
		goto E
	}
	q = d
	l = 0
	ag = b + 28
	ah = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	ai = 0
	e = Fn1605(m, q, ag, ah, ai)
	a = m.M
	if l == ai {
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
	if e != 0 {
		goto G
	}
	i = c
	f = 0
d:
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
	if f == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	aL = m.G1
	Fn1615(m, aL+705, 87, aL+1428)
	a = m.M
	t = 0
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x == 0 {
		u = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		u = t
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		u = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	u = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	T = n
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
	n = v
	goto e
I:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= S {
		n = C
		goto e
	}
	D = S
	v = C
	goto g
J:
	if j == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	switch l2 {
	case 0:
		goto K
	case 1:
		goto I
	default:
		goto x
	}
j:
	aR = m.G1
	aS = Fn1701(m, l3, l1+l2<<2, b+24, b+20, l2, y, aR+748)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aS < 0 {
		goto J
	}
	if j != 0 {
		T = j
		goto k
	}
	A = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if L < 1073741824 {
		D = L
		v = A
		goto g
	}
	n = A
	goto e
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	goto j
K:
	B = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if N < 1073741824 {
		D = N
		v = B
		goto g
	}
	n = B
	goto e
y:
	O = k + 6745
	goto z
A:
	P = k + 125320
	goto B
C:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto M
	}
	aZ = m.G22
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, W, a0)
	a = m.M
	if a1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	X = Fn1618(m, E)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto l
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto p
	}
	a4 = m.G22
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, aa, a5)
	a = m.M
	if a6 != 0 {
		goto N
	}
	i = c
	f = 0
	goto d
p:
	ab = Fn1618(m, F)
	a = m.M
	if ab != 0 {
		d = ab
		goto m
	}
	i = c
	f = 0
	goto d
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
E:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
O:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	q = G
	l = H
	ag = b + 24
	ah = 2
	goto F
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G12
	if a9 != ba {
		goto Q
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
R:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ao + 1
S:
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	bb = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	if ar == 0 {
		goto T
	}
	at = b + 24
	h = ar
	r = w
	s = g
	au = 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
V:
	aw = m.Env.PyObject_Vectorcall(m, r, at, au, h)
	a = m.M
	if s == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if aw == 0 {
		goto a
	}
	t = aw
	goto H
T:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	i = w
	f = e
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	bc = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[20])))
	if as == I {
		i = c
		f = e
		goto d
	}
	at = b + 28
	h = as
	r = c
	s = I
	au = -2147483648
	goto U
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, az, b, aA, z, A, H, aB, aC, f, o, aD, aE, aF, p, I int32
	var c, q, aG, J, aH, K, aI, r, aJ, aK, aL, L, N, aM, O, B int32
	var aN, P, aO, Q, aP, aQ, R, aR, S, aS, T, aT, aU, U, k, aV int32
	var C, g, aW, V, D, W, E, X, aX, s, h, i, aY, Y, aZ, Z int32
	var a0, a1, d, aa, ab, l, ac, ad, ae, t, af, ag, ah, ai, aj, ak int32
	var a2, a3, a4, a5, a6, a7, a8, a9, F, al, ba, bb, bc, n, am, bd int32
	var an, ao, u, v, ap, aq, e, w, ar, as, x, at, au, av, j, aw int32
	var ax, ay, y int32
	var be int64
	_, _, _ = aF, aL, a6
	G = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aA = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	if l3 == G {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 100072
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 125320
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+124861, b+16)
	a = m.M
b:
	ay = m.G1
	Fn2861(m, ay+99978, 37, ay+2605)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
m:
	B = 42
	if O < 0 {
		e = B
		goto a
	}
	aN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[22])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if Q == 0 {
		goto r
	}
	aP = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, 0)
	a = m.M
	R = aP
s:
	if R < 0 {
		e = B
		goto a
	}
	aR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if T == 0 {
		goto t
	}
	aT = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, 0)
	a = m.M
	U = aT
u:
	if U < 0 {
		e = B
		goto a
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(k)+92))
	C = aV
v:
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	if g == 0 {
		goto w
	}
	aW = m.G5
	if g != aW {
		goto x
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if V != 0 {
		C = V
		goto v
	}
	D = 0
	s = D
	h = D
	i = D
y:
	aY = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[24])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Z == 0 {
		goto z
	}
	a0 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	d = a0
A:
	if d == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	if ab == 0 {
		goto B
	}
	l = m.T0[ab].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l != 0 {
		goto C
	}
	Fn2971(m)
	a = m.M
n:
	Fn2841(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a7 = m.G25
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn2972(m, k, a8)
	a = m.M
	if a9 != 0 {
		goto D
	}
	Fn2973(m, k, h, s, i)
	a = m.M
	e = 44
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	av = m.G1
	Fn2861(m, av+99978, e, av+2605)
	a = m.M
	j = 0
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		y = j
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		y = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = j
	goto e
E:
	aM = m.Env.PyObject_SetAttr(m, c, J, int32(0))
	a = m.M
	O = aM
	goto m
F:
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
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	aG = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[25])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if K == q {
		goto E
	}
	aI = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, c, J, 0)
	a = m.M
	O = aI
	goto m
k:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	c = p
	goto d
l:
	aB = m.G1
	aC = Fn2970(m, l3, l1+l2<<2, b+72, b+68, l2, z, aB+100072)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC < 0 {
		goto F
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 100072
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 125320
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124861, b+48)
	a = m.M
	goto b
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto l
r:
	aQ = m.Env.PyObject_SetAttr(m, c, P, int32(0))
	a = m.M
	R = aQ
	goto s
t:
	aU = m.Env.PyObject_SetAttr(m, c, S, int32(0))
	a = m.M
	U = aU
	goto u
x:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
H:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
I:
	aX = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	s = g
	h = E
	i = aX
	goto y
z:
	a1 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	d = a1
	goto A
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = m.G1
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, a3+36386, b)
	a = m.M
	goto n
C:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	if t == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		j = l
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		j = l
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		j = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = l
	goto c
D:
	F = m.G1
	Fn2861(m, F+99978, 44, F+2605)
	a = m.M
	Fn2974(m, k, b+88, b+92, b+84)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	n = Fn2853(m, bc, b+76, -2147483647)
	a = m.M
	if n == al {
		goto j
	}
	am = 0
	bd = m.G5
	Fn2895(m, n, am, am, bd)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2973(m, k, h, s, i)
	a = m.M
	v = 46
	if u == 0 {
		e = v
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		e = v
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = v
	goto a
}
func Fn3431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, j, B, p, C, q, D, r, ae, af, s, E, t int32
	var F, k, ag, ah, ai, u, aj, ak, G, v, w, H, al, I, J, x int32
	var e, f, am, an, ao, ap, K, g, c, L, aq, d, N, ar, O, P int32
	var Q, R, y, z, S, T, U, V, W, h, l, as, at, au, n, X int32
	var Y, o, Z, aa, ab, i int32
	var av int64
	_, _ = ai, au
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto i
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5848
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+124861, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ab = m.G1
	Fn3199(m, ab+5839, 395, ab+2677)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124861, b+32)
	a = m.M
	goto b
p:
	h = e + 2
	goto a
q:
	h = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
r:
	aq = m.G5
	d = m.Env.PyNumber_InPlacePower(m, c, g, aq)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn3199(m, N+5839, 397, N+2677)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ar
	z = c
t:
	if 1073741823 < y {
		goto g
	}
	S = y + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if g == 0 {
		i = d
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		i = d
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
k:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto v
	}
	x = I
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 72 + x<<2
w:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am == 0 {
		h = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if an != 0 {
		goto x
	}
	h = e + 1
	goto a
m:
	u = 0
	aj = m.G1
	ak = Fn3314(m, l3, B, b+56, u, b+72, l2, j, aj+5848, u)
	a = m.M
	if ak < u {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ae = m.G1
	af = Fn3314(m, l3, B, b+56, r, b+72, l2, j, ae+5848, r)
	a = m.M
	if af < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
x:
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ao == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ap == 0 {
		goto q
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto w
	}
	goto e
s:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	y = R
	z = d
	goto t
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aD, b, aE, x, y, J, z, aF, aG, h, q, aH, aI, aJ, r int32
	var K, n, aK, L, aL, N, aM, s, aN, aO, aP, O, P, aQ, c, Q int32
	var R, aR, aS, S, e, T, U, V, aT, W, X, aU, aV, aW, aX, Y int32
	var aY, Z, aa, A, ab, B, aZ, C, ac, ad, o, a0, d, ae, af, ag int32
	var ah, a1, a2, f, ai, aj, a3, a4, a5, a6, ak, al, am, an, ao, t int32
	var ap, aq, ar, as, at, a7, a8, a9, ba, bb, k, l, au, D, E, bc int32
	var F, G, H, av, u, v, aw, ax, i, j, ay, az, g, w, aA, aB int32
	var aC, p int32
	var bd int64
	var be float64
	_, _, _ = aJ, aP, bb
	I = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	aE = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	if l3 == I {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 50728
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 125320
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+124861, b+16)
	a = m.M
a:
	aC = m.G1
	Fn3457(m, aC+50678, 445, aC+4472)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
k:
	if c == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
z:
	R = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	S = 0
	e = m.Env.PyObject_VectorcallMethod(m, aS, b+72, int32(-2147483646), S)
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
	if e != 0 {
		goto A
	}
	k = S
	l = 449
b:
	au = m.G1
	Fn3457(m, au+50678, l, au+4472)
	a = m.M
	D = k
	E = 0
m:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	F = D
	G = E
	H = bc
B:
	if 1073741823 < H {
		goto n
	}
	av = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if e == 0 {
		i = F
		j = G
		goto e
	}
	u = F
	v = G
C:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		i = u
		j = v
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		i = u
		j = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = u
	j = v
e:
	if i == 0 {
		g = j
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		g = j
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		g = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = j
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		p = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		p = g
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		p = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = g
	goto c
D:
	aQ = m.Env.PyObject_GetAttr(m, n, L)
	a = m.M
	c = aQ
	goto k
E:
	if h == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aK = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[30])))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if N == 0 {
		goto D
	}
	aM = m.T0[N].(func(*base.Module, int32, int32) int32)(m, n, L)
	a = m.M
	c = aM
	goto k
i:
	if l2 != 1 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	n = r
	goto f
j:
	z = 0
	aF = m.G1
	aG = Fn3584(m, l3, l1+l2<<2, b+72, z, b+68, l2, x, aF+50728, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG < z {
		goto E
	}
	if l2 != 0 {
		n = h
		goto f
	}
	if h != 0 {
		n = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 50728
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 125320
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+124861, b+48)
	a = m.M
	goto a
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto j
o:
	D = d
	E = d
	goto m
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = m.G1
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, a8+65850, b)
	a = m.M
	k = 0
	l = 451
	goto b
H:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	at = m.G1
	Fn3457(m, at+50678, 453, at+4472)
	a = m.M
	D = d
	E = 0
	goto m
g:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= 1073741823 {
		goto I
	}
	u = t
	v = c
	goto C
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if B == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aZ == 0 {
		goto p
	}
	C = 0
	ac = 451
	ad = m.G5
	o = m.Env.PySlice_New(m, ad, e, ad)
	a = m.M
	if o == C {
		k = C
		l = ac
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if d == 0 {
		k = C
		l = ac
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
J:
	ah = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	f = m.Env.PyObject_VectorcallMethod(m, a2, b+72, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if f != 0 {
		goto K
	}
	k = d
	l = 453
	goto b
h:
	if A == 0 {
		t = V
		goto g
	}
	goto r
y:
	aa = m.G1
	Fn3457(m, aa+50678, 448, aa+4472)
	a = m.M
	g = 0
	goto d
A:
	V = 0
	aT = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[33])))
	if e == W {
		t = V
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = m.G26
	if X != aU {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aV&-6 != 10 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = base.B2i32(aW != 1)
	goto h
L:
	aX = m.G10
	if X == aX {
		be = *(*float64)(unsafe.Add(a, uint32(e)+8))
		A = base.F64_ne(be, float64(-1))
		goto h
	}
	Y = 0
	aY = m.Env.PyObject_RichCompare(m, e, W, int32(3))
	a = m.M
	Z = Fn3592(m, aY)
	a = m.M
	if Y <= Z {
		A = Z
		goto h
	}
	k = Y
	l = 450
	goto b
K:
	a3 = m.G18
	if f == a3 {
		goto u
	}
	a4 = m.G17
	if f == a4 {
		goto u
	}
	a5 = m.G5
	if f != a5 {
		goto M
	}
u:
	a6 = m.G18
	al = base.B2i32(f == a6)
N:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if al == 0 {
		t = d
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	goto o
M:
	ak = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ak < 0 {
		goto H
	}
	al = ak
	goto N
I:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	F = t
	G = c
	H = aq
	goto B
}
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, K, aB, t, L, B, N, C, O, D, aC, aD, E, P, F int32
	var Q, u, aE, aF, aG, G, aH, aI, R, H, I, S, aJ, T, U, J int32
	var n, o, aK, aL, aM, aN, V, e, W, f, aO, aP, aQ, X, aR, aS int32
	var Y, Z, aa, ab, ac, d, p, c, aT, aU, aV, aW, ad, ae, i, af int32
	var aX, ag, aY, ah, aZ, a0, j, ai, aj, ak, a1, a2, q, al, v, am int32
	var an, k, l, ao, h, g, ap, aq, w, ar, as, x, at, au, r, y int32
	var a3, a4, a5, z, av, aw, A, ax, ay, az, s int32
	var a6 int64
	_, _ = aG, a5
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a6 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto j
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 46028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, u+124861, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	az = m.G1
	Fn3457(m, az+45968, 504, az+4472)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 46028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, y+124861, b+32)
	a = m.M
	goto d
w:
	r = n + 2
	goto c
x:
	r = n + 3
	goto c
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[37])))
	aQ = m.Env.PyObject_HasAttrWithError(m, e, aP)
	a = m.M
	switch aQ + 1 {
	case 0:
		k = e
		l = 507
		goto a
	case 1:
		goto z
	default:
		d = e
	}
A:
	p = 509
	c = Fn3620(m, d, f)
	a = m.M
	if c == 0 {
		k = d
		l = p
		goto a
	}
	aT = m.G18
	if c == aT {
		goto l
	}
	aU = m.G17
	if c == aU {
		goto l
	}
	aV = m.G5
	if c != aV {
		goto B
	}
l:
	aW = m.G18
	ae = base.B2i32(c == aW)
C:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae != 0 {
		goto D
	}
	if 1073741823 < i {
		goto m
	}
	af = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aX = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[38])))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if ah == 0 {
		goto E
	}
	aZ = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	j = aZ
F:
	if j == 0 {
		k = d
		l = p
		goto a
	}
	ai = m.Env.PySequence_Contains(m, j, d)
	a = m.M
	if ai < 0 {
		v = j
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	a1 = m.G17
	a2 = m.G18
	if ai == 1 {
		goto G
	}
	q = a1
H:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		h = d
		g = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
	h = d
	g = q
b:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		s = g
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		s = g
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		s = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = g
	goto f
q:
	R = (2 - l2) & 3
	if R == 0 {
		J = l2
		goto I
	}
	H = l2
	I = b + 72 + l2<<2
	S = R
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if aJ == 0 {
		r = H
		goto c
	}
	T = H + 1
	U = S + -1
	if U != 0 {
		H = T
		I = I + 4
		S = U
		goto J
	}
	J = T
I:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = J
	o = b + 72 + J<<2
K:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK == 0 {
		r = n
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aL != 0 {
		goto L
	}
	r = n + 1
	goto c
t:
	G = 0
	aH = m.G1
	aI = Fn3584(m, l3, L, b+56, G, b+72, l2, t, aH+46028, G)
	a = m.M
	if aI < G {
		goto d
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aC = m.G1
	aD = Fn3584(m, l3, L, b+56, D, b+72, l2, t, aC+46028, D)
	a = m.M
	if aD < D {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto k
L:
	aM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aM == 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if aN == 0 {
		goto x
	}
	V = n + 4
	if V != 2 {
		n = V
		o = o + 16
		goto K
	}
	goto g
a:
	ao = m.G1
	Fn3457(m, ao+45968, l, ao+4472)
	a = m.M
	h = k
	g = 0
	goto b
z:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Y = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if Y == 0 {
		k = e
		l = 508
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	d = Y
	goto A
n:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		k = d
		l = p
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		k = d
		l = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = d
	l = p
	goto a
B:
	ad = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ad < 0 {
		v = c
		goto n
	}
	ae = ad
	goto C
D:
	if 1073741823 < i {
		h = d
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		h = d
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		h = d
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = d
	g = c
	goto b
E:
	a0 = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	j = a0
	goto F
G:
	q = a2
	goto H
}
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, E, aH, v, w, F, x, aI, aJ, G, aK, H, aL, I, y int32
	var aM, p, aN, aO, aP, q, J, K, z, L, aQ, N, aR, O, A, P int32
	var e, aS, B, aT, i, Q, r, aU, aV, aW, s, R, S, T, U, aX int32
	var aY, aZ, V, c, W, a0, f, X, a1, a2, d, Y, Z, aa, ab, ac int32
	var a3, ad, a4, ae, a5, a6, g, af, ag, a7, a8, C, D, ah, ai, aj int32
	var ak, h, j, al, am, an, ao, ap, aq, ar, as, at, au, k, l, av int32
	var aw, ax, ay, az, aA, aB, n, t, aC, aD, u, aE, aF, o int32
	var a9 int64
	_, _ = aP, aW
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a9 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 19590
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 125320
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, r+124861, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	T = m.G1
	Fn3457(m, T+19576, 725, T+4472)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = n
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		o = n
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = n
	goto c
a:
	aB = m.G1
	Fn3457(m, aB+19576, 727, aB+4472)
	a = m.M
	n = 0
	goto m
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	a0 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
	if f == 0 {
		ac = e
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
y:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[44])))
	d = m.Env.PyObject_VectorcallMethod(m, a2, b+56, int32(-2147483647), f)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if d != 0 {
		goto z
	}
	ac = 0
x:
	k = ac
	l = 0
A:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if l == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if k == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto C
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, U, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	V = Fn3476(m, B)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto g
i:
	P = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[41])))
	B = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if i == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	c = i
	goto g
k:
	if l2 != 1 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aQ = m.G18
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < N {
		goto E
	}
	aR = m.G18
	*(*int32)(unsafe.Add(a, uint32(aR))) = N + 1
E:
	O = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	A = O
	goto i
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
l:
	x = 0
	aI = m.G1
	aJ = Fn3584(m, l3, l1+l2<<2, b+56, x, b+72, l2, v, aI+19590, x)
	a = m.M
	if aJ < x {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		y = G
		goto F
	}
	aK = m.G18
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < H {
		goto G
	}
	aL = m.G18
	*(*int32)(unsafe.Add(a, uint32(aL))) = H + 1
G:
	I = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	y = I
F:
	if l2 != 0 {
		A = y
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		A = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 19590
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+124861, b+32)
	a = m.M
	goto d
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto l
z:
	a3 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[45])))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ae == 0 {
		goto I
	}
	a5 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	g = a5
J:
	if g != 0 {
		goto K
	}
	k = 0
	l = d
	goto A
I:
	a6 = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	g = a6
	goto J
K:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G12
	if a7 == a8 {
		goto L
	}
	h = 0
	j = c
	al = b + 60
	am = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	an = 0
	ao = Fn3468(m, j, al, am, an)
	a = m.M
	if h == an {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ao != 0 {
		n = ao
		goto m
	}
	goto a
L:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
N:
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ai + 1
O:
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
	h = D
	j = C
	al = b + 56
	am = 2
	goto M
}
func Fn4069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aM, b, F, G, i, aN, x, y, H, I, J, aO, K, aP, g int32
	var L, N, O, P, Q, R, S, T, U, V, r, W, s, aQ, aR, aS int32
	var j, aT, X, aU, Y, aV, aW, c, Z, aX, z, aY, o, aa, ab, aZ int32
	var a0, a1, ac, h, a2, a3, A, B, ad, ae, af, ag, p, ah, l, ai int32
	var aj, C, ak, al, am, an, k, d, ao, ap, a4, aq, a5, a6, D, ar int32
	var a7, a8, a9, ba, E, as, t, at, au, av, aw, ax, e, f, ay, az int32
	var aA, aB, aC, aD, aE, n, u, aF, aG, aH, aI, v, bb, bc, bd, aJ int32
	var aK, aL, q int32
	var be int64
	_, _ = aS, bd
	w = 0
	aM = m.G0
	b = aM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	F = 1
	if F < l2 {
		goto u
	}
	G = F
v:
	i = m.Env.PyTuple_FromArray(m, l1+4, G+-1)
	a = m.M
	if i == 0 {
		q = w
		goto c
	}
	aN = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto k
	}
	if l2 == 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
w:
	I = 1
	if l2 < I {
		goto y
	}
	J = I
z:
	aO = m.G1
	K = 0
	aP = Fn4020(m, l3, l1+l2<<2, b+56, 0, b+52, J, x, aO+53343, K)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP < K {
		goto A
	}
	if 0 < l2 {
		j = g
		goto e
	}
	L = (1 - l2) & 7
	if L == 0 {
		R = l2
		goto B
	}
	N = l2
	O = L
C:
	if g == 0 {
		goto l
	}
	P = N + 1
	Q = O + -1
	if Q != 0 {
		N = P
		O = Q
		goto C
	}
	R = P
B:
	if uint32(l2+6) < 7 {
		j = g
		goto e
	}
	S = R + -1
D:
	if g == 0 {
		goto l
	}
	T = S + 8
	if T != 0 {
		S = T
		goto D
	}
	j = g
e:
	aT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47])))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Y == 0 {
		goto E
	}
	aV = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, j, X)
	a = m.M
	c = aV
F:
	if c == 0 {
		goto d
	}
	Z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[48])))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[49])))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aX, z, aY)
	a = m.M
	if o == 0 {
		goto G
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		h = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	h = o
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = m.G12
	if a2 == a3 {
		goto H
	}
	p = h
	ah = b + 60
	l = 0
	ai = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	aj = 0
	C = Fn3935(m, p, ah, ai, aj)
	a = m.M
	if l == aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if C == 0 {
		goto g
	}
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k != 0 {
		goto J
	}
	e = C
	f = 0
b:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto o
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if e == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	aE = m.G1
	Fn3936(m, aE+53315, 201, aE+2454)
	a = m.M
	n = 0
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		q = n
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		q = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = n
c:
	m.G0 = b + 64
	return q
u:
	G = l2
	goto v
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aL = m.G1
	Fn3936(m, aL+53315, 195, aL+2454)
	a = m.M
	q = w
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 53343
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125320
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+124861, b+32)
	a = m.M
	goto a
k:
	if l2 < 1 {
		goto K
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	j = r
	goto e
y:
	J = l2
	goto z
A:
	if g == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 53343
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 125320
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+124861, b)
	a = m.M
	goto a
E:
	aW = m.Env.PyObject_GetAttr(m, j, X)
	a = m.M
	c = aW
	goto F
g:
	ax = 0
	e = ax
	f = ax
	goto b
G:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto M
	}
	aZ = m.G22
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, ab, a0)
	a = m.M
	if a1 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ac = Fn3943(m, z)
	a = m.M
	if ac == 0 {
		goto g
	}
	h = ac
	goto m
H:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
O:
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
	p = A
	ah = b + 56
	l = B
	ai = 2
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	d = m.Env.PyNumber_Add(m, k, i)
	a = m.M
	if d == 0 {
		e = 0
		f = k
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a4)+64))
	if aq == 0 {
		goto P
	}
	a5 = m.G1
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+12782)
	a = m.M
	if a6 == 0 {
		goto Q
	}
	e = d
	f = 0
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
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		n = t
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		n = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = t
	goto i
P:
	E = 0
	as = m.Env.PyObject_Call(m, c, d, E)
	a = m.M
	if as == E {
		e = d
		f = E
		goto b
	}
	t = as
	goto s
Q:
	D = 0
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, d, D)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ar != 0 {
		t = ar
		goto s
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 != 0 {
		e = d
		f = D
		goto b
	}
	a8 = m.G1
	a9 = m.G20
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+51519)
	a = m.M
	e = d
	f = D
	goto b
}
func Fn4073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aC, b, aD, z, A, I, B, aE, aF, g, r, aG, aH, aI, s int32
	var J, c, K, aJ, C, aK, o, L, t, aL, aM, aN, N, O, P, aO int32
	var aP, aQ, Q, e, aR, aS, D, E, R, S, T, U, V, p, l, W int32
	var X, n, Y, Z, aa, ab, aT, ac, aU, ad, aV, aW, d, ae, af, aX int32
	var aY, ag, h, ah, F, ai, aj, ak, G, i, u, al, am, v, aZ, a0 int32
	var an, ao, ap, aq, ar, as, w, x, at, au, j, k, av, aw, ax, ay int32
	var f, y, az, aA, aB, q int32
	var a1 int64
	_, _ = aI, aN
	H = 0
	aC = m.G0
	b = aC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aD = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == H {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 8056
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+124861, b)
	a = m.M
a:
	aB = m.G1
	Fn3936(m, aB+8028, 215, aB+2454)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		q = f
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		q = f
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		q = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = f
	goto c
d:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if j == 0 {
		f = k
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		f = k
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
e:
	au = m.G1
	Fn3936(m, au+8028, 218, au+2454)
	a = m.M
	f = 0
	goto b
f:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = m.G12
	if aR == aS {
		goto u
	}
	V = b + 60
	p = e
	l = 0
	W = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	X = 0
	n = Fn3935(m, p, V, W, X)
	a = m.M
	if l == X {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if n == 0 {
		goto e
	}
	aT = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[50])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ad == 0 {
		goto w
	}
	aV = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	d = aV
x:
	ae = 219
	if d != 0 {
		goto y
	}
	w = 0
	x = ae
h:
	at = m.G1
	Fn3936(m, at+8028, x, at+2454)
	a = m.M
	j = w
	k = 0
	goto d
z:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto A
	}
	aO = m.G22
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, P, aP)
	a = m.M
	if aQ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	Q = Fn3943(m, C)
	a = m.M
	if Q == 0 {
		goto e
	}
	e = Q
	goto f
B:
	if g == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	K = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[48])))
	C = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[49])))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, C, aK)
	a = m.M
	if o == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		e = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
	e = o
	goto f
k:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto i
l:
	B = 0
	aE = m.G1
	aF = Fn4020(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aE+8056, B)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aF < B {
		goto B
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 8056
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125320
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+124861, b+32)
	a = m.M
	goto a
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto l
u:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
E:
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
F:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	V = b + 56
	p = D
	l = E
	W = 2
	goto v
w:
	aW = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	d = aW
	goto x
y:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ag = 0
	h = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483646), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto j
	}
	F = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		aj = F
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai
H:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if h == 0 {
		w = ag
		x = ae
		goto h
	}
	G = 0
	i = Fn4052(m, h, G, G)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == G {
		goto I
	}
	if 1073741823 < u {
		goto p
	}
	al = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	am = Fn4022(m, n, i)
	a = m.M
	if 0 <= am {
		goto J
	}
	w = i
	x = 220
	goto h
K:
	w = i
	x = 221
	goto h
I:
	if 1073741823 < u {
		goto q
	}
	aq = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ar = m.G1
	Fn3936(m, ar+8028, 219, ar+2454)
	a = m.M
	as = 0
	j = as
	k = as
	goto d
J:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		goto L
	}
	if 1073741823 < v {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if an == 0 {
		goto K
	}
	j = i
	k = an
	goto d
L:
	if 1073741823 < v {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
N:
	j = i
	k = c
	goto d
}
func Fn5134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aB, b, J, o, K, x, L, y, N, z, O, aC, aD, A, P int32
	var B, Q, C, R, p, aE, aF, aG, aH, aI, S, T, D, E, aJ, F int32
	var G, f, g, aK, aL, aM, aN, U, aO, V, j, k, d, aP, W, aQ int32
	var aR, e, q, aS, aT, X, r, Y, aU, Z, aV, aa, aW, aX, c, ab int32
	var ac, aY, aZ, s, ad, H, ae, af, ag, ah, ai, aj, ak, al, am, h int32
	var an, i, ao, ap, aq, ar, as, at, l, t, a0, a1, a2, u, au, av int32
	var v, aw, ax, w, ay, az, aA, n int32
	var a3, a4 int64
	_, _ = aG, a2
	I = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == I {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 105548
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124861, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aA = m.G1
	Fn5020(m, aA+105368, 197, aA+1555)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 105548
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+124861, b+32)
	a = m.M
	goto c
v:
	l = g + 2
	goto b
w:
	l = g + 3
	goto b
x:
	l = l2 + E
	goto b
f:
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[54])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto y
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	e = aQ
z:
	q = 198
	if e == 0 {
		h = q
		goto a
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[55])))
	X = m.Env.PyObject_HasAttrWithError(m, e, aT)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == -1 {
		goto A
	}
	if 1073741823 < r {
		goto o
	}
	Y = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if X == 0 {
		goto i
	}
	aU = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[54])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if aa == 0 {
		goto B
	}
	aW = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	c = aW
C:
	ab = 199
	if c == 0 {
		h = ab
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, aZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto j
	}
	H = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		af = H
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto j
	}
	af = ae
E:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if s == 0 {
		h = ab
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto p
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
p:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if k == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if j == 0 {
		n = i
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		n = i
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = i
	goto e
r:
	S = 3
	T = l2 & S
	if T == S {
		G = l2
		goto F
	}
	D = b + 80 + l2<<2
	E = 0
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		goto x
	}
	F = E + 1
	if T^F != 3 {
		D = D + 4
		E = F
		goto G
	}
	G = l2 + F
F:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + G<<2
	g = G
H:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if aK == 0 {
		l = g
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aL != 0 {
		goto I
	}
	l = g + 1
	goto b
s:
	aH = m.G1
	aI = Fn5123(m, l3, K, b+64, b+80, l2, o, aH+105548)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto r
l:
	if l2 != 3 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aC = m.G1
	aD = Fn5123(m, l3, K, b+64, b+80, l2, o, aC+105548)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto r
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
I:
	aM = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aN == 0 {
		goto w
	}
	U = g + 4
	if U != 3 {
		f = f + 16
		g = U
		goto H
	}
	goto f
y:
	aR = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	e = aR
	goto z
a:
	an = m.G1
	Fn5020(m, an+105368, h, an+1555)
	a = m.M
	i = 0
	goto p
A:
	if 1073741823 < r {
		h = q
		goto a
	}
	am = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = q
	goto a
B:
	aX = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	c = aX
	goto C
}
func Fn5963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, o, I, x, J, y, K, aC, aD, z, L, A, N int32
	var p, aE, aF, aG, aH, aI, O, B, C, P, aJ, Q, R, D, j, k int32
	var aK, aL, aM, aN, S, aO, T, aP, f, aQ, U, aR, aS, d, V, aT int32
	var aU, e, W, X, Y, aV, aW, Z, aa, ab, aX, E, q, ac, c, aY int32
	var ad, aZ, a0, F, ae, a1, a2, a3, a4, G, af, r, ag, ah, ai, aj int32
	var g, h, ak, al, am, an, ao, ap, aq, i, s, ar, as, t, at, au int32
	var l, u, a5, a6, a7, v, av, aw, w, ax, ay, az, n int32
	var a8 int64
	_, _ = aG, a7
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto m
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 112295
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124861, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	az = m.G1
	Fn5700(m, az+112244, 485, az+3818)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 112295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+124861, b+32)
	a = m.M
	goto c
x:
	l = j + 2
	goto a
y:
	l = j + 3
	goto a
f:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[58])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if U == 0 {
		goto z
	}
	aR = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	d = aR
A:
	if d == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if e != 0 {
		goto C
	}
	Y = 0
	g = Y
	h = Y
b:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if h == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	aq = m.G1
	Fn5700(m, aq+112244, 485, aq+3818)
	a = m.M
	i = 0
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = i
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		n = i
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = i
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto D
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == 0 {
		l = B
		goto a
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto E
	}
	D = Q
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = D
	k = b + 72 + D<<2
F:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if aK == 0 {
		l = j
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aL != 0 {
		goto G
	}
	l = j + 1
	goto a
u:
	aH = m.G1
	aI = Fn5903(m, l3, I, b+56, b+72, l2, o, aH+112295)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aC = m.G1
	aD = Fn5903(m, l3, I, b+56, b+72, l2, o, aC+112295)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
G:
	aM = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aM == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aN == 0 {
		goto y
	}
	S = j + 4
	if S != 2 {
		j = S
		k = k + 16
		goto F
	}
	goto f
z:
	aS = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	d = aS
	goto A
C:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = m.G13
	if aV != aW {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z <= 1073741823 {
		goto M
	}
	c = e
l:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ad == 0 {
		goto N
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+12782)
	a = m.M
	if a0 == 0 {
		goto O
	}
	g = 0
	h = c
	goto b
r:
	if 1073741823 < E {
		c = q
		goto l
	}
	ac = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		c = q
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = q
	goto l
L:
	ab = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if ab != 0 {
		goto P
	}
	g = e
	h = 0
	goto b
M:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	E = aa
	q = e
	goto r
P:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aX
	q = ab
	goto r
s:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		i = r
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		i = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = r
	goto j
N:
	G = 0
	af = m.Env.PyObject_Call(m, d, c, G)
	a = m.M
	if af == G {
		g = G
		h = c
		goto b
	}
	r = af
	goto s
O:
	F = 0
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, c, F)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		r = ae
		goto s
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		g = F
		h = c
		goto b
	}
	a2 = m.G1
	a3 = m.G20
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+51519)
	a = m.M
	g = F
	h = c
	goto b
}
func Fn5973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, o, I, x, J, y, K, aC, aD, z, L, A, N int32
	var p, aE, aF, aG, aH, aI, O, B, C, P, aJ, Q, R, D, j, k int32
	var aK, aL, aM, aN, S, aO, T, aP, f, aQ, U, aR, aS, d, V, aT int32
	var aU, e, W, X, Y, aV, aW, Z, aa, ab, aX, E, q, ac, c, aY int32
	var ad, aZ, a0, F, ae, a1, a2, a3, a4, G, af, r, ag, ah, ai, aj int32
	var g, h, ak, al, am, an, ao, ap, aq, i, s, ar, as, t, at, au int32
	var l, u, a5, a6, a7, v, av, aw, w, ax, ay, az, n int32
	var a8 int64
	_, _ = aG, a7
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto m
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 112235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124861, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	az = m.G1
	Fn5700(m, az+112184, 499, az+3818)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 112235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+124861, b+32)
	a = m.M
	goto c
x:
	l = j + 2
	goto a
y:
	l = j + 3
	goto a
f:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[60])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if U == 0 {
		goto z
	}
	aR = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	d = aR
A:
	if d == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if e != 0 {
		goto C
	}
	Y = 0
	g = Y
	h = Y
b:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if h == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	aq = m.G1
	Fn5700(m, aq+112184, 499, aq+3818)
	a = m.M
	i = 0
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = i
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		n = i
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = i
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto D
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == 0 {
		l = B
		goto a
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto E
	}
	D = Q
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = D
	k = b + 72 + D<<2
F:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if aK == 0 {
		l = j
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aL != 0 {
		goto G
	}
	l = j + 1
	goto a
u:
	aH = m.G1
	aI = Fn5903(m, l3, I, b+56, b+72, l2, o, aH+112235)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aC = m.G1
	aD = Fn5903(m, l3, I, b+56, b+72, l2, o, aC+112235)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
G:
	aM = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aM == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aN == 0 {
		goto y
	}
	S = j + 4
	if S != 2 {
		j = S
		k = k + 16
		goto F
	}
	goto f
z:
	aS = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	d = aS
	goto A
C:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = m.G13
	if aV != aW {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z <= 1073741823 {
		goto M
	}
	c = e
l:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ad == 0 {
		goto N
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+12782)
	a = m.M
	if a0 == 0 {
		goto O
	}
	g = 0
	h = c
	goto b
r:
	if 1073741823 < E {
		c = q
		goto l
	}
	ac = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		c = q
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = q
	goto l
L:
	ab = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if ab != 0 {
		goto P
	}
	g = e
	h = 0
	goto b
M:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	E = aa
	q = e
	goto r
P:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aX
	q = ab
	goto r
s:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		i = r
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		i = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = r
	goto j
N:
	G = 0
	af = m.Env.PyObject_Call(m, d, c, G)
	a = m.M
	if af == G {
		g = G
		h = c
		goto b
	}
	r = af
	goto s
O:
	F = 0
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, c, F)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		r = ae
		goto s
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		g = F
		h = c
		goto b
	}
	a2 = m.G1
	a3 = m.G20
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+51519)
	a = m.M
	g = F
	h = c
	goto b
}
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, G, aF, p, H, x, I, y, J, aG, aH, z, K, A, L int32
	var q, aI, aJ, aK, aL, aM, N, B, C, O, aN, P, Q, D, g, h int32
	var aO, aP, aQ, aR, R, c, S, aS, T, aT, E, aU, i, U, V, aV int32
	var aW, aX, W, d, aY, X, aZ, Y, a0, a1, e, Z, aa, ab, a2, a3 int32
	var ac, j, ad, ae, a4, a5, af, ag, ah, ai, aj, ak, al, am, k, l int32
	var an, ao, ap, aq, ar, as, at, F, au, r, s, av, aw, f, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	H = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 117071
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124861, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn5700(m, aD+117020, 505, aD+3818)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 117071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b+32)
	a = m.M
	goto b
z:
	n = g + 2
	goto a
A:
	n = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[62])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[63])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto D
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = a0
E:
	if e == 0 {
		am = d
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = 0
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483646), ac)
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
	if j == 0 {
		k = ac
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if af != 0 {
		r = af
		s = c
		goto G
	}
f:
	at = m.G1
	Fn5700(m, at+117020, 505, at+3818)
	a = m.M
	F = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == F {
		f = F
		goto h
	}
	r = F
	s = au
G:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		f = r
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = r
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto d
t:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto I
	}
	D = P
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 56 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		n = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto K
	}
	n = g + 1
	goto a
w:
	aL = m.G1
	aM = Fn5903(m, l3, H, b+64, b+56, l2, p, aL+117071)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aG = m.G1
	aH = Fn5903(m, l3, H, b+64, b+56, l2, p, aG+117071)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto A
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto J
	}
	goto e
p:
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
	if k == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
m:
	k = am
	l = 0
	goto p
v:
	am = 0
	goto m
C:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn5703(m, E)
	a = m.M
	if W == 0 {
		goto v
	}
	d = W
	goto l
D:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = a1
	goto E
}
func Fn5978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, G, aF, p, H, x, I, y, J, aG, aH, z, K, A, L int32
	var q, aI, aJ, aK, aL, aM, N, B, C, O, aN, P, Q, D, g, h int32
	var aO, aP, aQ, aR, R, c, S, aS, T, aT, E, aU, i, U, V, aV int32
	var aW, aX, W, d, aY, X, aZ, Y, a0, a1, e, Z, aa, ab, a2, a3 int32
	var ac, j, ad, ae, a4, a5, af, ag, ah, ai, aj, ak, al, am, k, l int32
	var an, ao, ap, aq, ar, as, at, F, au, r, s, av, aw, f, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	H = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 116605
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124861, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn5700(m, aD+116554, 506, aD+3818)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 116605
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b+32)
	a = m.M
	goto b
z:
	n = g + 2
	goto a
A:
	n = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[62])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[66])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto D
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = a0
E:
	if e == 0 {
		am = d
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = 0
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483646), ac)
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
	if j == 0 {
		k = ac
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if af != 0 {
		r = af
		s = c
		goto G
	}
f:
	at = m.G1
	Fn5700(m, at+116554, 506, at+3818)
	a = m.M
	F = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == F {
		f = F
		goto h
	}
	r = F
	s = au
G:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		f = r
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = r
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto d
t:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto I
	}
	D = P
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 56 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		n = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto K
	}
	n = g + 1
	goto a
w:
	aL = m.G1
	aM = Fn5903(m, l3, H, b+64, b+56, l2, p, aL+116605)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aG = m.G1
	aH = Fn5903(m, l3, H, b+64, b+56, l2, p, aG+116605)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto A
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto J
	}
	goto e
p:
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
	if k == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
m:
	k = am
	l = 0
	goto p
v:
	am = 0
	goto m
C:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn5703(m, E)
	a = m.M
	if W == 0 {
		goto v
	}
	d = W
	goto l
D:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = a1
	goto E
}
func Fn5979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, G, aF, p, H, x, I, y, J, aG, aH, z, K, A, L int32
	var q, aI, aJ, aK, aL, aM, N, B, C, O, aN, P, Q, D, g, h int32
	var aO, aP, aQ, aR, R, c, S, aS, T, aT, E, aU, i, U, V, aV int32
	var aW, aX, W, d, aY, X, aZ, Y, a0, a1, e, Z, aa, ab, a2, a3 int32
	var ac, j, ad, ae, a4, a5, af, ag, ah, ai, aj, ak, al, am, k, l int32
	var an, ao, ap, aq, ar, as, at, F, au, r, s, av, aw, f, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	H = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 115785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124861, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn5700(m, aD+115734, 507, aD+3818)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 115785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b+32)
	a = m.M
	goto b
z:
	n = g + 2
	goto a
A:
	n = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[62])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[67])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto D
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = a0
E:
	if e == 0 {
		am = d
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = 0
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483646), ac)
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
	if j == 0 {
		k = ac
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if af != 0 {
		r = af
		s = c
		goto G
	}
f:
	at = m.G1
	Fn5700(m, at+115734, 507, at+3818)
	a = m.M
	F = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == F {
		f = F
		goto h
	}
	r = F
	s = au
G:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		f = r
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = r
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto d
t:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto I
	}
	D = P
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 56 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		n = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto K
	}
	n = g + 1
	goto a
w:
	aL = m.G1
	aM = Fn5903(m, l3, H, b+64, b+56, l2, p, aL+115785)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aG = m.G1
	aH = Fn5903(m, l3, H, b+64, b+56, l2, p, aG+115785)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto A
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto J
	}
	goto e
p:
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
	if k == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
m:
	k = am
	l = 0
	goto p
v:
	am = 0
	goto m
C:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn5703(m, E)
	a = m.M
	if W == 0 {
		goto v
	}
	d = W
	goto l
D:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = a1
	goto E
}
func Fn5980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, G, aF, p, H, x, I, y, J, aG, aH, z, K, A, L int32
	var q, aI, aJ, aK, aL, aM, N, B, C, O, aN, P, Q, D, g, h int32
	var aO, aP, aQ, aR, R, c, S, aS, T, aT, E, aU, i, U, V, aV int32
	var aW, aX, W, d, aY, X, aZ, Y, a0, a1, e, Z, aa, ab, a2, a3 int32
	var ac, j, ad, ae, a4, a5, af, ag, ah, ai, aj, ak, al, am, k, l int32
	var an, ao, ap, aq, ar, as, at, F, au, r, s, av, aw, f, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	H = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 114843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27635
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124861, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aD = m.G1
	Fn5700(m, aD+114792, 508, aD+3818)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 114843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124861, b+32)
	a = m.M
	goto b
z:
	n = g + 2
	goto a
A:
	n = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[62])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[68])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto D
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = a0
E:
	if e == 0 {
		am = d
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = 0
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+64, int32(-2147483646), ac)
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
	if j == 0 {
		k = ac
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if af != 0 {
		r = af
		s = c
		goto G
	}
f:
	at = m.G1
	Fn5700(m, at+114792, 508, at+3818)
	a = m.M
	F = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == F {
		f = F
		goto h
	}
	r = F
	s = au
G:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		f = r
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = r
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		o = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = f
	goto d
t:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 56 + l2<<2
	O = N
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto I
	}
	D = P
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 56 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		n = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto K
	}
	n = g + 1
	goto a
w:
	aL = m.G1
	aM = Fn5903(m, l3, H, b+64, b+56, l2, p, aL+114843)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aG = m.G1
	aH = Fn5903(m, l3, H, b+64, b+56, l2, p, aG+114843)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto A
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto J
	}
	goto e
p:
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
	if k == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
m:
	k = am
	l = 0
	goto p
v:
	am = 0
	goto m
C:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn5703(m, E)
	a = m.M
	if W == 0 {
		goto v
	}
	d = W
	goto l
D:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = a1
	goto E
}
func Fn5988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, o, I, x, J, y, K, aC, aD, z, L, A, N int32
	var p, aE, aF, aG, aH, aI, O, B, C, P, aJ, Q, R, D, j, k int32
	var aK, aL, aM, aN, S, aO, T, aP, f, aQ, U, aR, aS, d, V, aT int32
	var aU, e, W, X, Y, aV, aW, Z, aa, ab, aX, E, q, ac, c, aY int32
	var ad, aZ, a0, F, ae, a1, a2, a3, a4, G, af, r, ag, ah, ai, aj int32
	var g, h, ak, al, am, an, ao, ap, aq, i, s, ar, as, t, at, au int32
	var l, u, a5, a6, a7, v, av, aw, w, ax, ay, az, n int32
	var a8 int64
	_, _ = aG, a7
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto m
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 116545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124861, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	az = m.G1
	Fn5700(m, az+116494, 524, az+3818)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 116545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27635
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+124861, b+32)
	a = m.M
	goto c
x:
	l = j + 2
	goto a
y:
	l = j + 3
	goto a
f:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[69])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if U == 0 {
		goto z
	}
	aR = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	d = aR
A:
	if d == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if e != 0 {
		goto C
	}
	Y = 0
	g = Y
	h = Y
b:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if h == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	aq = m.G1
	Fn5700(m, aq+116494, 524, aq+3818)
	a = m.M
	i = 0
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = i
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		n = i
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = i
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto D
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == 0 {
		l = B
		goto a
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto E
	}
	D = Q
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = D
	k = b + 72 + D<<2
F:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if aK == 0 {
		l = j
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aL != 0 {
		goto G
	}
	l = j + 1
	goto a
u:
	aH = m.G1
	aI = Fn5903(m, l3, I, b+56, b+72, l2, o, aH+116545)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aC = m.G1
	aD = Fn5903(m, l3, I, b+56, b+72, l2, o, aC+116545)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
G:
	aM = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aM == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aN == 0 {
		goto y
	}
	S = j + 4
	if S != 2 {
		j = S
		k = k + 16
		goto F
	}
	goto f
z:
	aS = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	d = aS
	goto A
C:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = m.G13
	if aV != aW {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z <= 1073741823 {
		goto M
	}
	c = e
l:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ad == 0 {
		goto N
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+12782)
	a = m.M
	if a0 == 0 {
		goto O
	}
	g = 0
	h = c
	goto b
r:
	if 1073741823 < E {
		c = q
		goto l
	}
	ac = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		c = q
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = q
	goto l
L:
	ab = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if ab != 0 {
		goto P
	}
	g = e
	h = 0
	goto b
M:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	E = aa
	q = e
	goto r
P:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aX
	q = ab
	goto r
s:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		i = r
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		i = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = r
	goto j
N:
	G = 0
	af = m.Env.PyObject_Call(m, d, c, G)
	a = m.M
	if af == G {
		g = G
		h = c
		goto b
	}
	r = af
	goto s
O:
	F = 0
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, c, F)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		r = ae
		goto s
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		g = F
		h = c
		goto b
	}
	a2 = m.G1
	a3 = m.G20
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+51519)
	a = m.M
	g = F
	h = c
	goto b
}
func Fn6370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ay, b, az, x, y, E, aA, aB, g, s, aC, aD, aE, t, F int32
	var i, G, h, H, aF, aG, aH, u, aI, aJ, aK, I, J, K, aL, aM int32
	var L, f, N, O, aN, aO, aP, aQ, P, Q, j, aR, aS, c, z, R int32
	var aT, aU, aV, aW, aX, aY, d, S, T, aZ, a0, a1, U, k, V, W int32
	var a2, a3, A, B, X, Y, Z, aa, l, ab, C, ac, a4, a5, n, ad int32
	var ae, af, ag, ah, ai, aj, ak, o, al, am, v, an, ao, e, ap, aq int32
	var ar, as, at, p, q, au, av, w, aw, ax, r int32
	var a6 int64
	_, _, _, _ = aE, aH, aK, aV
	D = 0
	ay = m.G0
	b = ay - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	az = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	if l3 == D {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 73150
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+124861, b+32)
	a = m.M
b:
	ap = m.G1
	Fn6245(m, ap+73084, 330, ap+3732)
	a = m.M
	r = 0
c:
	m.G0 = b + 128
	return r
h:
	if p == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		r = q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		r = q
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto c
i:
	at = m.G1
	Fn6245(m, at+73084, as, at+3732)
	a = m.M
	p = ar
	q = 0
	goto h
j:
	ar = aq
	as = 331
	goto i
t:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	L = 0
	f = m.Env.PyObject_VectorcallMethod(m, aM, b+112, int32(-2147483646), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if f == 0 {
		aq = L
		goto j
	}
	aN = m.G18
	if f == aN {
		goto l
	}
	aO = m.G17
	if f == aO {
		goto l
	}
	aP = m.G5
	if f != aP {
		goto v
	}
l:
	aQ = m.G18
	Q = base.B2i32(f == aQ)
w:
	if Q == 0 {
		goto x
	}
	j = 333
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[72])))
	c = Fn6236(m, aS)
	a = m.M
	if c == 0 {
		e = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if z != 0 {
		goto y
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 64401
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, R+62705, b+16)
	a = m.M
	o = 0
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	v = 335
	if o == 0 {
		e = v
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		e = v
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = v
a:
	ar = f
	as = e
	goto i
A:
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if h != 0 {
		goto t
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 48537
	aF = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, H+62705, b)
	a = m.M
	aq = 0
	goto j
f:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	i = t
	goto e
g:
	aA = m.G1
	aB = Fn6341(m, l3, l1+l2<<2, b+112, b+96, l2, x, aA+73150)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB < 0 {
		goto A
	}
	if l2 != 0 {
		i = g
		goto e
	}
	if g != 0 {
		i = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 73150
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 125320
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+124861, b+64)
	a = m.M
	goto b
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	goto g
v:
	P = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= P {
		Q = P
		goto w
	}
	e = 332
	goto a
x:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
D:
	p = f
	q = i
	goto h
y:
	aW = m.G5
	if z != aW {
		d = z
		goto E
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[73])))
	d = aY
E:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
F:
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Fn6364(m, b+112, 3, a1+13, U<<25>>31+int32(uint32(U)>>2)&7)
	a = m.M
	if k == 0 {
		o = d
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G12
	if a2 == a3 {
		goto G
	}
	l = c
	ab = b + 104
	C = 0
	ac = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	n = Fn6238(m, l, ab, ac, 0)
	a = m.M
	Fn6225(m, C)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		e = j
		goto a
	}
	ah = 0
	Fn6282(m, n, ah, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		e = j
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = j
	goto a
G:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
I:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
J:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	l = A
	ab = b + 100
	C = B
	ac = 3
	goto H
}
func Fn7009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, O, aK, n, w, P, x, Q, aL, aM, y, R, z, A, B int32
	var S, T, C, U, D, aN, V, W, aO, aP, E, X, F, Y, aQ, Z int32
	var aR, aS, aa, G, H, ab, aT, ac, ad, I, f, g, aU, aV, aW, aX int32
	var ae, J, af, K, ag, o, aY, aZ, a0, ah, p, L, N, ai, a1, aj int32
	var ak, d, a2, a3, al, am, an, ao, c, ap, aq, ar, a4, h, a5, a6 int32
	var a7, a8, a9, q, as, at, i, au, av, aw, ax, ay, az, e, r, aA int32
	var aB, s, aC, aD, j, t, ba, bb, bc, u, aE, aF, v, aG, aH, aI int32
	var k int32
	var bd, l int64
	_, _, _ = a0, a2, bc
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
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
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86229
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+124861, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aI = m.G1
	Fn6885(m, aI+86189, 62, aI+2570)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 86229
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+124861, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	ah = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[79])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[80])))
	if ai < 1 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a1 != 40 {
		goto m
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[80]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+1014404+ak<<2)+864))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	a2 = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ap {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ap + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
v:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	a4 = m.G2
	h = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	q = Fn6998(m, a5, a4+3751, a6, c, a7, a8, a9)
	a = m.M
	if q == ar {
		i = c
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		e = q
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = q
		az = c
		goto n
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		k = e
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		k = e
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
j:
	if l2 != 2 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto e
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if aM&4 == 0 {
		goto y
	}
	y = l2 << 2
	R = l1 + y
	z = b + 64 + y
	A = 0
z:
	B = A << 2
	S = *(*int32)(unsafe.Add(a, uint32(l3+16+B)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if T == 0 {
		goto A
	}
	C = z + 4
	U = T
	D = b + 80 + y
B:
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	if aN == S {
		goto C
	}
	V = 4
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W != 0 {
		C = C + V
		U = W
		D = D + V
		goto B
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aO = m.G1
	aP = Fn6992(m, S, b+64, z, b+92, aO+86229)
	a = m.M
	switch aP + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto D
	}
o:
	Z = A + 1
	if Z != n {
		A = Z
		goto z
	}
E:
	if 1 < l2 {
		goto e
	}
	aa = (2 - l2) & 3
	if aa == 0 {
		I = l2
		goto F
	}
	G = l2
	H = b + 80 + l2<<2
	ab = aa
G:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if aT == 0 {
		j = G
		goto a
	}
	ac = G + 1
	ad = ab + -1
	if ad != 0 {
		G = ac
		H = H + 4
		ab = ad
		goto G
	}
	I = ac
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = I
	g = b + 80 + I<<2
H:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU == 0 {
		j = f
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aV != 0 {
		goto I
	}
	j = f + 1
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto k
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto l
y:
	aR = m.G1
	aS = Fn6993(m, l3, b+64, b+80, l2, n, aR+86229, 1)
	a = m.M
	if aS < 0 {
		goto b
	}
	goto E
D:
	F = *(*int32)(unsafe.Add(a, uint32(R+B)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+aQ<<2))) = F
	goto o
C:
	E = *(*int32)(unsafe.Add(a, uint32(R+B)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	goto o
I:
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aW == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aX == 0 {
		goto s
	}
	ae = f + 4
	if ae != 2 {
		f = ae
		g = g + 16
		goto H
	}
	goto e
n:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	e = ay
	goto f
h:
	au = m.G1
	Fn6885(m, au+86189, 62, au+2570)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		e = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	ax = 0
	if aw != 0 {
		e = ax
		goto f
	}
	ay = ax
	az = i
	goto n
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	al = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if al != 0 {
		c = al
		goto t
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto h
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto h
}
func Fn7014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, az, b, aA, z, A, J, aB, K, aC, l, r, aD, aE, aF, s int32
	var L, k, aG, N, aH, O, aI, t, aJ, aK, aL, P, Q, aM, n, o int32
	var d, R, S, T, B, aN, U, V, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, u, W, aZ, v, C, X, c, a0, Y, a1, Z, a2, a3 int32
	var f, aa, a4, ab, a5, ac, a6, a7, D, ad, a8, a9, ba, bb, E, ae int32
	var e, af, ag, F, bc, ah, ai, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, w, bo, x, G, aj, g, ak, bp, bq, al, br, bs, H, am int32
	var an, ao, ap, aq, ar, as, at, au, h, i, j, av, p, y, aw, ax int32
	var ay, q int32
	var bt int64
	_, _ = aF, aL
	I = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aA = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == I {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+124861, b)
	a = m.M
b:
	ay = m.G1
	Fn6885(m, ay+98640, 86, ay+2570)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
i:
	o = 0
	if n == o {
		h = o
		i = o
		j = o
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	d = Fn6891(m, n, b+64|4, -2147483648)
	a = m.M
	if d != 0 {
		goto u
	}
	R = 0
	h = n
	i = R
	j = R
a:
	Fn6864(m, h)
	a = m.M
	Fn6864(m, i)
	a = m.M
	Fn6864(m, j)
	a = m.M
	av = m.G1
	Fn6885(m, av+98640, 87, av+2570)
	a = m.M
	p = o
v:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		q = p
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		q = p
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = p
	goto c
w:
	aM = m.Env.PyObject_GetAttr(m, k, N)
	a = m.M
	n = aM
	goto i
x:
	if l == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
d:
	aG = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[87])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if O == 0 {
		goto w
	}
	aI = m.T0[O].(func(*base.Module, int32, int32) int32)(m, k, N)
	a = m.M
	n = aI
	goto i
g:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	k = s
	goto d
h:
	aB = m.G1
	K = 0
	aC = Fn6991(m, l3, l1+l2<<2, b+64, b+60, l2, z, aB+99445, K)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC < K {
		goto x
	}
	if l2 != 0 {
		k = l
		goto d
	}
	if l != 0 {
		k = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125320
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124861, b+32)
	a = m.M
	goto b
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto h
u:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = m.G27
	if B != aN {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= 1073741823 {
		goto B
	}
	c = d
e:
	a0 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[89])))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Z == 0 {
		goto C
	}
	a2 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, k, Y)
	a = m.M
	f = a2
D:
	if f != 0 {
		goto E
	}
	aa = 0
	h = c
	i = aa
	j = aa
	goto a
k:
	if 1073741823 < C {
		c = v
		goto e
	}
	X = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		c = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = v
	goto e
A:
	aO = m.G26
	if B != aO {
		goto F
	}
	aP = m.G26
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = aR
l:
	if u != 0 {
		goto G
	}
	W = 0
	h = W
	i = d
	j = W
	goto a
B:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	v = d
	C = V
	goto k
F:
	aS = m.G10
	if B == aS {
		aT = m.G10
		aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
		aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = aV
		goto l
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[88])))
	aY = m.Env.PyObject_Format(m, d, aX)
	a = m.M
	u = aY
	goto l
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	v = u
	C = aZ
	goto k
C:
	a3 = m.Env.PyObject_GetAttr(m, k, Y)
	a = m.M
	f = a3
	goto D
E:
	a4 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[90])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+64))
	if ac == 0 {
		goto H
	}
	a6 = m.G1
	a7 = m.Env.Py_EnterRecursiveCall(m, a6+12782)
	a = m.M
	if a7 == 0 {
		goto I
	}
	h = c
	i = f
	j = 0
	goto a
m:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G27
	if F != bc {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah <= 1073741823 {
		goto K
	}
	g = e
f:
	ak = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = 2
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	an = 25
	ao = 31
	ap = 7
	aq = Fn7005(m, b+64, 4, br+bs+H, am<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(am)>>(uint(H)%32))&ap|(al<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(al)>>(uint(H)%32))&ap))
	a = m.M
	if aq != 0 {
		goto L
	}
	h = c
	i = g
	j = 0
	goto a
H:
	E = 0
	ae = m.Env.PyObject_Call(m, f, ab, E)
	a = m.M
	if ae == E {
		h = c
		i = f
		j = E
		goto a
	}
	e = ae
	goto m
I:
	D = 0
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, f, ab, D)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ad != 0 {
		e = ad
		goto m
	}
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 != 0 {
		h = c
		i = f
		j = D
		goto a
	}
	a9 = m.G1
	ba = m.G20
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+51519)
	a = m.M
	h = c
	i = f
	j = D
	goto a
o:
	if 1073741823 < G {
		g = x
		goto f
	}
	aj = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		g = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = x
	goto f
J:
	bd = m.G26
	if F != bd {
		goto M
	}
	be = m.G26
	bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = bg
p:
	if w != 0 {
		goto N
	}
	h = c
	i = 0
	j = e
	goto a
K:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	x = e
	G = ai
	goto o
M:
	bh = m.G10
	if F == bh {
		bi = m.G10
		bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
		bk = m.T0[bj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		w = bk
		goto p
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[88])))
	bn = m.Env.PyObject_Format(m, e, bm)
	a = m.M
	w = bn
	goto p
N:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	x = w
	G = bo
	goto o
L:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	p = aq
	goto v
}
func Fn7160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, v, aG, w, x, J, y, K, z, L, A, N, aH, aI, O int32
	var aJ, i, P, f, aK, B, aL, C, aM, j, Q, D, E, R, F, S int32
	var G, T, aN, k, U, g, aO, V, W, aP, aQ, aR, d, aS, X, Y int32
	var Z, c, aT, aa, aU, aV, ab, ac, aW, ad, aX, ae, aY, aZ, af, a0 int32
	var ag, a1, ah, a2, a3, ai, aj, ak, al, H, am, e, l, an, ao, n int32
	var ap, aq, o, ar, as, p, at, au, I, q, a4, a5, a6, r, av, aw int32
	var s, ax, ay, t, az, aA, u, aB, aC, aD, h int32
	var aE, a7, a8 int64
	_, _, _ = aO, aR, a6
	aF = m.G0
	b = aF - 112
	m.G0 = b
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	v = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	a7 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	aO = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto v
	}
	V = g + 6745
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 3 {
		goto x
	}
	W = 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+124861, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aD = m.G1
	Fn7104(m, aD+91329, 73, aD+3592)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+124861, b+32)
	a = m.M
	goto d
a:
	aS = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[97])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if aa == 0 {
		goto z
	}
	aU = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, X, Z)
	a = m.M
	ab = aU
A:
	ac = 0
	if ac <= ab {
		goto B
	}
	H = 79
q:
	am = m.G1
	Fn7104(m, am+91329, H, am+3592)
	a = m.M
	e = ac
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		h = e
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		h = e
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = e
	goto c
l:
	switch l2 + -3 {
	case 0:
		D = 0
		goto s
	case 1:
		goto C
	default:
		goto u
	}
m:
	aH = m.G1
	aI = Fn7149(m, l3, l1+l2<<2, b+64, b+96, l2, w, aH+94045)
	a = m.M
	if aI < 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O != 0 {
		f = O
		goto D
	}
	aJ = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[96])))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	f = i
D:
	if 2 < uint32(l2) {
		d = f
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aK != 0 {
		goto F
	}
	I = l2
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto o
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto p
F:
	B = l2 + 1
	if B == 3 {
		d = f
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aL == 0 {
		I = B
		goto h
	}
	C = l2 + 2
	if C == 3 {
		d = f
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aM == 0 {
		I = C
		goto h
	}
	d = f
	goto a
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if D != 0 {
		d = D
		goto a
	}
	aN = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[96])))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	d = k
	goto a
C:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	D = j
	goto s
v:
	V = g + 7219
	goto w
x:
	W = 3
	goto y
z:
	aV = m.Env.PyObject_SetAttr(m, c, X, Z)
	a = m.M
	ab = aV
	goto A
B:
	aW = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[98])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if ae == 0 {
		goto P
	}
	aY = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, Y)
	a = m.M
	af = aY
Q:
	if 0 <= af {
		goto R
	}
	H = 80
	goto q
P:
	aZ = m.Env.PyObject_SetAttr(m, c, ad, Y)
	a = m.M
	af = aZ
	goto Q
R:
	a0 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[99])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if ah == 0 {
		goto S
	}
	a2 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, d)
	a = m.M
	ai = a2
T:
	if 0 <= ai {
		goto U
	}
	H = 81
	goto q
S:
	a3 = m.Env.PyObject_SetAttr(m, c, ag, d)
	a = m.M
	ai = a3
	goto T
U:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		e = aj
		goto r
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	e = al
	goto r
}
func Fn7443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, F, aA, n, G, t, H, u, I, v, aB, aC, w, J, x int32
	var K, o, aD, aE, aF, y, aG, aH, L, z, A, N, aI, O, P, B int32
	var h, i, aJ, aK, aL, aM, Q, aN, R, j, c, aO, S, aP, aQ, e int32
	var T, aR, aS, f, U, C, V, W, X, Y, aT, aU, d, Z, aa, aV int32
	var aW, aX, aY, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, D, aZ, p, E, ap, g, aq, ar, as, at, k, q, a0, a1, a2 int32
	var r, au, av, s, aw, ax, ay, l int32
	var a3 int64
	_, _ = aF, a2
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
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
	G = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 9255
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124861, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ay = m.G1
	Fn7353(m, ay+9218, 198, ay+2057)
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
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 9255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27635
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+124861, b+32)
	a = m.M
	goto b
x:
	k = h + 2
	goto a
y:
	k = h + 3
	goto a
e:
	aN = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[102])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if S == 0 {
		goto z
	}
	aP = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aP
A:
	if e == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto h
	}
	C = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		W = C
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto h
	}
	W = V
C:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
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
	if d == 0 {
		goto E
	}
	aV = m.G18
	if d == aV {
		goto n
	}
	aW = m.G17
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto F
	}
n:
	aY = m.G18
	ac = base.B2i32(d == aY)
G:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if ac != 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if af <= 1073741823 {
		goto I
	}
	g = f
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if j == 0 {
		l = g
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		l = g
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = g
	goto d
q:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto J
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
K:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == 0 {
		k = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto K
	}
	B = O
J:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = B
	i = b + 72 + B<<2
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ == 0 {
		k = h
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aK != 0 {
		goto M
	}
	k = h + 1
	goto a
u:
	y = 0
	aG = m.G1
	aH = Fn7404(m, l3, G, b+56, y, b+72, l2, n, aG+9255, y)
	a = m.M
	if aH < y {
		goto b
	}
	goto q
j:
	if l2 != 2 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	aB = m.G1
	aC = Fn7404(m, l3, G, b+56, v, b+72, l2, n, aB+9255, v)
	a = m.M
	if aC < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
M:
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aM == 0 {
		goto y
	}
	Q = h + 4
	if Q != 2 {
		h = Q
		i = i + 16
		goto L
	}
	goto e
z:
	aQ = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aQ
	goto A
r:
	if 1073741823 < E {
		g = p
		goto f
	}
	ap = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		g = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	goto f
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	p = D
	E = aZ
	goto r
s:
	D = 0
	goto i
E:
	ao = m.G1
	Fn7353(m, ao+9218, 203, ao+2057)
	a = m.M
	goto s
l:
	an = m.G1
	Fn7353(m, an+9218, 202, an+2057)
	a = m.M
	g = 0
	goto f
R:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	am = m.G1
	Fn7353(m, am+9218, 203, am+2057)
	a = m.M
	goto s
F:
	ab = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ab < 0 {
		goto R
	}
	ac = ab
	goto G
H:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		D = ah
		goto i
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	D = aj
	goto i
I:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	p = f
	E = ag
	goto r
}
func Fn7610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aF, b, aG, w, x, J, aH, aI, h, r, aJ, aK, aL, s, K int32
	var i, L, aM, y, aN, l, N, t, aO, aP, aQ, O, P, Q, aR, aS int32
	var aT, R, S, e, aU, T, aV, U, aW, aX, f, u, V, aY, aZ, z int32
	var A, W, X, Y, Z, n, aa, j, ab, c, ac, ad, ae, af, ag, a0 int32
	var a1, a2, a3, ah, ai, aj, ak, B, a4, a5, g, a6, a7, C, D, al int32
	var am, an, ao, o, ap, E, aq, a8, a9, p, ar, as, F, at, au, av int32
	var aw, ax, ay, az, aA, aB, G, H, d, aC, k, v, aD, aE, q int32
	var ba int64
	_, _ = aL, aQ
	I = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aG = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == I {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 53018
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+124861, b)
	a = m.M
b:
	S = m.G1
	Fn7487(m, S+52987, 251, S+1676)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		q = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		q = k
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		q = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = k
	goto c
a:
	aC = m.G1
	Fn7487(m, aC+52987, d, aC+1676)
	a = m.M
	k = 0
	goto d
e:
	aU = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[108])))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if U == 0 {
		goto u
	}
	aW = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	f = aW
v:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto w
	}
	if 1073741823 < u {
		goto k
	}
	V = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aZ = m.G12
	if aY == aZ {
		goto x
	}
	n = f
	aa = b + 60
	j = 0
	ab = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = Fn7484(m, n, aa, ab)
	a = m.M
	if j == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	ag = 252
	if c == 0 {
		d = ag
		goto a
	}
	a0 = m.G18
	if c == a0 {
		goto m
	}
	a1 = m.G17
	if c == a1 {
		goto m
	}
	a2 = m.G5
	if c != a2 {
		goto z
	}
m:
	a3 = m.G18
	ai = base.B2i32(c == a3)
A:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if ai != 0 {
		goto B
	}
	B = 253
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[109])))
	g = Fn7483(m, a5)
	a = m.M
	if g == 0 {
		d = B
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = m.G12
	if a6 == a7 {
		goto C
	}
	o = g
	ap = b + 60
	E = 0
	aq = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	p = Fn7484(m, o, ap, aq)
	a = m.M
	Fn7470(m, E)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if p == 0 {
		d = B
		goto a
	}
	F = 0
	Fn7520(m, p, F, F, F)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		d = B
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	av = 253
	if au == 0 {
		G = av
		H = p
		goto g
	}
	d = av
	goto a
E:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto p
	}
	aR = m.G22
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Q, aS)
	a = m.M
	if aT != 0 {
		goto F
	}
	d = 252
	goto a
G:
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
h:
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[106])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[107])))
	aN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aM, y, aN)
	a = m.M
	if l == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	e = l
	goto e
i:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	i = s
	goto h
j:
	aH = m.G1
	aI = Fn7579(m, l3, l1+l2<<2, b+56, b+52, l2, w, aH+53018)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI < 0 {
		goto G
	}
	if l2 != 0 {
		i = h
		goto h
	}
	if h != 0 {
		i = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 53018
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125320
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+124861, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto j
p:
	R = Fn7494(m, y)
	a = m.M
	if R != 0 {
		e = R
		goto e
	}
	d = 252
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
u:
	aX = m.Env.PyObject_GetAttr(m, e, T)
	a = m.M
	f = aX
	goto v
g:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = G
	goto a
w:
	if u <= 1073741823 {
		goto J
	}
	d = 252
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
K:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
L:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	n = z
	aa = b + 56
	j = A
	ab = 2
	goto y
M:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = ag
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	az = 252
	if ay == 0 {
		G = az
		H = c
		goto g
	}
	d = az
	goto a
z:
	ah = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ah < 0 {
		goto M
	}
	ai = ah
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		k = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
	k = i
	goto d
C:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
N:
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
O:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	o = C
	ap = b + 56
	E = D
	aq = 2
	goto D
J:
	aA = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	aB = 252
	if aA != 0 {
		d = aB
		goto a
	}
	G = aB
	H = e
	goto g
}
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, F, aA, n, G, u, H, v, I, aB, aC, w, J, x, K int32
	var o, aD, aE, aF, aG, aH, L, y, z, N, aI, O, P, A, f, g int32
	var aJ, aK, aL, aM, Q, i, j, d, aN, aO, aP, R, S, T, p, B int32
	var aQ, aR, aS, U, V, aT, aU, c, W, X, C, Y, D, Z, aV, e int32
	var aa, aW, aX, q, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, E int32
	var am, an, ao, ap, h, aq, ar, as, at, k, r, aY, aZ, a0, s, au int32
	var av, t, aw, ax, ay, l int32
	var a1 int64
	_, _ = aF, a0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124861, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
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
g:
	ay = m.G1
	Fn8221(m, ay+89388, 137, ay+1717)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+124861, b+32)
	a = m.M
	goto c
v:
	k = f + 2
	goto b
w:
	k = f + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto x
	}
	aN = m.G1
	aO = m.G6
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+51400)
	a = m.M
a:
	ap = m.G1
	Fn8221(m, ap+89388, 138, ap+1717)
	a = m.M
	h = 0
k:
	if j == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		l = h
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		l = h
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = h
	goto e
l:
	L = (2 - l2) & 3
	if L == 0 {
		A = l2
		goto y
	}
	y = l2
	z = b + 56 + l2<<2
	N = L
z:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI == 0 {
		k = y
		goto b
	}
	O = y + 1
	P = N + -1
	if P != 0 {
		y = O
		z = z + 4
		N = P
		goto z
	}
	A = O
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = A
	g = b + 56 + A<<2
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		k = f
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aK != 0 {
		goto B
	}
	k = f + 1
	goto b
s:
	aG = m.G1
	aH = Fn8266(m, l3, G, b+64, b+56, l2, n, aG+94045)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	aB = m.G1
	aC = Fn8266(m, l3, G, b+64, b+56, l2, n, aB+94045)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto j
B:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aM == 0 {
		goto w
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto A
	}
	goto f
x:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	S = b + 68
	T = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[113])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	if B != aQ {
		goto H
	}
	U = 24
I:
	V = *(*int32)(unsafe.Add(a, uint32(p+U)))
	if V == 0 {
		goto m
	}
	aT = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, S, -2147483646, 0)
	a = m.M
	c = aT
J:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		D = C
		goto K
	}
	Y = C + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	D = Y
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[116])))
	if e == 0 {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
M:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[117])))
	q = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483646), e)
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
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		h = aj
		goto k
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	h = al
	goto k
m:
	aU = m.Env.PyObject_VectorcallDict(m, p, S, int32(-2147483646), int32(0))
	a = m.M
	c = aU
	goto J
H:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aR&8 == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)+28))
	U = aS
	goto I
L:
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		an = E
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto a
	}
	an = am
N:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn8275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, F, aA, n, G, u, H, v, I, aB, aC, w, J, x, K int32
	var o, aD, aE, aF, aG, aH, L, y, z, N, aI, O, P, A, f, g int32
	var aJ, aK, aL, aM, Q, i, j, d, aN, aO, aP, R, S, T, p, B int32
	var aQ, aR, aS, U, V, aT, aU, c, W, X, C, Y, D, Z, aV, e int32
	var aa, aW, aX, q, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, E int32
	var am, an, ao, ap, h, aq, ar, as, at, k, r, aY, aZ, a0, s, au int32
	var av, t, aw, ax, ay, l int32
	var a1 int64
	_, _ = aF, a0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124861, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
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
g:
	ay = m.G1
	Fn8221(m, ay+89627, 148, ay+1717)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+124861, b+32)
	a = m.M
	goto c
v:
	k = f + 2
	goto b
w:
	k = f + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto x
	}
	aN = m.G1
	aO = m.G6
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+51400)
	a = m.M
a:
	ap = m.G1
	Fn8221(m, ap+89627, 149, ap+1717)
	a = m.M
	h = 0
k:
	if j == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		l = h
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		l = h
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = h
	goto e
l:
	L = (2 - l2) & 3
	if L == 0 {
		A = l2
		goto y
	}
	y = l2
	z = b + 56 + l2<<2
	N = L
z:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI == 0 {
		k = y
		goto b
	}
	O = y + 1
	P = N + -1
	if P != 0 {
		y = O
		z = z + 4
		N = P
		goto z
	}
	A = O
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = A
	g = b + 56 + A<<2
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		k = f
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aK != 0 {
		goto B
	}
	k = f + 1
	goto b
s:
	aG = m.G1
	aH = Fn8266(m, l3, G, b+64, b+56, l2, n, aG+94045)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	aB = m.G1
	aC = Fn8266(m, l3, G, b+64, b+56, l2, n, aB+94045)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto j
B:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aM == 0 {
		goto w
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto A
	}
	goto f
x:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	S = b + 68
	T = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[113])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	if B != aQ {
		goto H
	}
	U = 24
I:
	V = *(*int32)(unsafe.Add(a, uint32(p+U)))
	if V == 0 {
		goto m
	}
	aT = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, S, -2147483646, 0)
	a = m.M
	c = aT
J:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		D = C
		goto K
	}
	Y = C + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	D = Y
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[116])))
	if e == 0 {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
M:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[117])))
	q = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483646), e)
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
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		h = aj
		goto k
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	h = al
	goto k
m:
	aU = m.Env.PyObject_VectorcallDict(m, p, S, int32(-2147483646), int32(0))
	a = m.M
	c = aU
	goto J
H:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aR&8 == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)+28))
	U = aS
	goto I
L:
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		an = E
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto a
	}
	an = am
N:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn8276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, F, aA, n, G, u, H, v, I, aB, aC, w, J, x, K int32
	var o, aD, aE, aF, aG, aH, L, y, z, N, aI, O, P, A, f, g int32
	var aJ, aK, aL, aM, Q, i, j, d, aN, aO, aP, R, S, T, p, B int32
	var aQ, aR, aS, U, V, aT, aU, c, W, X, C, Y, D, Z, aV, e int32
	var aa, aW, aX, q, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, E int32
	var am, an, ao, ap, h, aq, ar, as, at, k, r, aY, aZ, a0, s, au int32
	var av, t, aw, ax, ay, l int32
	var a1 int64
	_, _ = aF, a0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124861, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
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
g:
	ay = m.G1
	Fn8221(m, ay+93773, 159, ay+1717)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+124861, b+32)
	a = m.M
	goto c
v:
	k = f + 2
	goto b
w:
	k = f + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto x
	}
	aN = m.G1
	aO = m.G6
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+51400)
	a = m.M
a:
	ap = m.G1
	Fn8221(m, ap+93773, 160, ap+1717)
	a = m.M
	h = 0
k:
	if j == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		l = h
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		l = h
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = h
	goto e
l:
	L = (2 - l2) & 3
	if L == 0 {
		A = l2
		goto y
	}
	y = l2
	z = b + 56 + l2<<2
	N = L
z:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if aI == 0 {
		k = y
		goto b
	}
	O = y + 1
	P = N + -1
	if P != 0 {
		y = O
		z = z + 4
		N = P
		goto z
	}
	A = O
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = A
	g = b + 56 + A<<2
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		k = f
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aK != 0 {
		goto B
	}
	k = f + 1
	goto b
s:
	aG = m.G1
	aH = Fn8266(m, l3, G, b+64, b+56, l2, n, aG+94045)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	aB = m.G1
	aC = Fn8266(m, l3, G, b+64, b+56, l2, n, aB+94045)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto j
B:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aM == 0 {
		goto w
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto A
	}
	goto f
x:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	S = b + 68
	T = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[113])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	if B != aQ {
		goto H
	}
	U = 24
I:
	V = *(*int32)(unsafe.Add(a, uint32(p+U)))
	if V == 0 {
		goto m
	}
	aT = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, S, -2147483646, 0)
	a = m.M
	c = aT
J:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		D = C
		goto K
	}
	Y = C + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	D = Y
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[116])))
	if e == 0 {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
M:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[117])))
	q = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483646), e)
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
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		h = aj
		goto k
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	h = al
	goto k
m:
	aU = m.Env.PyObject_VectorcallDict(m, p, S, int32(-2147483646), int32(0))
	a = m.M
	c = aU
	goto J
H:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if aR&8 == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)+28))
	U = aS
	goto I
L:
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		an = E
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto a
	}
	an = am
N:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn8285(m *base.Module) int32 {
	a := m.M
	var O, b, j, P, Q, l, n, R, o, k, S, T, p, f, U, V int32
	var W, X, Y, q, h, Z, aa, ab, r, s, ac, t, c, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, u, v int32
	var aK, w, e, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, x int32
	var aX, aY, y, z, aZ, A, g, a0, a1, a2, a3, B, C, D, d, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, E, F, bv, G, H, I int32
	var i, bw, bx, by, J, K, bz, L, N int32
	var bA, bB, bC, bD int64
	O = m.G0
	b = O - 144
	m.G0 = b
	j = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124]))) = o
	if o == 0 {
		goto a
	}
	k = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	r = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	bA = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bA
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	u = m.Env.PyTuple_FromArray(m, b, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	x = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178]))) = x
	if x == 0 {
		goto a
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = m.G1
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[179]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181]))) = A
	if A == 0 {
		goto a
	}
	g = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	B = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[187]))) = D
	if D == 0 {
		goto a
	}
	d = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	bC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bC
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu
	E = m.Env.PyTuple_FromArray(m, b, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[197]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[201]))) = L
	if L != 0 {
		N = 0
		goto b
	}
a:
	N = -1
b:
	m.G0 = b + 144
	return N
}
func Fn8494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aK, b, aL, F, G, O, H, aM, aN, i, w, aO, aP, aQ, x int32
	var P, c, aR, Q, aS, R, aT, y, aU, aV, aW, S, T, aX, e, aY int32
	var aZ, a0, a1, U, V, W, X, Y, a2, Z, a3, aa, a4, a5, I, ab int32
	var a6, J, a7, s, ac, ad, a8, a9, ba, ae, d, bb, af, bc, ag, bd int32
	var be, z, t, A, f, bf, bg, ah, bh, ai, bi, bj, j, aj, bk, ak int32
	var al, g, am, an, K, ao, ap, aq, ar, bl, bm, bn, bo, n, as, at int32
	var au, av, aw, B, C, D, E, o, u, p, q, r, ax, ay, az, aA int32
	var aB, aC, aD, aE, h, aF, L, aG, k, l, aH, aI, aJ, v int32
	var bp int64
	_, _ = aQ, aW
	N = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	aL = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == N {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 48529
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 125320
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, y+124861, b)
	a = m.M
b:
	aJ = m.G1
	Fn8325(m, aJ+48503, 931, aJ+2515)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
l:
	if e != 0 {
		goto z
	}
	h = 944
a:
	aF = m.G1
	Fn8325(m, aF+48503, h, aF+2515)
	a = m.M
	L = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == L {
		v = L
		goto c
	}
	k = aG
	l = L
d:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		v = l
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = l
	goto c
A:
	aX = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	e = aX
	goto l
B:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	aR = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[134])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if R == 0 {
		goto A
	}
	aT = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	e = aT
	goto l
j:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	c = x
	goto f
k:
	H = 0
	aM = m.G1
	aN = Fn8451(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aM+48529, H)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN < H {
		goto B
	}
	if l2 != 0 {
		c = i
		goto f
	}
	if i != 0 {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 48529
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125320
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+124861, b+32)
	a = m.M
	goto b
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
z:
	aY = m.G18
	if e == aY {
		goto m
	}
	aZ = m.G17
	if e == aZ {
		goto m
	}
	a0 = m.G5
	if e != a0 {
		goto E
	}
m:
	a1 = m.G18
	W = base.B2i32(e == a1)
F:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if W != 0 {
		goto G
	}
	a2 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[188])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if aa == 0 {
		goto H
	}
	a4 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	I = a4
I:
	if I != 0 {
		k = c
		l = I
		goto d
	}
	h = 945
	goto a
g:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if o == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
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
	if q == 0 {
		h = r
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		h = r
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		h = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = r
	goto a
e:
	o = B
	u = C
	p = 0
	q = D
	r = E
	goto g
E:
	U = 0
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if U <= V {
		W = V
		goto F
	}
	B = U
	C = e
	D = 0
	E = 944
	goto e
G:
	ab = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[203])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[204])))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a6, J, a7)
	a = m.M
	if s == 0 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		d = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	d = s
p:
	bb = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[188])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ag == 0 {
		goto K
	}
	bd = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	z = bd
L:
	t = 948
	A = 0
	if z == A {
		aw = A
		goto q
	}
	f = m.Env.PyList_New(m, int32(1))
	a = m.M
	if f != 0 {
		goto M
	}
	o = 0
	u = d
	p = z
	q = A
	r = t
	goto g
H:
	a5 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	I = a5
	goto I
J:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a8 = m.G22
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ad, a9)
	a = m.M
	if ba != 0 {
		goto N
	}
	h = 948
	goto a
r:
	ae = Fn8328(m, J)
	a = m.M
	if ae != 0 {
		d = ae
		goto p
	}
	h = 948
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
K:
	be = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	z = be
	goto L
q:
	B = 0
	C = d
	D = aw
	E = t
	goto e
M:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bf))) = z
	bg = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[134])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ai == 0 {
		goto O
	}
	bi = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	j = bi
P:
	if j == 0 {
		B = f
		C = d
		D = A
		E = t
		goto e
	}
	aj = 0
	bk = m.Env.PyList_Extend(m, f, j)
	a = m.M
	if aj <= bk {
		goto Q
	}
	o = f
	u = d
	p = aj
	q = j
	r = t
	goto g
O:
	bj = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	j = bj
	goto P
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	g = m.Env.PyList_AsTuple(m, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	K = 0
	if g == K {
		aw = K
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if aq == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto u
	}
	bl = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	n = bl
v:
	if n != 0 {
		goto R
	}
	B = g
	C = d
	D = K
	E = t
	goto e
u:
	if ap == 0 {
		goto S
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if bm != 0 {
		bn = Fn8484(m, d, g)
		a = m.M
		n = bn
		goto v
	}
S:
	bo = Fn8485(m, d, g)
	a = m.M
	n = bo
	goto v
R:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		k = c
		l = n
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		k = c
		l = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = c
	l = n
	goto d
}
func Fn9055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, L, aG, q, N, B, O, C, P, aH, aI, D, Q, E, R int32
	var r, aJ, aK, aL, aM, aN, S, F, G, T, aO, U, V, H, k, l int32
	var aP, aQ, aR, aS, W, I, d, X, aT, aU, Y, aV, aW, aX, e, aY int32
	var Z, aZ, aa, a0, a1, c, s, a2, a3, a4, a5, ab, ac, ad, ae, af int32
	var ag, a6, a7, g, ah, ai, a8, a9, aj, ak, al, h, t, am, an, ao int32
	var ap, n, aq, ba, ar, J, K, u, v, as, i, j, at, au, av, f int32
	var w, aw, ax, x, ay, az, o, y, bb, bc, bd, z, aA, aB, A, aC int32
	var aD, aE, p int32
	var be int64
	_, _ = aL, bd
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	be = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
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
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 63998
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aE = m.G1
	Fn8765(m, aE+63958, 2159, aE+3787)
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
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 63998
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, y+124861, b+32)
	a = m.M
	goto c
w:
	o = k + 2
	goto a
x:
	o = k + 3
	goto a
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G16
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[207])))
	if X == aT {
		goto y
	}
	aV = m.G35
	if X != aV {
		goto z
	}
y:
	aW = Fn8924(m, d, Y)
	a = m.M
	e = aW
A:
	if e == 0 {
		goto B
	}
	aY = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[208])))
	aZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if aa == 0 {
		goto C
	}
	a0 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, I, Z)
	a = m.M
	c = a0
D:
	s = 2169
	if c == 0 {
		n = s
		goto b
	}
	a2 = m.G18
	if c == a2 {
		goto m
	}
	a3 = m.G17
	if c == a3 {
		goto m
	}
	a4 = m.G5
	if c != a4 {
		goto E
	}
m:
	a5 = m.G18
	ac = base.B2i32(c == a5)
F:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if ac != 0 {
		goto G
	}
	h = e
	t = 0
o:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am <= 1073741823 {
		goto H
	}
	i = t
	j = h
i:
	if i == 0 {
		f = j
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		f = j
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		f = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = j
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		p = f
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		p = f
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto e
p:
	S = (2 - l2) & 3
	if S == 0 {
		H = l2
		goto I
	}
	F = l2
	G = b + 72 + l2<<2
	T = S
J:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		o = F
		goto a
	}
	U = F + 1
	V = T + -1
	if V != 0 {
		F = U
		G = G + 4
		T = V
		goto J
	}
	H = U
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = H
	l = b + 72 + H<<2
K:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if aP == 0 {
		o = k
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aQ != 0 {
		goto L
	}
	o = k + 1
	goto a
t:
	aM = m.G1
	aN = Fn8903(m, l3, N, b+56, b+72, l2, q, aM+63998)
	a = m.M
	if aN < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aH = m.G1
	aI = Fn8903(m, l3, N, b+56, b+72, l2, q, aH+63998)
	a = m.M
	if aI < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto l
L:
	aR = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aR == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aS == 0 {
		goto x
	}
	W = k + 4
	if W != 2 {
		k = W
		l = l + 16
		goto K
	}
	goto f
z:
	aX = m.Env.PyObject_GetItem(m, d, Y)
	a = m.M
	e = aX
	goto A
B:
	av = m.G1
	Fn8765(m, av+63958, 2168, av+3787)
	a = m.M
	f = 0
	goto g
C:
	a1 = m.Env.PyObject_GetAttr(m, I, Z)
	a = m.M
	c = a1
	goto D
q:
	if 1073741823 < K {
		i = u
		j = v
		goto i
	}
	as = K + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = as
	if as != 0 {
		i = u
		j = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	i = u
	j = v
	goto i
b:
	aq = m.G1
	Fn8765(m, aq+63958, n, aq+3787)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = 0
	J = e
	K = ba
	u = ar
	v = ar
	goto q
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		n = s
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		n = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = s
	goto b
E:
	ab = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ab < 0 {
		goto Q
	}
	ac = ab
	goto F
G:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
R:
	ag = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	g = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if g == 0 {
		n = 2170
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&16 == 0 {
		h = e
		t = g
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	h = g
	t = g
	goto o
H:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	J = h
	K = an
	u = t
	v = h
	goto q
}
func Fn10772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, aO, b, aP, aQ, aR, F, aS, aT, aU, G, aV, x, aW, n, H int32
	var I, aX, aY, aZ, J, c, K, a0, y, a1, o, L, N, a2, a3, a4 int32
	var O, d, a5, a6, z, A, P, Q, R, S, k, T, h, U, a7, a8 int32
	var i, V, p, W, X, Y, Z, aa, ab, a9, ba, B, C, ac, ad, ae int32
	var af, q, l, ag, ah, ai, j, aj, ak, al, am, an, ao, ap, bb, aq int32
	var t, bc, ar, f, bd, be, as, bf, bg, u, at, au, bh, av, aw, g int32
	var ax, ay, D, az, aA, v, aB, aC, aD, aE, bi, aF, r, s, aG, aH int32
	var aI, aJ, w, aK, aL, e, bj, aM, bk, aN int32
	var bl int64
	E = 0
	aO = m.G0
	b = aO - 32
	m.G0 = b
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto y
	case 1:
		goto z
	default:
		aN = E
	}
A:
	m.G0 = b + 32
	return aN
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = bk
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10617(m, l0)
	a = m.M
	goto k
a:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == 0 {
		goto c
	}
	aM = m.G1
	Fn10737(m)
	a = m.M
	Fn10601(m, aM+37437, e, aM+2275)
	a = m.M
	goto c
l:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if s == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	w = 503
	if r == 0 {
		e = w
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		e = w
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = w
	goto a
f:
	aF = 0
	r = aF
	s = aF
	goto l
d:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		goto c
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = aE + 1
	goto c
g:
	e = 503
	goto a
z:
	if l2 != 0 {
		goto d
	}
	goto g
y:
	aR = m.G5
	if l2 == aR {
		goto B
	}
	F = 497
	if l2 == 0 {
		e = F
		goto a
	}
	aS = m.G1
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+36591)
	a = m.M
	e = F
	goto a
B:
	G = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[211])))
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[212])))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aV, x, aW)
	a = m.M
	if n == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	c = n
n:
	K = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[211])))
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[213])))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a0, y, a1)
	a = m.M
	if o == 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
	d = o
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G12
	if a5 == a6 {
		goto E
	}
	k = d
	T = b | 4
	h = 0
	U = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	bl = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	a7 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bl, int64(32))
	a8 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[214])))
	if i == 0 {
		r = k
		s = h
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
G:
	p = m.Env.PyObject_Vectorcall(m, k, T, U, i)
	a = m.M
	if h == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if p == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G12
	if a9 == ba {
		goto H
	}
	q = c
	l = 0
	ag = b + 4
	ah = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	ai = 0
	j = Fn10598(m, q, ag, ah, ai)
	a = m.M
	if l == ai {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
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
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	ap = 503
	if j == 0 {
		e = ap
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+108))
	if aq == 0 {
		goto J
	}
	t = m.T0[aq].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if t != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = -1
b:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if g == 1 {
		goto L
	}
	if g != 0 {
		e = ap
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
C:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto M
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, I, aY)
	a = m.M
	if aZ == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	J = Fn10607(m, x)
	a = m.M
	if J == 0 {
		goto g
	}
	c = J
	goto n
D:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto N
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, N, a3)
	a = m.M
	if a4 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	O = Fn10607(m, y)
	a = m.M
	if O == 0 {
		goto f
	}
	d = O
	goto o
E:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
O:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
P:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto u
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	k = z
	T = b
	h = A
	U = 2
	goto F
H:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
R:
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
	q = B
	l = C
	ag = b
	ah = 2
	goto I
w:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	as = m.T0[be].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	if as != 0 {
		goto S
	}
	bf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bg = Fn10628(m, bf, b+28)
	a = m.M
	if bg != 0 {
		goto T
	}
	u = 0
U:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= at {
		g = u
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		g = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = u
	goto b
J:
	ar = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if ar != 0 {
		f = ar
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = -1
	goto b
K:
	bc = m.Env.PyIter_Check(m, t)
	a = m.M
	if bc != 0 {
		f = t
		goto w
	}
	Fn10773(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = -1
	goto b
S:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bh)+40))
	if av == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if aw == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aw
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	g = 1
	goto b
T:
	u = -1
	goto U
L:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
}
func Fn11490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, n, I, u, J, v, K, w, aC, aD, x, L, y int32
	var N, o, aE, aF, aG, z, aH, aI, O, A, B, P, aJ, Q, R, C int32
	var f, g, aK, aL, aM, aN, S, i, j, d, aO, aP, aQ, T, U, V int32
	var p, D, aR, aS, aT, W, X, aU, aV, c, Y, Z, E, aa, F, aW int32
	var e, ab, aX, aY, q, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var G, an, ao, ap, aq, h, ar, as, at, au, k, r, aZ, a0, a1, s int32
	var av, aw, t, ax, ay, az, l int32
	var a2 int64
	_, _ = aG, a1
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	a2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	I = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+124861, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	az = m.G1
	Fn11392(m, az+90400, 205, az+1743)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+124861, b+32)
	a = m.M
	goto c
v:
	k = f + 2
	goto b
w:
	k = f + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto x
	}
	aO = m.G1
	aP = m.G6
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+51400)
	a = m.M
a:
	aq = m.G1
	Fn11392(m, aq+90400, 206, aq+1743)
	a = m.M
	h = 0
k:
	if j == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		l = h
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		l = h
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = h
	goto e
l:
	O = (2 - l2) & 3
	if O == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 56 + l2<<2
	P = O
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == 0 {
		k = A
		goto b
	}
	Q = A + 1
	R = P + -1
	if R != 0 {
		A = Q
		B = B + 4
		P = R
		goto z
	}
	C = Q
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = C
	g = b + 56 + C<<2
A:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if aK == 0 {
		k = f
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aL != 0 {
		goto B
	}
	k = f + 1
	goto b
s:
	z = 0
	aH = m.G1
	aI = Fn11476(m, l3, I, b+64, z, b+56, l2, n, aH+94045, z)
	a = m.M
	if aI < z {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	aC = m.G1
	aD = Fn11476(m, l3, I, b+64, w, b+56, l2, n, aC+94045, w)
	a = m.M
	if aD < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto j
B:
	aM = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aN == 0 {
		goto w
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto A
	}
	goto f
x:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	U = b + 68
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[217])))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[218])))
	if D != aR {
		goto H
	}
	W = 24
I:
	X = *(*int32)(unsafe.Add(a, uint32(p+W)))
	if X == 0 {
		goto m
	}
	aU = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, U, -2147483646, 0)
	a = m.M
	c = aU
J:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		F = E
		goto K
	}
	aa = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	F = aa
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[219])))
	if e == 0 {
		goto L
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
M:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[220])))
	q = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), e)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		h = ak
		goto k
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	h = am
	goto k
m:
	aV = m.Env.PyObject_VectorcallDict(m, p, U, int32(-2147483646), int32(0))
	a = m.M
	c = aV
	goto J
H:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aS&8 == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)+28))
	W = aT
	goto I
L:
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ao = G
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto a
	}
	ao = an
N:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, B, aw, l, C, u, D, v, ax, ay, w, az, aA, aB, aC int32
	var n, aD, aE, aF, x, aG, aH, aI, o, aJ, aK, aL, d, E, aM, aN int32
	var aO, aP, aQ, p, F, G, q, H, I, J, e, aR, aS, aT, y, K int32
	var L, N, r, z, aU, aV, aW, O, P, aX, aY, c, Q, R, S, aZ int32
	var a0, T, U, V, f, a1, g, W, a2, a3, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, j, ak, A, al, am, an, ao, ap int32
	var aq, a4, h, i, ar, as, t, at, au, k int32
	var a5 int64
	_, _, _, _ = aC, aF, aL, aQ
	av = m.G0
	b = av - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	B = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	a5 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto h
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 125320
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+124861, b+16)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	J = m.G1
	Fn11392(m, J+90212, 255, J+1743)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
w:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto x
	}
	aR = m.G1
	aS = m.G6
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+51400)
	a = m.M
b:
	aq = m.G1
	Fn11392(m, aq+90212, 256, aq+1743)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = 0
	i = a4
i:
	if i == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == 0 {
		k = h
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		k = h
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = h
	goto d
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d != 0 {
		goto w
	}
	E = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, E+109862, b+48)
	a = m.M
	goto a
t:
	x = 0
	aG = m.G1
	aH = Fn11476(m, l3, C, b+96, x, b+88, l2, l, aG+94045, x)
	a = m.M
	if aH < x {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o + 125320
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+124861, b+64)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto v
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 94045
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, w+109862, b)
	a = m.M
	goto a
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	v = 0
	ax = m.G1
	ay = Fn11476(m, l3, C, b+96, v, b+88, l2, l, ax+94045, v)
	a = m.M
	if ay < v {
		goto a
	}
	goto j
x:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	L = b + 100
	N = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[217])))
	z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[218])))
	if z != aU {
		goto A
	}
	O = 24
B:
	P = *(*int32)(unsafe.Add(a, uint32(r+O)))
	if P == 0 {
		goto k
	}
	aX = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, L, -2147483646, 0)
	a = m.M
	c = aX
C:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if c == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G27
	if aZ != a0 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		f = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
	f = d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	a1 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[224])))
	if g == 0 {
		goto F
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
G:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[220])))
	s = m.Env.PyObject_VectorcallMethod(m, a3, b+96, int32(-2147483647), g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if s == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		h = ah
		i = y
		goto i
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	h = aj
	i = y
	goto i
k:
	aY = m.Env.PyObject_VectorcallDict(m, r, L, int32(-2147483646), int32(0))
	a = m.M
	c = aY
	goto C
A:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+85)))
	if aV&8 == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)+28))
	O = aW
	goto B
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto g
	}
	A = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		am = A
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto g
	}
	am = al
H:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if j == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
E:
	U = 0
	V = m.Env.PyObject_Str(m, d)
	a = m.M
	if V == U {
		j = U
		goto s
	}
	f = V
	goto m
F:
	j = f
	goto s
}
