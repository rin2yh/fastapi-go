//go:build !arm64 && !amd64

package p122

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p121"
	"unsafe"
)

func Fn255(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G25
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn269(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn274(m, l0)
	a = m.M
	B = j
	goto d
a:
	Fn232(m, f)
	a = m.M
	Fn232(m, d)
	a = m.M
	V = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bM == V {
		j = V
		goto b
	}
	a2 = m.G1
	Fn367(m)
	a = m.M
	Fn248(m, a2+20938, e, a2+3496)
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
	s = Fn252(m, bJ, p+12, -2147483647)
	a = m.M
	if s == R {
		d = R
		e = x
		f = c
		goto a
	}
	o = 0
	Fn293(m, s, o, o, o)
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
	az = Fn366(m, bu, i)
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
	bo = Fn269(m, ar, bn)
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
	m.Env.PyErr_SetString(m, a8, a6+36494)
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
	ay = Fn268(m, P)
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
	aI = Fn361(m, bE)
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
func Fn395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 56755
	aT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	W = e + 6718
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
	Y = e + 27538
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, e+124398, b)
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
	Fn248(m, ab+56748, 326, ab+3496)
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
	Fn248(m, aD+56748, 328, aD+3496)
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
	j = Fn252(m, i, ai, aj)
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
	au = Fn252(m, k, as, at)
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
	ad = Fn268(m, C)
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
	aL = Fn344(m, l3, l1+l2<<2, b+56, b+72, l2, w, aK+56755)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 56755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+124398, b+32)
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
	W = e + 7192
	goto y
z:
	X = 1
	goto A
B:
	Y = e + 124857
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
func Fn951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 66626
	aV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	U = g + 6718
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
	W = g + 27538
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+124398, b)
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
	Fn907(m, Z+66604, 35, Z+4337)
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
	Fn907(m, aB+66604, 47, aB+4337)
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
	ab = Fn904(m, C)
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
	aJ = Fn946(m, l3, l1+l2<<2, b+56, b+72, l2, w, aI+66626)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 66626
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, o+124398, b+32)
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
	U = g + 7192
	goto x
y:
	V = 1
	goto z
A:
	W = g + 124857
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
func Fn1437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 124857
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+124398, b)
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
	Fn1382(m, ay+71526, 200, ay+4195)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 71562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, p+124398, b+32)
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
	aG = Fn1429(m, K, b+64, x, b+124, aF+71562)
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
	aJ = Fn1430(m, l3, b+64, b+96, l2, i, aI+71562, 1)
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
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 124857
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+124398, b)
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
	Fn1382(m, ay+71478, 265, ay+4195)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 71562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, p+124398, b+32)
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
	aG = Fn1429(m, K, b+64, x, b+124, aF+71562)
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
	aJ = Fn1430(m, l3, b+64, b+96, l2, i, aI+71562, 1)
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
func Fn1800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, w, aP, x, y, K, z, L, A, N, B, O, aQ, aR, P int32
	var aS, Q, aT, R, i, S, aU, T, aV, U, j, aW, C, aX, D, k int32
	var V, W, l, X, E, F, G, Y, H, Z, aY, aa, aZ, ab, I, a0 int32
	var ac, a1, ad, g, a2, ae, af, a3, a4, a5, d, e, a6, ag, ah, c int32
	var a7, ai, a8, a9, aj, ak, ba, al, bb, am, bc, bd, an, be, ao, bf int32
	var ap, bg, bh, aq, ar, as, at, J, au, f, n, av, aw, o, ax, ay int32
	var p, az, aA, q, aB, aC, aD, r, bi, bj, bk, s, aE, aF, t, aG int32
	var aH, u, aI, aJ, v, aK, aL, aM, h int32
	var aN, bl, bm int64
	_, _, _ = a2, a5, bk
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	w = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bl = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	a2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	ae = g + 6718
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto y
	}
	af = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, g+124398, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aM = m.G1
	Fn1761(m, aM+91772, 20, aM+3053)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, r+124398, b+32)
	a = m.M
	goto d
a:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[19])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ai == 0 {
		goto A
	}
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, ah)
	a = m.M
	aj = a8
B:
	ak = 0
	if ak <= aj {
		goto C
	}
	J = 26
q:
	au = m.G1
	Fn1761(m, au+91772, J, au+3053)
	a = m.M
	f = ak
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		h = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		h = f
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = f
	goto c
k:
	D = 0
	switch l2 + -2 {
	case 0:
		E = D
		F = D
		goto s
	case 1:
		W = D
		goto t
	case 2:
		goto D
	default:
		goto v
	}
l:
	aQ = m.G1
	aR = Fn1801(m, l3, l1+l2<<2, b+64, b+96, l2, x, aQ+93776)
	a = m.M
	if aR < 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 0 {
		i = P
		goto E
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto F
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
F:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	i = R
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		j = S
		goto G
	}
	aU = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < T {
		goto H
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = T + 1
H:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	j = U
G:
	if 1 < uint32(l2) {
		d = j
		e = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aW == 0 {
		aD = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		d = j
		e = i
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aX == 0 {
		aD = C
		goto p
	}
	d = j
	e = i
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto n
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto o
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if F != 0 {
		I = F
		goto O
	}
	aY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aa {
		goto P
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	I = ab
O:
	if E != 0 {
		d = E
		e = I
		goto a
	}
	a0 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ac {
		goto Q
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	d = ad
	e = I
	goto a
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	E = W
	F = l
	goto s
D:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	W = k
	goto t
w:
	ae = g + 7192
	goto x
y:
	af = 2
	goto z
A:
	a9 = m.Env.PyObject_SetAttr(m, c, ag, ah)
	a = m.M
	aj = a9
	goto B
C:
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if am == 0 {
		goto T
	}
	bc = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, e)
	a = m.M
	an = bc
U:
	if 0 <= an {
		goto V
	}
	J = 27
	goto q
T:
	bd = m.Env.PyObject_SetAttr(m, c, al, e)
	a = m.M
	an = bd
	goto U
V:
	be = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[21])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ap == 0 {
		goto W
	}
	bg = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, d)
	a = m.M
	aq = bg
X:
	if 0 <= aq {
		goto Y
	}
	J = 28
	goto q
W:
	bh = m.Env.PyObject_SetAttr(m, c, ao, d)
	a = m.M
	aq = bh
	goto X
Y:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		f = ar
		goto r
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	f = at
	goto r
}
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bd = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 50501
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 124857
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+124398, b+16)
	a = m.M
a:
	aC = m.G1
	Fn3445(m, aC+50451, 445, aC+4445)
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
	aR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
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
	Fn3445(m, au+50451, l, au+4445)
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
	L = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[23])))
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
	aG = Fn3571(m, l3, l1+l2<<2, b+72, z, b+68, l2, x, aF+50501, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 50501
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 124857
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+124398, b+48)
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
	bb = m.Env.PyErr_Format(m, ba, a8+65605, b)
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
	Fn3445(m, at+50451, 453, at+4445)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[27])))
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
	Fn3445(m, aa+50451, 448, aa+4445)
	a = m.M
	g = 0
	goto d
A:
	V = 0
	aT = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[26])))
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
	Z = Fn3579(m, aY)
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
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a6 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, u+124398, b)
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
	Fn3445(m, az+45763, 504, az+4445)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 45823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, y+124398, b+32)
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[30])))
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
	c = Fn3607(m, d, f)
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
	ag = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[31])))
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
	aI = Fn3571(m, l3, L, b+56, G, b+72, l2, t, aH+45823, G)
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
	aD = Fn3571(m, l3, L, b+56, D, b+72, l2, t, aC+45823, D)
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
	Fn3445(m, ao+45763, l, ao+4445)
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[30])))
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
func Fn3680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a9 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 19499
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 124857
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, r+124398, b)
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
	Fn3445(m, T+19485, 725, T+4445)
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
	Fn3445(m, aB+19485, 727, aB+4445)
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
	f = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[37])))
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
	V = Fn3464(m, B)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto g
i:
	P = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	B = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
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
	aJ = Fn3571(m, l3, l1+l2<<2, b+56, x, b+72, l2, v, aI+19499, x)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 19499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+124398, b+32)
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
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[38])))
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
	ao = Fn3456(m, j, al, am, an)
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
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aE, b, aF, w, x, G, y, aG, aH, h, r, aI, aJ, aK, s int32
	var H, d, I, aL, z, aM, n, J, t, aN, aO, aP, K, L, N, aQ int32
	var aR, aS, O, e, aT, P, aU, Q, aV, aW, f, u, R, aX, aY, A int32
	var B, S, T, U, V, o, W, j, X, C, i, Y, Z, aa, ab, ac int32
	var aZ, a0, D, E, ad, ae, af, ag, p, ah, k, ai, aj, c, ak, al int32
	var am, an, a1, ao, a2, ap, a3, a4, aq, ar, as, at, au, av, aw, l int32
	var ax, ay, az, aA, g, v, aB, aC, aD, q int32
	var a5 int64
	_, _ = aK, aP
	F = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aF = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == F {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 68534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 124857
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+124398, b)
	a = m.M
a:
	aD = m.G1
	Fn3445(m, aD+68521, 1123, aD+4445)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		q = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		q = g
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		q = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = g
	goto c
d:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if c == 0 {
		g = l
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		g = l
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	goto b
m:
	aw = m.G1
	Fn3445(m, aw+68521, av, aw+4445)
	a = m.M
	l = 0
	goto d
n:
	g = 0
	goto b
e:
	au = m.G1
	Fn3445(m, au+68521, 1126, au+4445)
	a = m.M
	goto n
f:
	aT = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[41])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if Q == 0 {
		goto w
	}
	aV = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	f = aV
x:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto y
	}
	if 1073741823 < u {
		goto o
	}
	R = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = m.G12
	if aX == aY {
		goto z
	}
	o = f
	W = b + 60
	j = 0
	X = -2147483648
A:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	i = Fn3456(m, o, W, X, C)
	a = m.M
	if j == C {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if i == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = m.G12
	if aZ == a0 {
		goto C
	}
	p = d
	ah = b + 60
	k = 0
	ai = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aj = 0
	c = Fn3456(m, p, ah, ai, aj)
	a = m.M
	if k == aj {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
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
	if c != 0 {
		goto E
	}
	av = 1127
	goto m
F:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto G
	}
	aQ = m.G22
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, N, aR)
	a = m.M
	if aS == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	O = Fn3464(m, z)
	a = m.M
	if O == 0 {
		goto e
	}
	e = O
	goto f
H:
	if h == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
i:
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if n == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		e = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	e = n
	goto f
j:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	d = s
	goto i
k:
	y = 0
	aG = m.G1
	aH = Fn3571(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, aG+68534, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < y {
		goto H
	}
	if l2 != 0 {
		d = h
		goto i
	}
	if h != 0 {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 68534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 124857
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+124398, b+32)
	a = m.M
	goto a
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto k
w:
	aW = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	f = aW
	goto x
y:
	if 1073741823 < u {
		goto r
	}
	as = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	at = m.G1
	Fn3445(m, at+68521, 1126, at+4445)
	a = m.M
	goto n
z:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
K:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
L:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	o = A
	W = b + 56
	j = B
	X = 1
	goto A
C:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
M:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
N:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	p = D
	ah = b + 56
	k = E
	ai = 2
	goto D
E:
	a1 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[42])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if ap == 0 {
		goto O
	}
	a3 = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, i)
	a = m.M
	aq = a3
P:
	if 0 <= aq {
		goto Q
	}
	av = 1128
	goto m
O:
	a4 = m.Env.PyObject_SetAttr(m, c, ao, i)
	a = m.M
	aq = a4
	goto P
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		l = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	l = c
	goto d
}
func Fn4031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, J, aH, q, K, x, L, y, N, z, aI, aJ, A, O, B int32
	var P, r, aK, aL, aM, C, aN, aO, Q, D, E, R, aP, S, T, F int32
	var e, f, aQ, aR, aS, aT, U, c, V, aU, W, aV, G, aW, i, X int32
	var Y, aX, aY, aZ, Z, d, a0, a1, H, I, aa, ab, ac, ad, ae, g int32
	var j, af, ag, h, ah, ai, aj, ak, k, al, am, a2, a3, an, ao, ap int32
	var aq, ar, l, as, at, au, av, aw, n, s, ax, ay, t, az, aA, o int32
	var u, a4, a5, a6, v, aB, aC, w, aD, aE, aF, p int32
	var a7 int64
	_, _ = aM, a6
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a7 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 53179
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+124398, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aF = m.G1
	Fn3922(m, aF+53152, 76, aF+2454)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53179
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+124398, b+32)
	a = m.M
	goto b
y:
	o = e + 2
	goto a
z:
	o = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	d = i
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G12
	if a0 == a1 {
		goto C
	}
	ae = b + 60
	g = 0
	j = d
	af = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ag = 0
	h = Fn3921(m, j, ae, af, ag)
	a = m.M
	if g == ag {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if h == 0 {
		goto i
	}
	k = Fn4032(m, h, aU)
	a = m.M
	if k == 0 {
		l = h
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if an != 0 {
		n = an
		goto E
	}
f:
	aw = m.G1
	Fn3922(m, aw+53152, 78, aw+2454)
	a = m.M
	n = 0
E:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = n
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		p = n
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		p = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = n
	goto d
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto F
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
G:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP == 0 {
		o = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto G
	}
	F = S
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = F
	f = b + 72 + F<<2
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ == 0 {
		o = e
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 0 {
		goto I
	}
	o = e + 1
	goto a
v:
	C = 0
	aN = m.G1
	aO = Fn4005(m, l3, K, b+56, C, b+72, l2, q, aN+53179, C)
	a = m.M
	if aO < C {
		goto b
	}
	goto s
k:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aI = m.G1
	aJ = Fn4005(m, l3, K, b+56, z, b+72, l2, q, aI+53179, z)
	a = m.M
	if aJ < z {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
I:
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aS == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aT == 0 {
		goto z
	}
	U = e + 4
	if U != 2 {
		e = U
		f = f + 16
		goto H
	}
	goto e
o:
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
	if l == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
i:
	l = 0
	goto o
B:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto N
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Y, aY)
	a = m.M
	if aZ == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn3929(m, G)
	a = m.M
	if Z == 0 {
		goto i
	}
	d = Z
	goto m
C:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ae = b + 56
	g = I
	j = H
	af = 2
	goto D
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 8029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 124857
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+124398, b)
	a = m.M
a:
	aB = m.G1
	Fn3922(m, aB+8001, 215, aB+2454)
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
	Fn3922(m, au+8001, 218, au+2454)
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
	n = Fn3921(m, p, V, W, X)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[49])))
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
	Fn3922(m, at+8001, x, at+2454)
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
	Q = Fn3929(m, C)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45])))
	C = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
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
	aF = Fn4005(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aE+8029, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 8029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 124857
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+124398, b+32)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[50])))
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
	i = Fn4037(m, h, G, G)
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
	am = Fn4007(m, n, i)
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
	Fn3922(m, ar+8001, 219, ar+2454)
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
func Fn4238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, V, aR, v, W, I, X, J, Y, aS, aT, K, Z, L, aa int32
	var w, aU, aV, aW, aX, aY, ab, N, O, ac, aZ, ad, ae, P, h, i int32
	var a0, a1, a2, a3, af, j, k, ag, ah, a4, a5, ai, aj, x, a6, ak int32
	var al, d, Q, e, f, c, a7, a8, am, a9, R, an, S, ao, T, ap int32
	var U, aq, ar, ba, bb, bc, as, at, au, g, y, av, aw, bd, be, bf int32
	var ax, bg, bh, l, ay, az, n, o, p, q, aA, aB, z, A, B, aC int32
	var r, s, C, aD, aE, aF, aG, D, aH, aI, E, aJ, aK, t, F, bi int32
	var bj, bk, G, aL, aM, H, aN, aO, aP, u int32
	var bl int64
	_, _ = aW, bk
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bl = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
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
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 59351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27538
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, w+124398, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	aP = m.G1
	Fn4106(m, aP+59344, 331, aP+3479)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 59351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27538
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, F+124398, b+32)
	a = m.M
	goto b
y:
	t = h + 2
	goto a
z:
	t = h + 3
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
A:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = m.G14
	if ah == a4 {
		goto B
	}
	a5 = m.G13
	if ah != a5 {
		goto C
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		aj = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
	aj = 0
D:
	al = 0
	d = j
	Q = aj
E:
	e = 0
	f = al
	c = k
h:
	if Q != 0 {
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G14
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a7 != a8 {
		goto G
	}
	if am <= f {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(a9+f<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if an < 1073741824 {
		T = R
		ap = an
		goto o
	}
	U = R
p:
	g = U
	y = f + 1
H:
	if e == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+87)))
	if be&16 == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ax == 0 {
		goto q
	}
	bg = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	l = bg
I:
	if l != 0 {
		goto J
	}
	n = g
	o = 333
	p = d
	q = c
r:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		z = n
		A = o
		B = q
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		z = n
		A = o
		B = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = n
	A = o
	B = q
j:
	aC = m.G1
	Fn4106(m, aC+59344, A, aC+3479)
	a = m.M
	r = 0
	s = z
	C = B
K:
	if s == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		u = r
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		u = r
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		u = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = r
	goto d
t:
	ab = (2 - l2) & 3
	if ab == 0 {
		P = l2
		goto L
	}
	N = l2
	O = b + 72 + l2<<2
	ac = ab
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aZ == 0 {
		t = N
		goto a
	}
	ad = N + 1
	ae = ac + -1
	if ae != 0 {
		N = ad
		O = O + 4
		ac = ae
		goto M
	}
	P = ad
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = P
	i = b + 72 + P<<2
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a0 == 0 {
		t = h
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a1 != 0 {
		goto O
	}
	t = h + 1
	goto a
v:
	aX = m.G1
	aY = Fn4198(m, l3, W, b+56, b+72, l2, v, aX+59351)
	a = m.M
	if aY < 0 {
		goto b
	}
	goto t
m:
	if l2 != 2 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto e
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aS = m.G1
	aT = Fn4198(m, l3, W, b+56, b+72, l2, v, aS+59351)
	a = m.M
	if aT < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto n
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a2 == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a3 == 0 {
		goto z
	}
	af = h + 4
	if af != 2 {
		h = af
		i = i + 16
		goto N
	}
	goto e
C:
	x = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if x == 0 {
		z = 0
		A = 332
		B = k
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ak != 0 {
		al = -1
		d = x
		Q = ak
		goto E
	}
	n = 0
	o = 332
	p = x
	q = k
	goto r
f:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
T:
	r = c
	s = e
	C = c
	goto K
F:
	aq = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aq != 0 {
		g = aq
		y = f
		goto H
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto f
	}
	ba = m.G25
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = Fn4144(m, ar, bb)
	a = m.M
	if bc != 0 {
		goto U
	}
	n = e
	o = 332
	p = d
	q = c
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
	U = T
	goto p
G:
	if am <= f {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		U = S
		goto p
	}
	T = S
	ap = ao
	goto o
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	bh = m.Env.PyObject_GetAttr(m, c, g)
	a = m.M
	l = bh
	goto I
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		e = g
		f = y
		c = l
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		e = g
		f = y
		c = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = g
	f = y
	c = l
	goto h
}
func Fn5115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 105279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124398, b)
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
	Fn5002(m, aA+105099, 197, aA+1555)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 105279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+124398, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[55])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[56])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[55])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[56])))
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
	aI = Fn5104(m, l3, K, b+64, b+80, l2, o, aH+105279)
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
	aD = Fn5104(m, l3, K, b+64, b+80, l2, o, aC+105279)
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
	Fn5002(m, an+105099, h, an+1555)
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
func Fn5119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aH, b, aI, A, B, L, aJ, aK, h, s, aL, aM, aN, t, N int32
	var e, O, aO, C, aP, p, P, u, aQ, aR, aS, Q, R, S, aT, aU int32
	var aV, T, U, f, aW, aX, D, E, V, W, X, Y, Z, q, n, aa int32
	var c, ab, ac, ad, ae, v, aY, aZ, a0, a1, af, ag, ah, ai, a2, aj int32
	var a3, ak, a4, a5, F, i, a6, G, j, a7, al, H, am, I, an, a8 int32
	var w, k, l, a9, ao, ba, ap, bb, bc, o, bd, be, bf, x, aq, ar int32
	var as, bg, J, at, bh, bi, au, av, y, aw, ax, ay, az, aA, aB, aC int32
	var aD, g, aE, d, z, aF, aG, r int32
	var bj int64
	_, _ = aN, aS
	K = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aI = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == K {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 24291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 124857
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+124398, b)
	a = m.M
c:
	U = m.G1
	Fn5002(m, U+24260, 291, U+1555)
	a = m.M
	r = 0
d:
	m.G0 = b + 64
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = d
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		r = d
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		r = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = d
	goto d
a:
	aE = m.G1
	Fn5002(m, aE+24260, g, aE+1555)
	a = m.M
	d = 0
	goto b
e:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = m.G12
	if aW == aX {
		goto t
	}
	Z = b + 60
	q = f
	n = 0
	aa = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	c = Fn4996(m, q, Z, aa)
	a = m.M
	if n == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	v = 300
	if c == 0 {
		g = v
		goto a
	}
	aY = m.G18
	if c == aY {
		goto n
	}
	aZ = m.G17
	if c == aZ {
		goto n
	}
	a0 = m.G5
	if c != a0 {
		goto v
	}
n:
	a1 = m.G18
	ag = base.B2i32(c == a1)
w:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ag == 0 {
		goto x
	}
	a2 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[58])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ak == 0 {
		goto y
	}
	a4 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	F = a4
z:
	if F != 0 {
		d = F
		goto b
	}
	g = 301
	goto a
A:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto p
	}
	aT = m.G22
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, S, aU)
	a = m.M
	if aV != 0 {
		goto B
	}
	g = 300
	goto a
C:
	if h == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
g:
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[59])))
	C = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[60])))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aO, C, aP)
	a = m.M
	if p == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	f = p
	goto e
k:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	e = t
	goto g
l:
	aJ = m.G1
	aK = Fn5104(m, l3, l1+l2<<2, b+56, b+52, l2, A, aJ+24291)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto C
	}
	if l2 != 0 {
		e = h
		goto g
	}
	if h != 0 {
		e = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 24291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 124857
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+124398, b+32)
	a = m.M
	goto c
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto l
p:
	T = Fn5005(m, C)
	a = m.M
	if T != 0 {
		f = T
		goto e
	}
	g = 300
	goto a
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
t:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
F:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
G:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	Z = b + 56
	q = D
	n = E
	aa = 2
	goto u
H:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = v
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = v
	goto a
v:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if af < 0 {
		goto H
	}
	ag = af
	goto w
x:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	G = a6
I:
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if j == 0 {
		goto J
	}
	a7 = m.G5
	if j != a7 {
		goto K
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if al != 0 {
		G = al
		goto I
	}
	H = 0
	w = H
	k = H
	l = H
L:
	a9 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[61])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ap == 0 {
		goto M
	}
	bb = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	o = bb
N:
	if o != 0 {
		goto O
	}
	bd = m.G4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn5113(m, i, be)
	a = m.M
	if bf == 0 {
		goto P
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aq
	if x == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	bg = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[62])))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		au = J
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = at + 1
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[62])))
	au = bi
Q:
	Fn5114(m, i, k, w, l)
	a = m.M
	d = au
	goto b
y:
	a5 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	F = a5
	goto z
K:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
R:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
S:
	a8 = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	w = j
	k = I
	l = a8
	goto L
M:
	bc = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	o = bc
	goto N
P:
	Fn5114(m, i, k, w, l)
	a = m.M
	g = 303
	goto a
O:
	av = *(*int32)(unsafe.Add(a, uint32(i)+92))
	y = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = w
	if y == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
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
	if l == 0 {
		d = o
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		d = o
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		d = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = o
	goto b
}
func Fn5159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aJ, b, aK, D, E, K, aL, aM, i, u, aN, aO, aP, v, L int32
	var l, N, w, O, aQ, P, Q, n, aR, x, aS, aT, aU, R, S, aV int32
	var T, U, V, W, X, Y, c, aW, Z, aX, aa, aY, aZ, e, o, ab int32
	var ac, a0, a1, d, ad, F, ae, af, ag, a2, a3, a4, ah, ai, aj, G int32
	var H, y, ak, j, al, z, am, a5, an, ao, k, a6, a7, ap, aq, ar int32
	var as, at, h, au, av, a8, p, a9, ba, bb, bc, bd, q, aw, ax, be int32
	var bf, ay, az, aA, r, A, aB, aC, aD, f, g, aE, s, B, aF, aG int32
	var C, aH, aI, t int32
	var bg, I int64
	_, _, _, _ = aP, aR, aU, a6
	J = 0
	aJ = m.G0
	b = aJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aK = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == J {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 20222
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 124857
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, x+124398, b)
	a = m.M
b:
	Y = m.G1
	Fn5002(m, Y+20191, 872, Y+1555)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
j:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		t = s
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		t = s
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = s
	goto c
a:
	aE = m.G1
	Fn5002(m, aE+20191, g, aE+1555)
	a = m.M
	s = 0
	B = f
	goto j
l:
	aW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[66])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if aa == 0 {
		goto u
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	e = aY
v:
	o = 882
	if e == 0 {
		f = c
		g = o
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
w:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto d
	}
	F = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		af = F
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto d
	}
	af = ae
x:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if d == 0 {
		f = c
		g = o
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G14
	if a2 != a3 {
		goto m
	}
	a4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if a4 == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto y
	}
	j = d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	al = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[68])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[69])))
	if am < 1 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if a5 != 28 {
		goto n
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[69]))) = ao
	k = *(*int32)(unsafe.Add(a, uint32(an+988932+ao<<2)+2000))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	a6 = m.Env.PyObject_Init(m, k, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	h = k
z:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
B:
	a8 = m.G2
	p = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	q = Fn5124(m, a9, a8+2648, ba, h, bb, bc, bd)
	a = m.M
	if q == 0 {
		r = h
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	ay = Fn4996(m, bf, b+60, -2147483647)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if ay != 0 {
		s = ay
		B = c
		goto j
	}
	f = c
	g = 883
	goto a
q:
	aV = *(*int32)(unsafe.Add(a, uint32(w)+152))
	T = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if T != 0 {
		c = T
		goto l
	}
	U = 872
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		g = U
		goto a
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
	g = U
	goto a
C:
	if i == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	N = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[64])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	if O < 1 {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aQ != 12 {
		goto q
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[65]))) = Q
	n = *(*int32)(unsafe.Add(a, uint32(P+988932+Q<<2)+1964))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	aR = m.Env.PyObject_Init(m, n, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
	goto l
h:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	l = v
	goto g
i:
	aL = m.G1
	aM = Fn5104(m, l3, l1+l2<<2, b+56, b+52, l2, D, aL+20222)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto C
	}
	if l2 != 0 {
		l = i
		goto g
	}
	if i != 0 {
		l = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 20222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 124857
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+124398, b+32)
	a = m.M
	goto b
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto i
u:
	aZ = m.Env.PyObject_GetAttr(m, l, Z)
	a = m.M
	e = aZ
	goto v
f:
	A = 884
	aB = m.G1
	Fn5002(m, aB+33098, A, aB+1555)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		f = c
		g = A
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		f = c
		g = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = c
	g = A
	goto a
F:
	if 1073741823 < G {
		f = c
		g = o
		goto a
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		f = c
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = o
	goto a
r:
	if 1073741823 < H {
		j = y
		goto e
	}
	ak = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		j = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = y
	goto e
m:
	aj = m.Env.PySequence_List(m, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == 0 {
		goto F
	}
	H = G
	y = aj
	goto r
y:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	H = ai
	y = d
	goto r
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ap = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ap != 0 {
		h = ap
		goto z
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		r = aq
		goto f
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	r = as
	goto f
}
func Fn5161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, b, aF, y, z, H, aG, aH, i, t, aI, aJ, aK, u, I int32
	var f, J, aL, A, aM, o, K, v, aN, aO, aP, L, N, O, aQ, aR int32
	var aS, P, Q, g, aT, aU, B, C, R, S, T, U, p, V, l, W int32
	var c, X, Y, Z, aa, j, aV, aW, aX, aY, ab, ac, ad, ae, af, aZ int32
	var D, a0, q, ag, ah, a1, a2, a3, ai, h, a4, a5, E, F, aj, ak int32
	var al, am, an, r, n, ao, d, ap, aq, ar, as, a6, a7, a8, a9, at int32
	var au, av, aw, ax, ba, bb, ay, w, az, aA, e, aB, k, x, aC, aD int32
	var s int32
	var bc int64
	_, _ = aK, aP
	G = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aF = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == G {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 124857
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+124398, b)
	a = m.M
b:
	Q = m.G1
	Fn5002(m, Q+71, 894, Q+1555)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		s = k
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		s = k
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		s = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = k
	goto c
a:
	aB = m.G1
	Fn5002(m, aB+71, e, aB+1555)
	a = m.M
	k = 0
	goto d
e:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = m.G12
	if aT == aU {
		goto x
	}
	p = g
	V = b + 60
	l = 0
	W = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	c = Fn4996(m, p, V, W)
	a = m.M
	if l == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	j = 903
	if c == 0 {
		e = j
		goto a
	}
	aV = m.G18
	if c == aV {
		goto l
	}
	aW = m.G17
	if c == aW {
		goto l
	}
	aX = m.G5
	if c != aX {
		goto z
	}
l:
	aY = m.G18
	ac = base.B2i32(c == aY)
A:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if ac != 0 {
		goto B
	}
	af = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[59])))
	D = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, D, a0)
	a = m.M
	if q == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		h = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
	h = q
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = m.G12
	if a4 == a5 {
		goto D
	}
	an = b + 60
	r = h
	n = 0
	ao = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	d = Fn4996(m, r, an, ao)
	a = m.M
	if n == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if d == 0 {
		e = j
		goto a
	}
	a6 = m.G18
	if d == a6 {
		goto p
	}
	a7 = m.G17
	if d == a7 {
		goto p
	}
	a8 = m.G5
	if d != a8 {
		goto F
	}
p:
	a9 = m.G18
	au = base.B2i32(d == a9)
G:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if au == 0 {
		goto H
	}
B:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		k = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
	k = f
	goto d
I:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto r
	}
	aQ = m.G22
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, O, aR)
	a = m.M
	if aS != 0 {
		goto J
	}
	e = 903
	goto a
K:
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[59])))
	A = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[77])))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aL, A, aM)
	a = m.M
	if o == 0 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		g = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	g = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	f = u
	goto h
j:
	aG = m.G1
	aH = Fn5104(m, l3, l1+l2<<2, b+56, b+52, l2, y, aG+102)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto K
	}
	if l2 != 0 {
		f = i
		goto h
	}
	if i != 0 {
		f = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 102
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 124857
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+124398, b+32)
	a = m.M
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
r:
	P = Fn5005(m, A)
	a = m.M
	if P != 0 {
		g = P
		goto e
	}
	e = 903
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
x:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto s
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	p = B
	V = b + 56
	l = C
	W = 2
	goto y
t:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		e = j
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = j
	goto a
z:
	ab = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ab < 0 {
		w = c
		goto t
	}
	ac = ab
	goto A
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[79])))
	ay = Fn4996(m, bb, b+60, -2147483647)
	a = m.M
	if ay != 0 {
		k = ay
		goto d
	}
	e = 906
	goto a
C:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ah, a2)
	a = m.M
	if a3 == 0 {
		e = j
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn5005(m, D)
	a = m.M
	if ai == 0 {
		e = j
		goto a
	}
	h = ai
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	an = b + 56
	r = E
	n = F
	ao = 2
	goto E
F:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if at < 0 {
		w = d
		goto t
	}
	au = at
	goto G
}
func Fn5955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 110103
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124398, b)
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
	Fn5680(m, aD+110052, 504, aD+3791)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 110103
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[82])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[83])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[84])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[86])))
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
	Fn5680(m, at+110052, 504, at+3791)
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
	aM = Fn5882(m, l3, H, b+64, b+56, l2, p, aL+110103)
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
	aH = Fn5882(m, l3, H, b+64, b+56, l2, p, aG+110103)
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
	W = Fn5683(m, E)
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
func Fn5956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 116685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124398, b)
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
	Fn5680(m, aD+116634, 505, aD+3791)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 116685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[82])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[88])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[86])))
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
	Fn5680(m, at+116634, 505, at+3791)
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
	aM = Fn5882(m, l3, H, b+64, b+56, l2, p, aL+116685)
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
	aH = Fn5882(m, l3, H, b+64, b+56, l2, p, aG+116685)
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
	W = Fn5683(m, E)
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
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 116219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124398, b)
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
	Fn5680(m, aD+116168, 506, aD+3791)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 116219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[82])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[89])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[86])))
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
	Fn5680(m, at+116168, 506, at+3791)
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
	aM = Fn5882(m, l3, H, b+64, b+56, l2, p, aL+116219)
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
	aH = Fn5882(m, l3, H, b+64, b+56, l2, p, aG+116219)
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
	W = Fn5683(m, E)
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
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 115424
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124398, b)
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
	Fn5680(m, aD+115373, 507, aD+3791)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 115424
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[82])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[90])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[86])))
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
	Fn5680(m, at+115373, 507, at+3791)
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
	aM = Fn5882(m, l3, H, b+64, b+56, l2, p, aL+115424)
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
	aH = Fn5882(m, l3, H, b+64, b+56, l2, p, aG+115424)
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
	W = Fn5683(m, E)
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
func Fn5959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 114507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+124398, b)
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
	Fn5680(m, aD+114456, 508, aD+3791)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 114507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27538
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+124398, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[82])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[91])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[86])))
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
	Fn5680(m, at+114456, 508, at+3791)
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
	aM = Fn5882(m, l3, H, b+64, b+56, l2, p, aL+114507)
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
	aH = Fn5882(m, l3, H, b+64, b+56, l2, p, aG+114507)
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
	W = Fn5683(m, E)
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
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, q, J, z, K, A, L, aI, aJ, B, N, C, O int32
	var r, aK, aL, aM, aN, aO, P, D, E, Q, aP, R, S, F, g, h int32
	var aQ, aR, aS, aT, T, c, U, aU, V, aV, G, aW, i, W, X, aX int32
	var aY, aZ, Y, d, a0, Z, a1, aa, a2, a3, e, ab, ac, ad, a4, a5 int32
	var ae, j, af, ag, a6, a7, ah, ai, aj, ak, al, am, an, ao, k, l int32
	var ap, aq, ar, as, s, at, au, n, av, H, aw, t, u, ax, ay, f int32
	var v, az, aA, o, w, a8, a9, ba, x, aB, aC, y, aD, aE, aF, p int32
	var bb int64
	_, _ = aM, ba
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto j
	}
	J = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 113569
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+124398, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aF = m.G1
	Fn5680(m, aF+113518, 509, aF+3791)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 113569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124398, b+32)
	a = m.M
	goto b
z:
	o = g + 2
	goto a
A:
	o = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[82])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[87])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
l:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[92])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto D
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	e = a2
E:
	if e == 0 {
		ao = d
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
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = 0
	j = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483646), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if j == 0 {
		k = ae
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ah != 0 {
		t = ah
		u = c
		goto G
	}
	n = 509
f:
	av = m.G1
	Fn5680(m, av+113518, n, av+3791)
	a = m.M
	H = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == H {
		f = H
		goto h
	}
	t = H
	u = aw
G:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		f = t
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		f = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = f
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		p = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
t:
	P = (2 - l2) & 3
	if P == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 56 + l2<<2
	Q = P
I:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP == 0 {
		o = D
		goto a
	}
	R = D + 1
	S = Q + -1
	if S != 0 {
		D = R
		E = E + 4
		Q = S
		goto I
	}
	F = R
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = F
	h = b + 56 + F<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		o = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aR != 0 {
		goto K
	}
	o = g + 1
	goto a
w:
	aN = m.G1
	aO = Fn5882(m, l3, J, b+64, b+56, l2, q, aN+113569)
	a = m.M
	if aO < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aI = m.G1
	aJ = Fn5882(m, l3, J, b+64, b+56, l2, q, aI+113569)
	a = m.M
	if aJ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aS == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT == 0 {
		goto A
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto J
	}
	goto e
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	s = 510
	if l == 0 {
		n = s
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		n = s
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		n = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = s
	goto f
m:
	k = ao
	l = 0
	goto p
v:
	ao = 0
	goto m
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn5683(m, G)
	a = m.M
	if Y == 0 {
		goto v
	}
	d = Y
	goto l
D:
	a3 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	e = a3
	goto E
}
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, q, J, z, K, A, L, aI, aJ, B, N, C, O int32
	var r, aK, aL, aM, aN, aO, P, D, E, Q, aP, R, S, F, g, h int32
	var aQ, aR, aS, aT, T, c, U, aU, V, aV, G, aW, i, W, X, aX int32
	var aY, aZ, Y, d, a0, Z, a1, aa, a2, a3, e, ab, ac, ad, a4, a5 int32
	var ae, j, af, ag, a6, a7, ah, ai, aj, ak, al, am, an, ao, k, l int32
	var ap, aq, ar, as, s, at, au, n, av, H, aw, t, u, ax, ay, f int32
	var v, az, aA, o, w, a8, a9, ba, x, aB, aC, y, aD, aE, aF, p int32
	var bb int64
	_, _ = aM, ba
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto j
	}
	J = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 112681
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+124398, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aF = m.G1
	Fn5680(m, aF+112630, 512, aF+3791)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 112681
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+124398, b+32)
	a = m.M
	goto b
z:
	o = g + 2
	goto a
A:
	o = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[82])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[87])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
l:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[93])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto D
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	e = a2
E:
	if e == 0 {
		ao = d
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
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = 0
	j = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483646), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if j == 0 {
		k = ae
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ah != 0 {
		t = ah
		u = c
		goto G
	}
	n = 512
f:
	av = m.G1
	Fn5680(m, av+112630, n, av+3791)
	a = m.M
	H = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == H {
		f = H
		goto h
	}
	t = H
	u = aw
G:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		f = t
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		f = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = f
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		p = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
t:
	P = (2 - l2) & 3
	if P == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 56 + l2<<2
	Q = P
I:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP == 0 {
		o = D
		goto a
	}
	R = D + 1
	S = Q + -1
	if S != 0 {
		D = R
		E = E + 4
		Q = S
		goto I
	}
	F = R
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = F
	h = b + 56 + F<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		o = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aR != 0 {
		goto K
	}
	o = g + 1
	goto a
w:
	aN = m.G1
	aO = Fn5882(m, l3, J, b+64, b+56, l2, q, aN+112681)
	a = m.M
	if aO < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aI = m.G1
	aJ = Fn5882(m, l3, J, b+64, b+56, l2, q, aI+112681)
	a = m.M
	if aJ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aS == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT == 0 {
		goto A
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto J
	}
	goto e
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	s = 513
	if l == 0 {
		n = s
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		n = s
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		n = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = s
	goto f
m:
	k = ao
	l = 0
	goto p
v:
	ao = 0
	goto m
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn5683(m, G)
	a = m.M
	if Y == 0 {
		goto v
	}
	d = Y
	goto l
D:
	a3 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	e = a3
	goto E
}
func Fn6495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aL, b, aM, x, H, aN, aO, l, aP, y, I, aQ, z, J, r int32
	var aR, aS, aT, K, L, N, A, O, s, P, h, Q, t, R, aU, aV int32
	var aW, S, T, aX, e, U, aY, aZ, a0, B, C, V, W, X, Y, f int32
	var g, Z, aa, a1, a2, a3, a4, i, ab, o, ac, ad, ae, af, ag, ah int32
	var ai, aj, a5, u, ak, a6, a7, a8, al, a9, c, ba, bb, bc, bd, D int32
	var E, am, an, ao, ap, aq, ar, p, n, be, bf, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, bg, bh, bi, aD, bj, bk, bl, v, aE, aF int32
	var j, F, aG, aH, d, aI, k, w, aJ, aK, q int32
	var bm int64
	_, _, _, _, _ = aT, aW, a8, bi, bl
	G = 0
	aL = m.G0
	b = aL - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	aM = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	if l3 == G {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x <= -1 {
		goto b
	}
	if x == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	H = 0
	aN = m.G1
	aO = Fn6461(m, l3, l1+l2<<2, b+96, b+92, H, x, aN+42674)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO < H {
		goto q
	}
	if l != 0 {
		P = l
		goto r
	}
	aP = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[95])))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= I {
		s = y
		goto j
	}
	A = y
	O = I
s:
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
	s = A
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	P = s
r:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if t != 0 {
		goto t
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 16392
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, R+62460, b)
	a = m.M
	d = 219
a:
	aI = m.G1
	Fn6377(m, aI+42443, d, aI+2793)
	a = m.M
	k = 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		q = k
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		q = k
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		q = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = k
d:
	m.G0 = b + 112
	return q
b:
	N = m.G1
	Fn6377(m, N+42443, 218, N+2793)
	a = m.M
	q = 0
	goto d
q:
	if l == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 42674
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 27538
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+124398, b+64)
	a = m.M
	goto b
h:
	if l2 != 0 {
		goto i
	}
	aQ = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[95])))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if J < 1073741824 {
		A = z
		O = J
		goto s
	}
	s = z
	goto j
t:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		e = t
		U = Q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e = aX
	U = T
u:
	aY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aY == 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = m.G12
	if aZ == a0 {
		goto w
	}
	f = 0
	g = e
	Z = b + 96 | 4
	aa = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	a3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	a4 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[96])))
	if i == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
z:
	o = m.Env.PyObject_Vectorcall(m, g, Z, aa, i)
	a = m.M
	if f == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if o != 0 {
		goto A
	}
	d = 219
	goto a
c:
	F = 219
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		d = F
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = F
	goto a
B:
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 20880
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, aD+62460, b+48)
	a = m.M
	v = 220
	if c == 0 {
		d = v
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		d = v
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = v
	goto a
v:
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC + 20880
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, aC+62460, b+16)
	a = m.M
	if e != 0 {
		j = e
		goto c
	}
	d = 219
	goto a
w:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
C:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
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
	f = C
	g = B
	Z = b + 96
	aa = 2
	goto x
y:
	if f == 0 {
		j = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		j = g
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	goto c
A:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	a5 = m.G17
	if o == a5 {
		goto E
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if u != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 49245
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, ak+62460, b+32)
	a = m.M
	d = 220
	goto a
E:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		k = ax
		goto e
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	k = az
	goto e
F:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		c = u
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = a9
G:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bb == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G12
	if bc == bd {
		goto H
	}
	aq = -2147483647
	ar = b + 100
	p = c
	n = 0
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	as = Fn6370(m, p, ar, aq)
	a = m.M
	if n == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if as != 0 {
		k = as
		goto e
	}
	d = 220
	goto a
H:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
J:
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = an + 1
K:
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
	aq = 2
	ar = b + 96
	p = D
	n = E
	goto I
}
func Fn6989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bt = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 124857
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+124398, b)
	a = m.M
b:
	ay = m.G1
	Fn6861(m, ay+98371, 86, ay+2570)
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
	d = Fn6867(m, n, b+64|4, -2147483648)
	a = m.M
	if d != 0 {
		goto u
	}
	R = 0
	h = n
	i = R
	j = R
a:
	Fn6840(m, h)
	a = m.M
	Fn6840(m, i)
	a = m.M
	Fn6840(m, j)
	a = m.M
	av = m.G1
	Fn6861(m, av+98371, 87, av+2570)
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
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[98])))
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
	aC = Fn6966(m, l3, l1+l2<<2, b+64, b+60, l2, z, aB+99176, K)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 99176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 124857
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+124398, b+32)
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
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[100])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[99])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[101])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+64))
	if ac == 0 {
		goto H
	}
	a6 = m.G1
	a7 = m.Env.Py_EnterRecursiveCall(m, a6+12755)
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
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[103])))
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
	aq = Fn6980(m, b+64, 4, br+bs+H, am<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(am)>>(uint(H)%32))&ap|(al<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(al)>>(uint(H)%32))&ap))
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
	m.Env.PyErr_SetString(m, bb, a9+51292)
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[99])))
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
func Fn7402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aE, b, aF, y, z, I, A, aG, aH, g, t, aI, aJ, aK, u int32
	var J, v, K, aL, B, aM, n, L, w, aN, aO, aP, N, O, P, aQ int32
	var aR, aS, Q, d, aT, aU, C, D, R, S, T, U, V, j, o, W int32
	var X, k, Y, Z, aa, ab, ac, aV, E, aW, p, ad, ae, aX, aY, aZ int32
	var af, e, a0, a1, F, G, ag, ah, ai, aj, q, ak, l, al, c, am int32
	var an, ao, ap, a2, a3, a4, a5, aq, ar, h, as, a6, a7, r, at, au int32
	var av, aw, ax, ay, f, az, aA, i, x, aB, aC, aD, s int32
	var a8 int64
	_, _ = aK, aP
	H = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aF = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == H {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 16634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 124857
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, w+124398, b)
	a = m.M
b:
	aD = m.G1
	Fn7328(m, aD+16608, 111, aD+2057)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = i
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		s = i
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = i
	goto c
a:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		i = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = f
	goto d
m:
	f = 0
	goto a
e:
	ay = m.G1
	Fn7328(m, ay+16608, 117, ay+2057)
	a = m.M
	goto m
f:
	ax = m.G1
	Fn7328(m, ax+16608, 115, ax+2057)
	a = m.M
	i = 0
	goto d
g:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G12
	if aT == aU {
		goto x
	}
	V = b + 68
	j = 0
	o = d
	W = -2147483648
y:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	k = Fn7321(m, o, V, W)
	a = m.M
	if j == X {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if k == 0 {
		goto f
	}
	ac = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105])))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[107])))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aV, E, aW)
	a = m.M
	if p == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		e = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	e = p
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = m.G12
	if a0 == a1 {
		goto A
	}
	q = e
	ak = b + 68
	l = 0
	al = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c = Fn7321(m, q, ak, al)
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
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if c == 0 {
		goto e
	}
	a2 = m.G18
	if c == a2 {
		goto q
	}
	a3 = m.G17
	if c == a3 {
		goto q
	}
	a4 = m.G5
	if c != a4 {
		goto C
	}
q:
	a5 = m.G18
	ar = base.B2i32(c == a5)
D:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar == 0 {
		goto E
	}
	if 1073741823 < h {
		goto r
	}
	as = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a6 = m.G18
	a7 = m.G17
	if v == k {
		goto F
	}
	r = a6
G:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		f = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	f = r
	goto a
H:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto I
	}
	aQ = m.G22
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, P, aR)
	a = m.M
	if aS == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	Q = Fn7330(m, B)
	a = m.M
	if Q == 0 {
		goto f
	}
	d = Q
	goto g
J:
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	K = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[105])))
	B = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[106])))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aL, B, aM)
	a = m.M
	if n == 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		d = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	d = n
	goto g
k:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto j
l:
	A = 0
	aG = m.G1
	aH = Fn7379(m, l3, l1+l2<<2, b+64, A, b+60, l2, y, aG+16634, A)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < A {
		goto J
	}
	if l2 != 0 {
		v = g
		goto j
	}
	if g != 0 {
		v = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 16634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 124857
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+124398, b+32)
	a = m.M
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
x:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
N:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto s
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	V = b + 64
	j = D
	o = C
	W = 1
	goto y
z:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto O
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, ae, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	af = Fn7330(m, E)
	a = m.M
	if af == 0 {
		goto e
	}
	e = af
	goto o
A:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
P:
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	q = F
	ak = b + 64
	l = G
	al = 3
	goto B
R:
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
	aw = m.G1
	Fn7328(m, aw+16608, 117, aw+2057)
	a = m.M
	goto m
C:
	aq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aq < 0 {
		goto R
	}
	ar = aq
	goto D
E:
	if 1073741823 < h {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
F:
	r = a7
	goto G
}
func Fn7418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 9228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124398, b)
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
	Fn7328(m, ay+9191, 198, ay+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 9228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27538
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+124398, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[110])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[111])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[112])))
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
	aH = Fn7379(m, l3, G, b+56, y, b+72, l2, n, aG+9228, y)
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
	aC = Fn7379(m, l3, G, b+56, v, b+72, l2, n, aB+9228, v)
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
	Fn7328(m, ao+9191, 203, ao+2057)
	a = m.M
	goto s
l:
	an = m.G1
	Fn7328(m, an+9191, 202, an+2057)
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
	Fn7328(m, am+9191, 203, am+2057)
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
func Fn8926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, F, aB, G, w, x, H, y, I, aC, aD, J, l, K, z int32
	var aE, n, aF, aG, aH, o, L, N, p, O, A, B, P, q, Q, e int32
	var aI, R, S, aJ, aK, g, aL, T, U, V, aM, aN, aO, r, W, X int32
	var Y, C, D, Z, aa, ab, ac, h, ad, i, ae, d, af, ag, ah, ai int32
	var aP, aQ, aR, aS, aT, aU, aV, s, aj, ak, al, aW, t, am, an, ao int32
	var c, E, ap, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, aq, ar, j, as, at, au, av, f, u, aw, ax int32
	var v, ay, az, k int32
	var bf int64
	_, _, _, _, _ = aH, aL, aO, aZ, be
	aA = m.G0
	b = aA - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	bf = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 72670
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	T = g + 6718
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto y
	}
	U = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto A
	}
	V = g + 27538
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+124398, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	Y = m.G1
	Fn8736(m, Y+72615, 534, Y+3760)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = Fn8729(m, i, ad, ae)
	a = m.M
	if h == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	aP = m.G5
	if d != aP {
		goto C
	}
	aQ = m.G1
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+62359)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	au = d
D:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a:
	av = m.G1
	Fn8736(m, av+72615, 538, av+3760)
	a = m.M
	f = 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		k = f
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		k = f
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = f
	goto d
E:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
F:
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
G:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	h = D
	ad = b + 88
	i = C
	ae = 2
	goto o
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = m.G12
	if aJ == aK {
		goto E
	}
	h = 0
	ad = b + 92
	i = e
	ae = -2147483647
	goto o
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto s
	case 1:
		goto I
	default:
		goto v
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
m:
	aC = m.G1
	aD = Fn8873(m, l3, l1+l2<<2, b+88, b+104, l2, w, aC+72670)
	a = m.M
	if aD < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		z = J
		goto J
	}
	l = *(*int32)(unsafe.Add(a, uint32(G)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	z = l
J:
	if l2 != 0 {
		e = z
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		e = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 72670
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 124857
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+124398, b+64)
	a = m.M
	goto g
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto m
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto n
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if A != 0 {
		e = A
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	e = q
	goto f
I:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	A = p
	goto s
w:
	T = g + 7192
	goto x
y:
	U = 1
	goto z
A:
	V = g + 124857
	goto B
C:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G16
	if aT != aU {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV != 1 {
		goto R
	}
	c = d
b:
	E = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if E != 0 {
		goto S
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 23859
	aX = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, ap+62460, b+32)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto a
	}
	au = c
	goto D
t:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = ao
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	aW = m.G16
	t = Fn8729(m, aW, b+92, -2147483647)
	a = m.M
	if t == al {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		c = t
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		c = t
		goto b
	}
	ao = t
	goto t
R:
	s = m.Env.PyDict_Copy(m, d)
	a = m.M
	if s == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		c = s
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak == 0 {
		ao = s
		goto t
	}
	c = s
	goto b
T:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= j {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto e
S:
	a0 = m.G5
	if E == a0 {
		a1 = m.G1
		a2 = m.G15
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
		m.Env.PyErr_SetString(m, a3, a1+62359)
		a = m.M
		goto k
	}
	a4 = m.Env.PyDict_Update(m, c, E)
	a = m.M
	if -1 < a4 {
		goto T
	}
	a5 = m.G4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_ExceptionMatches(m, a6)
	a = m.M
	if a7 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = m.G1
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, bb+55268, b+48)
	a = m.M
	goto k
}
func Fn8963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, o, I, y, J, z, K, aC, aD, A, L, B, N int32
	var p, aE, aF, aG, aH, aI, O, C, D, P, aJ, Q, R, E, f, g int32
	var aK, aL, aM, aN, S, q, e, T, U, aO, aP, V, aQ, aR, aS, c int32
	var W, F, aT, X, Y, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var r, a5, s, G, Z, d, aa, a6, a7, a8, ab, ac, j, ad, ae, a9 int32
	var ba, af, ag, ah, ai, aj, h, i, ak, al, am, an, ao, ap, aq, k int32
	var t, ar, as, u, at, au, l, v, bb, bc, bd, w, av, aw, x, ax int32
	var ay, az, n int32
	var be int64
	_, _ = aG, bd
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 84042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124398, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	az = m.G1
	Fn8736(m, az+84002, 1002, az+3760)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 84042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27538
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+124398, b+32)
	a = m.M
	goto b
x:
	l = f + 2
	goto a
y:
	l = f + 3
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
z:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = m.G16
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[117])))
	if U == aO {
		goto A
	}
	aQ = m.G35
	if U != aQ {
		goto B
	}
A:
	aR = Fn8894(m, q, V)
	a = m.M
	c = aR
C:
	W = 0
	if c != 0 {
		goto D
	}
	h = 0
	i = W
m:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if i == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	aq = m.G1
	Fn8736(m, aq+84002, 1013, aq+3760)
	a = m.M
	k = 0
E:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		n = k
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		n = k
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = k
	goto d
o:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 56 + l2<<2
	P = O
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		l = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto G
	}
	E = Q
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 56 + E<<2
H:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if aK == 0 {
		l = f
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aL != 0 {
		goto I
	}
	l = f + 1
	goto a
u:
	aH = m.G1
	aI = Fn8873(m, l3, I, b+80, b+56, l2, o, aH+84042)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto o
k:
	if l2 != 2 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aC = m.G1
	aD = Fn8873(m, l3, I, b+80, b+56, l2, o, aC+84042)
	a = m.M
	if aD < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto l
I:
	aM = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aM == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aN == 0 {
		goto y
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto H
	}
	goto e
B:
	aS = m.Env.PyObject_GetItem(m, q, V)
	a = m.M
	c = aS
	goto C
D:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = m.G27
	if F != aT {
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X <= 1073741823 {
		goto O
	}
	d = c
j:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = 31
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = Fn8908(m, b+80, 3, a8+ab, ac<<25>>(uint(ab)%32)+int32(uint32(ac)>>2)&7)
	a = m.M
	if j == 0 {
		h = d
		i = W
		goto m
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	af = m.Env.PyObject_VectorcallMethod(m, ba, b+68, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if af != 0 {
		k = af
		goto E
	}
	goto f
s:
	if 1073741823 < G {
		d = s
		goto j
	}
	Z = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		d = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = s
	goto j
N:
	aU = m.G26
	if F != aU {
		goto P
	}
	aV = m.G26
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = aX
t:
	if r != 0 {
		goto Q
	}
	h = 0
	i = c
	goto m
O:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	s = c
	G = Y
	goto s
P:
	aY = m.G10
	if F == aY {
		aZ = m.G10
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
		a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		r = a1
		goto t
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[121])))
	a4 = m.Env.PyObject_Format(m, c, a3)
	a = m.M
	r = a4
	goto t
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r
	G = a5
	goto s
}
func Fn9025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	be = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 63753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27538
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+124398, b)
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
	Fn8736(m, aE+63713, 2159, aE+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 63753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, y+124398, b+32)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[124])))
	if X == aT {
		goto y
	}
	aV = m.G35
	if X != aV {
		goto z
	}
y:
	aW = Fn8894(m, d, Y)
	a = m.M
	e = aW
A:
	if e == 0 {
		goto B
	}
	aY = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[125])))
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
	aN = Fn8873(m, l3, N, b+56, b+72, l2, q, aM+63753)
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
	aI = Fn8873(m, l3, N, b+56, b+72, l2, q, aH+63753)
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
	Fn8736(m, av+63713, 2168, av+3760)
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
	Fn8736(m, aq+63713, n, aq+3760)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[127])))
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
func Fn9031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, D, aB, o, E, v, F, w, G, aC, aD, x, H, y, I int32
	var p, aE, aF, aG, aH, aI, J, z, A, K, aJ, L, N, B, h, i int32
	var aK, aL, aM, aN, O, k, c, d, P, aO, aP, aQ, Q, aR, aS, aT int32
	var R, aU, aV, aW, S, aX, T, aY, U, aZ, a0, e, a1, V, a2, W int32
	var a3, a4, j, X, Y, a5, a6, q, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, a7, r, C, aq, f, ar, as int32
	var g, at, au, l, s, a8, a9, ba, t, av, aw, u, ax, ay, az, n int32
	var bb int64
	_, _ = aG, ba
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bb = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80418
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27538
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+124398, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	az = m.G1
	Fn8736(m, az+80378, 2268, az+3760)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 80418
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+124398, b+32)
	a = m.M
	goto c
y:
	l = h + 2
	goto a
z:
	l = h + 3
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto g
	}
	P = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[128])))
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[129])))
	aQ = m.Env.PyDict_SetItem(m, d, aO, aP)
	a = m.M
	if aQ < 0 {
		goto j
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[130])))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[131])))
	aT = m.Env.PyDict_SetItem(m, d, aR, aS)
	a = m.M
	if aT < 0 {
		goto j
	}
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[132])))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	aW = m.Env.PyDict_SetItem(m, d, aU, aV)
	a = m.M
	if aW < 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
A:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[134])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if U == 0 {
		goto B
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aZ
C:
	if e == 0 {
		goto n
	}
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[129])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto D
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	j = a3
E:
	if j == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483644), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if q == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto F
	}
	f = d
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		g = f
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		g = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
k:
	if k == 0 {
		n = g
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		n = g
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto e
s:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto G
	}
	z = l2
	A = b + 56 + l2<<2
	K = J
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ == 0 {
		l = z
		goto a
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto H
	}
	B = L
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 56 + B<<2
I:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		l = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto J
	}
	l = h + 1
	goto a
v:
	aH = m.G1
	aI = Fn8873(m, l3, E, b+64, b+56, l2, o, aH+80418)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aC = m.G1
	aD = Fn8873(m, l3, E, b+64, b+56, l2, o, aC+80418)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto m
J:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto z
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto I
	}
	goto f
t:
	if 1073741823 < C {
		f = r
		goto h
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
	goto h
b:
	ap = m.G1
	Fn8736(m, ap+80378, 2279, ap+3760)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 0
	C = a7
	goto t
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if e == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	aj = m.G1
	Fn8736(m, aj+80378, 2278, aj+3760)
	a = m.M
	ak = 0
	if c != 0 {
		f = ak
		goto h
	}
	g = ak
	goto k
j:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
B:
	a0 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = a0
	goto C
D:
	a4 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	j = a4
	goto E
F:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	r = d
	C = ag
	goto t
}
func Fn10691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, W, b, c, l, n, t, o, X, Y, Z, aa, u, ab, ac, ad int32
	var ae, v, af, ag, ah, ai, w, aj, ak, al, am, x, an, ao, ap, aq int32
	var y, ar, as, at, au, z, av, aw, ax, ay, A, az, aA, aB, aC, B int32
	var aD, aE, aF, aG, C, aH, aI, aJ, aK, D, aL, aM, aN, h, aO, aP int32
	var aQ, p, E, aR, d, aS, F, aT, G, aU, aV, aW, e, aX, H, aY int32
	var I, aZ, a0, a1, f, a2, J, a3, K, a4, a5, a6, L, a7, a8, a9 int32
	var N, ba, q, i, O, P, bb, Q, j, bc, bd, be, r, k, R, S int32
	var T, U, V int32
	var g, bf, bg, bh, bi, bj, bk int64
	_, _ = aQ, be
	s = 0
	W = m.G0
	b = W - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == s {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 16540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 124857
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, j+124398, b)
	a = m.M
a:
	r = 0
m:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+r)))
	if k == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	T = r + 4
	if T != 44 {
		r = T
		goto m
	}
	U = m.G1
	Fn10566(m, U+16516, 121, U+2275)
	a = m.M
	V = 0
n:
	m.G0 = b + 160
	return V
c:
	a9 = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < N {
		goto o
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = N + 1
o:
	q = 0
p:
	i = *(*int32)(unsafe.Add(a, uint32(b+112+q)))
	if i == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	bb = m.G5
	Q = q + 4
	if Q != 44 {
		q = Q
		goto p
	}
	V = bb
	goto n
e:
	if l2 != 1 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	aR = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d < 1073741824 {
		goto r
	}
	aS = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
s:
	aT = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
g:
	aV = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	aW = m.G17
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	if e < 1073741824 {
		goto t
	}
	aX = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
u:
	aY = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
h:
	a0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	if f < 1073741824 {
		goto v
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
i:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
j:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = m.G52
	L = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < L {
		goto w
	}
	a7 = m.G52
	*(*int32)(unsafe.Add(a, uint32(a7))) = L + 1
w:
	a8 = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	goto c
f:
	o = 0
	X = m.G1
	Y = Fn10684(m, l3, l1+l2<<2, b+64, o, b+112, l2, l, X+16540, o)
	a = m.M
	if Y < o {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z != 0 {
		goto x
	}
	aa = m.G18
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < u {
		goto y
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(ab))) = u + 1
y:
	ac = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad != 0 {
		goto z
	}
	ae = m.G18
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v {
		goto A
	}
	af = m.G18
	*(*int32)(unsafe.Add(a, uint32(af))) = v + 1
A:
	ag = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		goto B
	}
	ai = m.G18
	w = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < w {
		goto C
	}
	aj = m.G18
	*(*int32)(unsafe.Add(a, uint32(aj))) = w + 1
C:
	ak = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto D
	}
	am = m.G17
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < x {
		goto E
	}
	an = m.G17
	*(*int32)(unsafe.Add(a, uint32(an))) = x + 1
E:
	ao = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
D:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		goto F
	}
	aq = m.G17
	y = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < y {
		goto G
	}
	ar = m.G17
	*(*int32)(unsafe.Add(a, uint32(ar))) = y + 1
G:
	as = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
F:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at != 0 {
		goto H
	}
	au = m.G17
	z = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < z {
		goto I
	}
	av = m.G17
	*(*int32)(unsafe.Add(a, uint32(av))) = z + 1
I:
	aw = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax != 0 {
		goto J
	}
	ay = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < A {
		goto K
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = A + 1
K:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
J:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aB != 0 {
		goto L
	}
	aC = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < B {
		goto M
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = B + 1
M:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
L:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF != 0 {
		goto N
	}
	aG = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < C {
		goto O
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = C + 1
O:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ != 0 {
		goto P
	}
	aK = m.G52
	D = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < D {
		goto Q
	}
	aL = m.G52
	*(*int32)(unsafe.Add(a, uint32(aL))) = D + 1
Q:
	aM = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
P:
	if l2 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 16540
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 124857
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, h+124398, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	goto f
S:
	G = m.G18
	*(*int32)(unsafe.Add(a, uint32(G))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if 1073741821 < d {
		goto g
	}
	aU = m.G18
	*(*int32)(unsafe.Add(a, uint32(aU))) = d + 3
	goto g
r:
	F = m.G18
	*(*int32)(unsafe.Add(a, uint32(F))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if d != 1073741823 {
		goto S
	}
	goto s
T:
	I = m.G17
	*(*int32)(unsafe.Add(a, uint32(I))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	if 1073741821 < e {
		goto h
	}
	aZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e + 3
	goto h
t:
	H = m.G17
	*(*int32)(unsafe.Add(a, uint32(H))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	if e != 1073741823 {
		goto T
	}
	goto u
U:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	if 1073741821 < f {
		goto j
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = f + 3
	goto j
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	if f != 1073741823 {
		goto U
	}
	goto i
	goto i
}
func Fn10736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10582(m, l0)
	a = m.M
	goto k
a:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == 0 {
		goto c
	}
	aM = m.G1
	Fn10701(m)
	a = m.M
	Fn10566(m, aM+37340, e, aM+2275)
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
	m.Env.PyErr_SetString(m, aU, aS+36494)
	a = m.M
	e = F
	goto a
B:
	G = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[142])))
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[143])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144])))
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
	i = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[145])))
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
	j = Fn10563(m, q, ag, ah, ai)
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
	J = Fn10572(m, x)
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
	O = Fn10572(m, y)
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
	bg = Fn10593(m, bf, b+28)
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
	Fn10737(m, t)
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
func Fn11730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, R, aZ, S, D, E, T, F, a0, a1, g, s, U, t, V int32
	var a2, W, a3, G, X, H, Y, I, Z, j, a4, aa, a5, h, a6, ab int32
	var ac, a7, a8, a9, ad, ae, u, af, ag, ah, v, ai, w, x, aj, ba int32
	var J, bb, k, ak, al, am, bc, bd, be, K, bf, L, i, an, y, bg int32
	var N, bh, bi, ao, bj, bk, l, O, ap, aq, ar, as, bl, P, bm, n int32
	var at, au, bn, bo, bp, av, d, bq, br, z, e, aw, ax, ay, az, bs int32
	var aA, Q, bt, aB, o, p, f, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, A, aO, aP, aQ, aR, aS, c, aT, q, B, aU, aV, C int32
	var aW, aX, r int32
	var bu int64
	_ = a9
	aY = m.G0
	b = aY - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	R = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D <= -1 {
		goto b
	}
	if D == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 27741
	a6 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	if -1 < l2 {
		goto z
	}
	ab = h + 7192
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if -1 < l2 {
		goto B
	}
	ac = h + 27538
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, h+124398, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	ah = m.G1
	Fn11507(m, ah+27722, 1221, ah+2541)
	a = m.M
	r = 0
c:
	m.G0 = b + 48
	return r
l:
	aj = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[148])))
	J = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[149])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if k == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		y = k
		goto f
	}
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	L = al
	i = k
E:
	if 1073741823 < L {
		y = i
		goto f
	}
	an = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = i
f:
	bg = m.G5
	if x == bg {
		goto m
	}
	if w == y {
		goto m
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	ao = 1238
	bj = m.G9
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	l = Fn11494(m, bk, b+36, -2147483647, N)
	a = m.M
	if l == N {
		c = ao
		goto a
	}
	O = 0
	Fn11542(m, l, O, O, O)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		c = ao
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	ar = 1238
	if aq == 0 {
		aR = ar
		aS = l
		goto n
	}
	c = ar
a:
	aT = m.G1
	Fn11507(m, aT+27722, c, aT+2541)
	a = m.M
	q = 0
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		r = q
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		r = q
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = q
	goto c
d:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	w = v
	x = ai
	goto l
G:
	if g == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		goto y
	}
k:
	F = 0
	a0 = m.G1
	a1 = Fn11625(m, l3, l1+l2<<2, b+32, F, b+24, l2, D, a0+27741, F)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 < F {
		goto G
	}
	if g != 0 {
		t = g
		goto J
	}
	s = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	t = s
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if V != 0 {
		w = t
		x = V
		goto l
	}
	a2 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < W {
		v = t
		goto d
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = W + 1
	v = t
	goto d
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		v = j
		goto d
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
	v = j
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
	j = I
	goto h
H:
	H = *(*int32)(unsafe.Add(a, uint32(S)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		j = H
		goto h
	}
	I = H
	Z = Y
	goto o
I:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if X < 1073741824 {
		I = G
		Z = X
		goto o
	}
	j = G
	goto h
z:
	ab = h + 6718
	goto A
B:
	ac = h + 124857
	goto C
D:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto p
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, am, bd)
	a = m.M
	if be != 0 {
		goto M
	}
	c = 1237
	goto a
p:
	K = Fn11510(m, J)
	a = m.M
	if K != 0 {
		goto N
	}
	c = 1237
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
N:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bf
	i = K
	goto E
n:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = aR
	goto a
m:
	as = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[148])))
	P = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[150])))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bl, P, bm)
	a = m.M
	if n == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		d = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	d = n
q:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G12
	if bq != br {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
R:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	bs = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[151])))
	if aA == 0 {
		goto S
	}
	o = z
	p = e
	f = aA
	aC = b + 32
	aD = 2
T:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
U:
	aF = m.Env.PyObject_Vectorcall(m, o, aC, aD, f)
	a = m.M
	if p == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if aF != 0 {
		q = aF
		goto F
	}
	c = 1240
	goto a
O:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, au, bo)
	a = m.M
	if bp != 0 {
		goto V
	}
	c = 1240
	goto a
u:
	av = Fn11510(m, P)
	a = m.M
	if av != 0 {
		d = av
		goto q
	}
	c = 1240
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if aO <= 1073741823 {
		goto W
	}
	c = 1240
	goto a
S:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	A = z
	goto v
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	bt = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[151])))
	if aB == Q {
		A = d
		goto v
	}
	o = d
	p = Q
	f = aB
	aC = b + 36
	aD = -2147483647
	goto T
W:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	aQ = 1240
	if aP != 0 {
		c = aQ
		goto a
	}
	aR = aQ
	aS = A
	goto n
}
