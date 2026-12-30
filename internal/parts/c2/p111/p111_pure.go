//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p110"
	"unsafe"
)

func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bd = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 39701
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 104795
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+104387, b+16)
	a = m.M
a:
	aC = m.G1
	Fn225(m, aC+39651, 445, aC+2828)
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
	aR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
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
	Fn225(m, au+39651, l, au+2828)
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
	L = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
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
	aG = Fn351(m, l3, l1+l2<<2, b+72, z, b+68, l2, x, aF+39701, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 39701
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 104795
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+104387, b+48)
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
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, a8+52717, b)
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
	Fn225(m, at+39651, 453, at+2828)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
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
	Fn225(m, aa+39651, 448, aa+2828)
	a = m.M
	g = 0
	goto d
A:
	V = 0
	aT = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[4])))
	if e == W {
		t = V
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = m.G24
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
	aX = m.G23
	if X == aX {
		be = *(*float64)(unsafe.Add(a, uint32(e)+8))
		A = base.F64_ne(be, float64(-1))
		goto h
	}
	Y = 0
	aY = m.Env.PyObject_RichCompare(m, e, W, int32(3))
	a = m.M
	Z = Fn359(m, aY)
	a = m.M
	if Y <= Z {
		A = Z
		goto h
	}
	k = Y
	l = 450
	goto b
K:
	a3 = m.G12
	if f == a3 {
		goto u
	}
	a4 = m.G11
	if f == a4 {
		goto u
	}
	a5 = m.G5
	if f != a5 {
		goto M
	}
u:
	a6 = m.G12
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
func Fn448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a6 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 35779
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, u+104387, b)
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
	Fn225(m, az+35719, 504, az+2828)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 35779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, y+104387, b+32)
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8])))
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
	c = Fn387(m, d, f)
	a = m.M
	if c == 0 {
		k = d
		l = p
		goto a
	}
	aT = m.G12
	if c == aT {
		goto l
	}
	aU = m.G11
	if c == aU {
		goto l
	}
	aV = m.G5
	if c != aV {
		goto B
	}
l:
	aW = m.G12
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
	ag = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[9])))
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
	a1 = m.G11
	a2 = m.G12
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
	aI = Fn351(m, l3, L, b+56, G, b+72, l2, t, aH+35779, G)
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
	aD = Fn351(m, l3, L, b+56, D, b+72, l2, t, aC+35779, D)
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
	Fn225(m, ao+35719, l, ao+2828)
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[8])))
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
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a9 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 14609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104795
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, r+104387, b)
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
	Fn225(m, T+14595, 725, T+2828)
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
	Fn225(m, aB+14595, 727, aB+2828)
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
	f = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[14])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[15])))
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
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, U, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	V = Fn244(m, B)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto g
i:
	P = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	B = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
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
	aQ = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < N {
		goto E
	}
	aR = m.G12
	*(*int32)(unsafe.Add(a, uint32(aR))) = N + 1
E:
	O = m.G12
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
	aJ = Fn351(m, l3, l1+l2<<2, b+56, x, b+72, l2, v, aI+14609, x)
	a = m.M
	if aJ < x {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		y = G
		goto F
	}
	aK = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < H {
		goto G
	}
	aL = m.G12
	*(*int32)(unsafe.Add(a, uint32(aL))) = H + 1
G:
	I = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 14609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+104387, b+32)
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
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[16])))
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
	a8 = m.G22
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
	ao = Fn236(m, j, al, am, an)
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
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, n, H, w, I, x, J, aB, aC, y, K, z, L int32
	var o, aD, aE, aF, aG, aH, N, A, B, O, aI, P, Q, C, e, f int32
	var aJ, aK, aL, aM, R, S, aN, aO, aP, D, aQ, i, T, U, aR, aS int32
	var aT, V, c, aU, W, aV, X, aW, aX, d, p, Y, aY, aZ, E, F int32
	var Z, aa, ab, ac, j, g, ad, ae, a0, a1, q, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, h, r, aq, ar, s, as, at, k, t, a2 int32
	var a3, a4, u, au, av, v, aw, ax, ay, l int32
	var a5 int64
	_, _ = aF, a4
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a5 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 97212
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+104387, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	ay = m.G1
	Fn557(m, ay+97200, 104, ay+1090)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 97212
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, t+104387, b+32)
	a = m.M
	goto c
v:
	k = e + 2
	goto b
w:
	k = e + 3
	goto b
f:
	S = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if i == 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
l:
	aU = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if X == 0 {
		goto y
	}
	aW = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = aW
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto A
	}
	if 1073741823 < p {
		goto m
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = m.G22
	if aY == aZ {
		goto B
	}
	j = d
	g = 0
	ad = b + 64 | 4
	ae = -2147483645
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	q = Fn587(m, j, ad, ae)
	a = m.M
	if g == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if q == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto p
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		l = h
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		l = h
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto e
q:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto D
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
E:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI == 0 {
		k = A
		goto b
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto E
	}
	C = P
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 56 + C<<2
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ == 0 {
		k = e
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aK != 0 {
		goto G
	}
	k = e + 1
	goto b
s:
	aG = m.G1
	aH = Fn638(m, l3, H, b+64, b+56, l2, n, aG+97212)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aB = m.G1
	aC = Fn638(m, l3, H, b+64, b+56, l2, n, aB+97212)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
G:
	aL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aL == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aM == 0 {
		goto w
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto F
	}
	goto f
a:
	ap = m.G1
	Fn557(m, ap+97200, 108, ap+1090)
	a = m.M
	h = 0
	goto p
x:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto L
	}
	aR = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	V = Fn569(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
y:
	aX = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = aX
	goto z
A:
	if 1073741823 < p {
		goto a
	}
	ao = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	j = E
	g = F
	ad = b + 64
	ae = 4
	goto C
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	be = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[23])))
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
	aP = Fn785(m, l3, l1+l2<<2, b+56, 0, b+52, J, x, aO+41971, K)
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
	X = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[24])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[26])))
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
	a3 = m.G22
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
	C = Fn701(m, p, ah, ai, aj)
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
	Fn702(m, aE+41943, 201, aE+1578)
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
	Fn702(m, aL+41943, 195, aL+1578)
	a = m.M
	q = w
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 41971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104795
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+104387, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 41971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104795
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+104387, b)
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
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, ab, a0)
	a = m.M
	if a1 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ac = Fn709(m, z)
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
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+8445)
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
	a9 = m.G18
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+40250)
	a = m.M
	e = d
	f = D
	goto b
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 5667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+104387, b)
	a = m.M
a:
	aB = m.G1
	Fn702(m, aB+5639, 215, aB+1578)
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
	Fn702(m, au+5639, 218, au+1578)
	a = m.M
	f = 0
	goto b
f:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = m.G22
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
	n = Fn701(m, p, V, W, X)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[27])))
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
	Fn702(m, at+5639, x, at+1578)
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
	aO = m.G17
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, P, aP)
	a = m.M
	if aQ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	Q = Fn709(m, C)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	C = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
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
	aF = Fn785(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aE+5667, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 5667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104795
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+104387, b+32)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[28])))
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
	i = Fn817(m, h, G, G)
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
	am = Fn787(m, n, i)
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
	Fn702(m, ar+5639, 219, ar+1578)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[24])))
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
func Fn1895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 87577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+104387, b)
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
	Fn1782(m, aA+87397, 197, aA+798)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 87577
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+104387, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[31])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[32])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[32])))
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
	aI = Fn1884(m, l3, K, b+64, b+80, l2, o, aH+87577)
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
	aD = Fn1884(m, l3, K, b+64, b+80, l2, o, aC+87577)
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
	Fn1782(m, an+87397, h, an+798)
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
func Fn2722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 94184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+104387, b)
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
	Fn2460(m, az+94133, 485, az+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 94184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+104387, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[35])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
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
	Fn2460(m, aq+94133, 485, aq+2690)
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
	aI = Fn2662(m, l3, I, b+56, b+72, l2, o, aH+94184)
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
	aD = Fn2662(m, l3, I, b+56, b+72, l2, o, aC+94184)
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
	aW = m.G32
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
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+8445)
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
	a3 = m.G18
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+40250)
	a = m.M
	g = F
	h = c
	goto b
}
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 94124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+104387, b)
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
	Fn2460(m, az+94073, 499, az+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 94124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+104387, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[37])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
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
	Fn2460(m, aq+94073, 499, aq+2690)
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
	aI = Fn2662(m, l3, I, b+56, b+72, l2, o, aH+94124)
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
	aD = Fn2662(m, l3, I, b+56, b+72, l2, o, aC+94124)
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
	aW = m.G32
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
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+8445)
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
	a3 = m.G18
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+40250)
	a = m.M
	g = F
	h = c
	goto b
}
func Fn2735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 92303
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104387, b)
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
	Fn2460(m, aD+92252, 504, aD+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 92303
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[40])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[42])))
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
	Fn2460(m, at+92252, 504, at+2690)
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
	aM = Fn2662(m, l3, H, b+64, b+56, l2, p, aL+92303)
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
	aH = Fn2662(m, l3, H, b+64, b+56, l2, p, aG+92303)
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
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn2463(m, E)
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
func Fn2736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 99091
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104387, b)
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
	Fn2460(m, aD+99040, 505, aD+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 99091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[44])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[42])))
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
	Fn2460(m, at+99040, 505, at+2690)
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
	aM = Fn2662(m, l3, H, b+64, b+56, l2, p, aL+99091)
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
	aH = Fn2662(m, l3, H, b+64, b+56, l2, p, aG+99091)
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
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn2463(m, E)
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
func Fn2737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 98625
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104387, b)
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
	Fn2460(m, aD+98574, 506, aD+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98625
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[45])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[42])))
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
	Fn2460(m, at+98574, 506, at+2690)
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
	aM = Fn2662(m, l3, H, b+64, b+56, l2, p, aL+98625)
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
	aH = Fn2662(m, l3, H, b+64, b+56, l2, p, aG+98625)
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
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn2463(m, E)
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
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 97757
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104387, b)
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
	Fn2460(m, aD+97706, 507, aD+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 97757
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[46])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[42])))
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
	Fn2460(m, at+97706, 507, at+2690)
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
	aM = Fn2662(m, l3, H, b+64, b+56, l2, p, aL+97757)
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
	aH = Fn2662(m, l3, H, b+64, b+56, l2, p, aG+97757)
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
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn2463(m, E)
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
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 96767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104387, b)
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
	Fn2460(m, aD+96716, 508, aD+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 96767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[47])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[42])))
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
	Fn2460(m, at+96716, 508, at+2690)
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
	aM = Fn2662(m, l3, H, b+64, b+56, l2, p, aL+96767)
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
	aH = Fn2662(m, l3, H, b+64, b+56, l2, p, aG+96767)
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
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn2463(m, E)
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
func Fn2747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 98565
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+104387, b)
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
	Fn2460(m, az+98514, 524, az+2690)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 98565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+104387, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[48])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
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
	Fn2460(m, aq+98514, 524, aq+2690)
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
	aI = Fn2662(m, l3, I, b+56, b+72, l2, o, aH+98565)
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
	aD = Fn2662(m, l3, I, b+56, b+72, l2, o, aC+98565)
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
	aW = m.G32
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
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+8445)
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
	a3 = m.G18
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+40250)
	a = m.M
	g = F
	h = c
	goto b
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aQ, b, aR, z, A, K, aS, aT, g, s, aU, aV, aW, t, L int32
	var h, N, aX, aY, O, P, u, aZ, a0, a1, Q, R, v, a2, S, T int32
	var U, c, B, i, j, a3, a4, V, a5, C, W, D, X, E, Y, F int32
	var Z, aa, a6, a7, a8, ab, ac, ad, ae, af, ag, d, ah, ai, aj, a9 int32
	var ak, ba, al, bb, bc, f, G, am, bd, an, be, ao, bf, bg, e, ap int32
	var aq, bh, bi, bj, bk, ar, as, at, au, av, bl, aw, bm, ax, bn, ay int32
	var bo, bp, az, aA, aB, aC, k, o, w, x, l, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, H, I, p, q, aM, aN, n, y, aO, aP, r int32
	var bq int64
	_, _ = aW, a1
	J = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aR = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == J {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 6489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104795
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+104387, b)
	a = m.M
a:
	T = m.G1
	Fn2460(m, T+6453, 2696, T+2690)
	a = m.M
	r = 0
b:
	m.G0 = b + 80
	return r
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		r = n
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		r = n
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		r = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = n
	goto b
d:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		n = q
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		n = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	n = q
	goto c
m:
	if H == 0 {
		n = I
		goto c
	}
	p = H
	q = I
	goto d
n:
	aL = m.G1
	Fn2460(m, aL+6453, aK, aL+2690)
	a = m.M
	H = aJ
	I = 0
	goto m
e:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if k == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if l == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	aJ = w
	aK = x
	goto n
p:
	aC = 0
	k = aC
	o = az
	w = aA
	x = aB
	l = aC
	goto e
q:
	i = 0
	j = U
z:
	if B != 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G37
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != a4 {
		goto B
	}
	if V <= j {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(a5+j<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W < 1073741824 {
		E = C
		Y = W
		goto r
	}
	F = C
s:
	d = F
	ah = j + 1
C:
	if i == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	a9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[50])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if al == 0 {
		goto D
	}
	bb = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	f = bb
E:
	G = 2707
	am = 0
	if f != 0 {
		goto F
	}
	k = 0
	o = c
	w = d
	x = G
	l = am
	goto e
G:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if v != 0 {
		goto H
	}
	aJ = 0
	aK = 2706
	goto n
I:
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
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = m.G37
	if N == aX {
		goto J
	}
	aY = m.G32
	if N != aY {
		goto G
	}
J:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	P = 0
K:
	U = 0
	c = h
	B = P
	goto q
k:
	if l2 != 1 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	h = t
	goto j
l:
	aS = m.G1
	aT = Fn2662(m, l3, l1+l2<<2, b+64, b+76, l2, z, aS+6489)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT < 0 {
		goto I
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 6489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104795
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+104387, b+32)
	a = m.M
	goto a
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	if S != 0 {
		U = -1
		c = v
		B = S
		goto q
	}
	az = v
	aA = 0
	aB = 2706
	goto p
N:
	bl = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aw {
		goto O
	}
	bm = m.G12
	*(*int32)(unsafe.Add(a, uint32(bm))) = aw + 1
O:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = m.G12
	if 1073741823 < ax {
		p = d
		q = bn
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	bo = m.G12
	if ay != 0 {
		p = d
		q = bo
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bp = m.G12
	p = d
	q = bp
	goto d
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ad = m.G11
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		ag = ad
		goto P
	}
	af = m.G11
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	ag = af
P:
	H = i
	I = ag
	goto m
A:
	Z = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if Z != 0 {
		d = Z
		ah = j
		goto C
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto f
	}
	a6 = m.G27
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = Fn2484(m, aa, a7)
	a = m.M
	if a8 != 0 {
		goto Q
	}
	az = c
	aA = i
	aB = 2706
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	F = E
	goto s
B:
	if V <= j {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		F = D
		goto s
	}
	E = D
	Y = X
	goto r
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
D:
	bc = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	f = bc
	goto E
F:
	bd = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[51])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ao == 0 {
		goto R
	}
	bf = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	e = bf
S:
	if e != 0 {
		goto T
	}
	k = f
	o = c
	w = d
	x = G
	l = am
	goto e
R:
	bg = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	e = bg
	goto S
T:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bh = m.G12
	if e == bh {
		goto v
	}
	bi = m.G11
	if e == bi {
		goto v
	}
	bj = m.G5
	if e != bj {
		goto U
	}
v:
	bk = m.G12
	at = base.B2i32(e == bk)
V:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if at == 0 {
		i = d
		j = ah
		goto z
	}
	goto N
U:
	ar = 0
	as = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ar <= as {
		at = as
		goto V
	}
	k = ar
	o = c
	w = d
	x = G
	l = e
	goto e
}
func Fn3127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 57918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+104387, b+32)
	a = m.M
b:
	ap = m.G1
	Fn3004(m, ap+57852, 319, ap+2604)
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
	Fn3004(m, at+57852, as, at+2604)
	a = m.M
	p = ar
	q = 0
	goto h
j:
	ar = aq
	as = 320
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[53])))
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
	aN = m.G12
	if f == aN {
		goto l
	}
	aO = m.G11
	if f == aO {
		goto l
	}
	aP = m.G5
	if f != aP {
		goto v
	}
l:
	aQ = m.G12
	Q = base.B2i32(f == aQ)
w:
	if Q != 0 {
		goto x
	}
	j = 322
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[54])))
	c = Fn2995(m, aS)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 51308
	aT = m.G14
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, R+50000, b+16)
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
	v = 324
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 38280
	aF = m.G14
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, H+50000, b)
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
	aB = Fn3099(m, l3, l1+l2<<2, b+112, b+96, l2, x, aA+57918)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 57918
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 104795
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+104387, b+64)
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
	e = 321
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[55])))
	d = aY
E:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
F:
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Fn3122(m, b+112, 3, a1+16, U<<25>>31+int32(uint32(U)>>2)&7)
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
	a3 = m.G22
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	n = Fn2997(m, l, ab, ac, 0)
	a = m.M
	Fn2984(m, C)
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
	Fn3041(m, n, ah, ah)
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
func Fn3128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 57918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+104387, b+32)
	a = m.M
b:
	ap = m.G1
	Fn3004(m, ap+57852, 330, ap+2604)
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
	Fn3004(m, at+57852, as, at+2604)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[53])))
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
	aN = m.G12
	if f == aN {
		goto l
	}
	aO = m.G11
	if f == aO {
		goto l
	}
	aP = m.G5
	if f != aP {
		goto v
	}
l:
	aQ = m.G12
	Q = base.B2i32(f == aQ)
w:
	if Q == 0 {
		goto x
	}
	j = 333
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[54])))
	c = Fn2995(m, aS)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 51308
	aT = m.G14
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, R+50000, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 38280
	aF = m.G14
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, H+50000, b)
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
	aB = Fn3099(m, l3, l1+l2<<2, b+112, b+96, l2, x, aA+57918)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 57918
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 104795
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+104387, b+64)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[55])))
	d = aY
E:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
F:
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Fn3122(m, b+112, 3, a1+13, U<<25>>31+int32(uint32(U)>>2)&7)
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
	a3 = m.G22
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	n = Fn2997(m, l, ab, ac, 0)
	a = m.M
	Fn2984(m, C)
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
	Fn3041(m, n, ah, ah)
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
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+104387, b)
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
	Fn3641(m, aI+71271, 62, aI+1694)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 71311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+104387, b+32)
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
	p = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[63])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[64])))
	if ai < 1 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a1 != 40 {
		goto m
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[64]))) = ak
	d = *(*int32)(unsafe.Add(a, uint32(aj+820276+ak<<2)+864))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	q = Fn3753(m, a5, a4+1943, a6, c, a7, a8, a9)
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
	aP = Fn3747(m, S, b+64, z, b+92, aO+71311)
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
	aS = Fn3748(m, l3, b+64, b+80, l2, n, aR+71311, 1)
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
	Fn3641(m, au+71271, 62, au+1694)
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
func Fn3769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bt = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+104387, b)
	a = m.M
b:
	ay = m.G1
	Fn3641(m, ay+81587, 86, ay+1694)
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
	d = Fn3647(m, n, b+64|4, -2147483648)
	a = m.M
	if d != 0 {
		goto u
	}
	R = 0
	h = n
	i = R
	j = R
a:
	Fn3620(m, h)
	a = m.M
	Fn3620(m, i)
	a = m.M
	Fn3620(m, j)
	a = m.M
	av = m.G1
	Fn3641(m, av+81587, 87, av+1694)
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
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[71])))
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
	aC = Fn3746(m, l3, l1+l2<<2, b+64, b+60, l2, z, aB+82333, K)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104795
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+104387, b+32)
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
	aN = m.G25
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
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[73])))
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
	aO = m.G24
	if B != aO {
		goto F
	}
	aP = m.G24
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
	aS = m.G23
	if B == aS {
		aT = m.G23
		aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
		aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = aV
		goto l
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[72])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[74])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+64))
	if ac == 0 {
		goto H
	}
	a6 = m.G1
	a7 = m.Env.Py_EnterRecursiveCall(m, a6+8445)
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
	bc = m.G25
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
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[76])))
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
	aq = Fn3760(m, b+64, 4, br+bs+H, am<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(am)>>(uint(H)%32))&ap|(al<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(al)>>(uint(H)%32))&ap))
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
	ba = m.G18
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+40250)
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
	bd = m.G24
	if F != bd {
		goto M
	}
	be = m.G24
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
	bh = m.G23
	if F == bh {
		bi = m.G23
		bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
		bk = m.T0[bj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		w = bk
		goto p
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[72])))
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
func Fn3915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	a7 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21106
	aO = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto v
	}
	V = g + 4536
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 3 {
		goto x
	}
	W = 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+104387, b)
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
	Fn3859(m, aD+74957, 73, aD+2464)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+104387, b+32)
	a = m.M
	goto d
a:
	aS = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[81])))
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
	Fn3859(m, am+74957, H, am+2464)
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
	aI = Fn3904(m, l3, l1+l2<<2, b+64, b+96, l2, w, aH+77019)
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
	i = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[80])))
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
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[80])))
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
	V = g + 5039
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
	ad = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[82])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[83])))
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
func Fn4198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 6068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+104387, b)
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
	Fn4108(m, ay+6031, 198, ay+1242)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 6068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21106
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+104387, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[86])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[87])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[88])))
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
	aV = m.G12
	if d == aV {
		goto n
	}
	aW = m.G11
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto F
	}
n:
	aY = m.G12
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
	aH = Fn4159(m, l3, G, b+56, y, b+72, l2, n, aG+6068, y)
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
	aC = Fn4159(m, l3, G, b+56, v, b+72, l2, n, aB+6068, v)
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
	Fn4108(m, ao+6031, 203, ao+1242)
	a = m.M
	goto s
l:
	an = m.G1
	Fn4108(m, an+6031, 202, an+1242)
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
	Fn4108(m, am+6031, 203, am+1242)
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
func Fn4364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 41653
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+104387, b)
	a = m.M
b:
	S = m.G1
	Fn4242(m, S+41622, 251, S+919)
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
	Fn4242(m, aC+41622, d, aC+919)
	a = m.M
	k = 0
	goto d
e:
	aU = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[92])))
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
	aZ = m.G22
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
	c = Fn4239(m, n, aa, ab)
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
	a0 = m.G12
	if c == a0 {
		goto m
	}
	a1 = m.G11
	if c == a1 {
		goto m
	}
	a2 = m.G5
	if c != a2 {
		goto z
	}
m:
	a3 = m.G12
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[93])))
	g = Fn4238(m, a5)
	a = m.M
	if g == 0 {
		d = B
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = m.G22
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	p = Fn4239(m, o, ap, aq)
	a = m.M
	Fn4225(m, E)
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
	Fn4275(m, p, F, F, F)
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
	aR = m.G17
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
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[90])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[91])))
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
	aI = Fn4333(m, l3, l1+l2<<2, b+56, b+52, l2, w, aH+41653)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 41653
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104795
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+104387, b+32)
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
	R = Fn4249(m, y)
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
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+104387, b)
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
	Fn4974(m, ay+73493, 137, ay+960)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+104387, b+32)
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
	m.Env.PyErr_SetString(m, aP, aN+40175)
	a = m.M
a:
	ap = m.G1
	Fn4974(m, ap+73493, 138, ap+960)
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
	aH = Fn5019(m, l3, G, b+64, b+56, l2, n, aG+77019)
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
	aC = Fn5019(m, l3, G, b+64, b+56, l2, n, aB+77019)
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
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[97])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[98])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[100])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[101])))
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
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+104387, b)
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
	Fn4974(m, ay+73732, 148, ay+960)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+104387, b+32)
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
	m.Env.PyErr_SetString(m, aP, aN+40175)
	a = m.M
a:
	ap = m.G1
	Fn4974(m, ap+73732, 149, ap+960)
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
	aH = Fn5019(m, l3, G, b+64, b+56, l2, n, aG+77019)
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
	aC = Fn5019(m, l3, G, b+64, b+56, l2, n, aB+77019)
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
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[97])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[98])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[100])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[101])))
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
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+104387, b)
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
	Fn4974(m, ay+76747, 159, ay+960)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+104387, b+32)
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
	m.Env.PyErr_SetString(m, aP, aN+40175)
	a = m.M
a:
	ap = m.G1
	Fn4974(m, ap+76747, 160, ap+960)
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
	aH = Fn5019(m, l3, G, b+64, b+56, l2, n, aG+77019)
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
	aC = Fn5019(m, l3, G, b+64, b+56, l2, n, aB+77019)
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
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[97])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[98])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[100])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[101])))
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
func Fn5038(m *base.Module) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108]))) = o
	if o == 0 {
		goto a
	}
	k = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	r = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	bA = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bA
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	u = m.Env.PyTuple_FromArray(m, b, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	x = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162]))) = x
	if x == 0 {
		goto a
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = m.G1
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[163]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[165]))) = A
	if A == 0 {
		goto a
	}
	g = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	B = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171]))) = D
	if D == 0 {
		goto a
	}
	d = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	bC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bC
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu
	E = m.Env.PyTuple_FromArray(m, b, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[179]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[181]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[185]))) = L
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
func Fn5246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bp = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[186])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 38272
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104795
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, y+104387, b)
	a = m.M
b:
	aJ = m.G1
	Fn5078(m, aJ+38246, 931, aJ+1639)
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
	Fn5078(m, aF+38246, h, aF+1639)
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
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[118])))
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
	aN = Fn5203(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aM+38272, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 38272
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104795
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+104387, b+32)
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
	aY = m.G12
	if e == aY {
		goto m
	}
	aZ = m.G11
	if e == aZ {
		goto m
	}
	a0 = m.G5
	if e != a0 {
		goto E
	}
m:
	a1 = m.G12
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
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[172])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[187])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[188])))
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
	af = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[172])))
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
	a8 = m.G17
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ad, a9)
	a = m.M
	if ba != 0 {
		goto N
	}
	h = 948
	goto a
r:
	ae = Fn5081(m, J)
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
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[118])))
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
		bn = Fn5236(m, d, g)
		a = m.M
		n = bn
		goto v
	}
S:
	bo = Fn5237(m, d, g)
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
func Fn5805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	be = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[190])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 50928
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+104387, b)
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
	Fn5516(m, aE+50888, 2159, aE+2659)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 50928
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, y+104387, b+32)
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
	aT = m.G10
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[191])))
	if X == aT {
		goto y
	}
	aV = m.G38
	if X != aV {
		goto z
	}
y:
	aW = Fn5674(m, d, Y)
	a = m.M
	e = aW
A:
	if e == 0 {
		goto B
	}
	aY = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[192])))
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
	a2 = m.G12
	if c == a2 {
		goto m
	}
	a3 = m.G11
	if c == a3 {
		goto m
	}
	a4 = m.G5
	if c != a4 {
		goto E
	}
m:
	a5 = m.G12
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
	aN = Fn5653(m, l3, N, b+56, b+72, l2, q, aM+50928)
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
	aI = Fn5653(m, l3, N, b+56, b+72, l2, q, aH+50928)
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
	Fn5516(m, av+50888, 2168, av+2659)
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
	Fn5516(m, aq+50888, n, aq+2659)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[194])))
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
func Fn6583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ai, b, aj, r, s, y, ak, al, e, n, am, an, ao, o, z int32
	var h, A, ap, t, aq, i, B, p, ar, as, at, C, D, E, au, av int32
	var aw, F, c, ax, G, ay, H, az, aA, f, aB, aC, u, v, I, J int32
	var K, L, N, j, g, O, d, P, Q, R, S, T, U, V, W, aD int32
	var aE, X, Y, w, Z, aa, ab, ac, ad, ae, k, q, af, ag, ah, l int32
	var aF int64
	_, _ = ao, at
	x = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	aj = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == x {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 3455
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104795
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+104387, b)
	a = m.M
b:
	ah = m.G1
	Fn6406(m, ah+3358, 1942, ah+1553)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		l = k
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		l = k
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = k
	goto c
a:
	ae = m.G1
	Fn6406(m, ae+3358, 1943, ae+1553)
	a = m.M
	k = 0
	goto j
d:
	ax = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[198])))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if H == 0 {
		goto p
	}
	az = m.T0[H].(func(*base.Module, int32, int32) int32)(m, h, G)
	a = m.M
	f = az
q:
	if f == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G22
	if aB == aC {
		goto s
	}
	N = b + 60
	j = c
	g = 0
	O = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = Fn6392(m, j, N, O)
	a = m.M
	if g == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if d == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
u:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	X = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483647), W)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	w = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		aa = w
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z
v:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if X == 0 {
		goto a
	}
	k = X
	goto j
w:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto x
	}
	au = m.G17
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, E, av)
	a = m.M
	if aw == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	F = Fn6409(m, t)
	a = m.M
	if F == 0 {
		goto a
	}
	c = F
	goto d
y:
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	A = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[196])))
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[197])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ap, t, aq)
	a = m.M
	if i == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	c = i
	goto d
h:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	h = o
	goto g
i:
	ak = m.G1
	al = Fn6510(m, l3, l1+l2<<2, b+56, b+52, l2, r, ak+3455)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto y
	}
	if l2 != 0 {
		h = e
		goto g
	}
	if e != 0 {
		h = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 3455
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104795
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+104387, b+32)
	a = m.M
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	aA = m.Env.PyObject_GetAttr(m, h, G)
	a = m.M
	f = aA
	goto q
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	N = b + 56
	j = u
	g = v
	O = 2
	goto t
}
func Fn7516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7362(m, l0)
	a = m.M
	goto k
a:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == 0 {
		goto c
	}
	aM = m.G1
	Fn7481(m)
	a = m.M
	Fn7346(m, aM+30411, e, aM+1454)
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
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+29677)
	a = m.M
	e = F
	goto a
B:
	G = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[200])))
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[201])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[200])))
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[202])))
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
	a6 = m.G22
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
	a7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bl, int64(32))
	a8 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[203])))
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
	ba = m.G22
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
	j = Fn7343(m, q, ag, ah, ai)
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
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, I, aY)
	a = m.M
	if aZ == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	J = Fn7352(m, x)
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
	a2 = m.G17
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, N, a3)
	a = m.M
	if a4 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	O = Fn7352(m, y)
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
	bg = Fn7373(m, bf, b+28)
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
	Fn7517(m, t)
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
func Fn8231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	a2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[205])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+104387, b)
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
	Fn8134(m, az+74505, 205, az+986)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+104387, b+32)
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
	m.Env.PyErr_SetString(m, aQ, aO+40175)
	a = m.M
a:
	aq = m.G1
	Fn8134(m, aq+74505, 206, aq+986)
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
	aI = Fn8217(m, l3, I, b+64, z, b+56, l2, n, aH+77019, z)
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
	aD = Fn8217(m, l3, I, b+64, w, b+56, l2, n, aC+77019, w)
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
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[206])))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[207])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[208])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[209])))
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
func Fn8234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	a5 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[211])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 104795
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104387, b+16)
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
	Fn8134(m, J+74317, 255, J+986)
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
	m.Env.PyErr_SetString(m, aT, aR+40175)
	a = m.M
b:
	aq = m.G1
	Fn8134(m, aq+74317, 256, aq+986)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, E+91793, b+48)
	a = m.M
	goto a
t:
	x = 0
	aG = m.G1
	aH = Fn8217(m, l3, C, b+96, x, b+88, l2, l, aG+77019, x)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o + 104795
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+104387, b+64)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto v
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 77019
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, w+91793, b)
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
	ay = Fn8217(m, l3, C, b+96, v, b+88, l2, l, ax+77019, v)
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
	r = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[206])))
	z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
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
	a0 = m.G25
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
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[213])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[209])))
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
func Fn8607(m *base.Module) int32 {
	a := m.M
	var ag, b, l, ah, ai, t, n, aj, ak, u, v, w, x, al, y, am int32
	var z, an, A, f, ao, ap, aq, ar, as, B, C, at, D, E, au, F int32
	var G, av, H, o, aw, ax, I, c, ay, az, aA, aB, aC, aD, aE, J int32
	var g, aF, aG, aH, aI, aJ, K, h, aK, aL, aM, aN, aO, L, N, aP int32
	var O, p, aQ, aR, P, d, aS, aT, aU, aV, aW, aX, aY, Q, e, aZ int32
	var a0, a1, a2, a3, a4, R, q, a5, a6, S, T, a7, U, j, a8, a9 int32
	var ba, V, W, bb, X, Y, bc, Z, k, bd, be, bf, aa, r, bg, bh int32
	var ab, s, bi, bj, ac, bk, bl, ad, i, bm, ae, af int32
	var bn, bo, bp, bq int64
	ag = m.G0
	b = ag - 32
	m.G0 = b
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216]))) = t
	if t == 0 {
		goto a
	}
	n = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[219]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[221]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[223]))) = y
	if y == 0 {
		goto a
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	z = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[225]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[233]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[235]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[237]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[239]))) = I
	if I == 0 {
		goto a
	}
	c = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	J = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247]))) = J
	if J == 0 {
		goto a
	}
	g = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	K = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	L = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[256]))) = O
	if O == 0 {
		goto a
	}
	p = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[258]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	Q = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259]))) = Q
	if Q == 0 {
		goto a
	}
	e = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4
	R = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260]))) = R
	if R == 0 {
		goto a
	}
	q = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[263]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[266]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	Z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[268]))) = Z
	if Z == 0 {
		goto a
	}
	k = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	aa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271]))) = aa
	if aa == 0 {
		goto a
	}
	r = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[274]))) = ab
	if ab == 0 {
		goto a
	}
	s = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[277]))) = ac
	if ac == 0 {
		goto a
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = m.G1
	ad = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[278]))) = ad
	if ad == 0 {
		goto a
	}
	i = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	bo = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	ae = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283]))) = ae
	if ae != 0 {
		af = 0
		goto b
	}
a:
	af = -1
b:
	m.G0 = b + 32
	return af
}
func Fn9036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, g, N, aQ, C, aR, o, O, aS, P, Q, aT, aU, aV, D, aW int32
	var p, E, R, aX, aY, S, aZ, F, a0, q, T, U, a1, a2, a3, V int32
	var d, a4, W, a5, X, a6, a7, c, G, Y, Z, aa, a8, H, a9, r int32
	var ab, ac, ba, bb, bc, ad, e, ae, bd, I, be, s, af, ag, bf, bg int32
	var bh, ah, f, bi, ai, bj, aj, bk, bl, k, ak, al, bm, bn, J, K int32
	var am, an, ao, ap, l, t, aq, ar, as, h, at, au, av, aw, ax, ay int32
	var az, aA, x, aB, bo, bp, bq, y, aC, aD, br, L, bs, u, aE, aF int32
	var bt, bu, bv, aG, aH, n, v, w, aI, aJ, z, A, aK, aL, i, j int32
	var aM, aN, b, aO, B int32
	aP = m.G0
	g = aP - 16
	m.G0 = g
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[284])))
	C = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[285])))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, C, aR)
	a = m.M
	if o == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O < 1073741824 {
		goto A
	}
	aS = m.G5
	if o == aS {
		goto e
	}
b:
	aD = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[284])))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[285])))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, br, L, bs)
	a = m.M
	if u == 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		B = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	B = u
f:
	m.G0 = g + 16
	return B
a:
	aO = m.G1
	Fn8910(m, aO+3920, b, aO+1306)
	a = m.M
	B = 0
	goto f
c:
	if j == 0 {
		b = i
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		b = i
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		b = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b = i
	goto a
h:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		i = z
		j = A
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		i = z
		j = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = z
	j = A
	goto c
d:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if c == 0 {
		i = v
		j = w
		goto c
	}
	z = v
	A = w
	goto h
j:
	z = 165
	A = 0
	goto h
C:
	if 1073741823 < y {
		b = x
		goto a
	}
	aH = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		b = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = x
	goto a
e:
	S = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[284])))
	F = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[286])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, F, a0)
	a = m.M
	if q == 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		d = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	d = q
k:
	a4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[287])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if X == 0 {
		goto E
	}
	a6 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	c = a6
F:
	G = 0
	if c != 0 {
		goto G
	}
	n = d
	v = 164
	w = G
	goto d
l:
	if 1073741823 < E {
		goto m
	}
	R = E + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aX = m.G5
	if p == aX {
		goto e
	}
	goto b
z:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto n
	}
	aT = m.G17
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Q, aU)
	a = m.M
	if aV != 0 {
		goto H
	}
	b = 163
	goto a
A:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	p = o
	E = P
	goto l
n:
	D = Fn8913(m, C)
	a = m.M
	if D != 0 {
		goto I
	}
	b = 163
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
I:
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	p = D
	E = aW
	goto l
m:
	aY = m.G5
	if p != aY {
		goto b
	}
	goto e
D:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto o
	}
	a1 = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, U, a2)
	a = m.M
	if a3 != 0 {
		goto J
	}
	b = 164
	goto a
o:
	V = Fn8913(m, F)
	a = m.M
	if V != 0 {
		d = V
		goto k
	}
	b = 164
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
E:
	a7 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	c = a7
	goto F
G:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aa = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[284])))
	H = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[288])))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a8, H, a9)
	a = m.M
	if r == 0 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		e = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab + 1
	e = r
q:
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[284])))
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[286])))
	be = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bd, I, be)
	a = m.M
	if s == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		f = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
	f = s
r:
	bi = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[289])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aj == 0 {
		goto M
	}
	bk = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	k = bk
N:
	if k != 0 {
		goto O
	}
	n = e
	v = 166
	w = f
	goto d
K:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto P
	}
	ba = m.G17
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ac, bb)
	a = m.M
	if bc == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ad = Fn8913(m, H)
	a = m.M
	if ad == 0 {
		goto j
	}
	e = ad
	goto q
L:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bf = m.G17
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh != 0 {
		goto Q
	}
	n = e
	v = 166
	w = G
	goto d
s:
	ah = Fn8913(m, I)
	a = m.M
	if ah != 0 {
		f = ah
		goto r
	}
	n = e
	v = 166
	w = G
	goto d
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
M:
	bl = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	k = bl
	goto N
O:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G22
	if bm == bn {
		goto R
	}
	l = 0
	t = c
	aq = g + 8
	ar = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	as = 0
	h = Fn8906(m, t, aq, ar, as)
	a = m.M
	if l == as {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	x = 164
	if h == 0 {
		b = x
		goto a
	}
	aB = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[284])))
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[285])))
	bq = m.Env.PyDict_SetItem(m, bo, bp, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq < 0 {
		goto C
	}
	if 1073741823 < y {
		goto b
	}
	aC = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
R:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
T:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
U:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	l = K
	t = J
	aq = g + 4
	ar = 3
	goto S
B:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto y
	}
	bt = m.G17
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, aF, bu)
	a = m.M
	if bv != 0 {
		goto V
	}
	b = 168
	goto a
y:
	aG = Fn8913(m, L)
	a = m.M
	if aG != 0 {
		B = aG
		goto f
	}
	b = 168
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
}
func Fn9435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, N, aF, q, O, D, P, E, Q, aG, aH, F, R, G, S int32
	var r, aI, aJ, aK, aL, aM, T, H, I, U, aN, V, W, J, g, h int32
	var aO, aP, aQ, aR, X, Y, s, K, aS, Z, aT, aa, ab, i, aU, aV int32
	var ac, ad, ae, af, ag, c, ah, ai, t, d, aj, aW, aX, aY, ak, aZ int32
	var a0, a1, j, a2, a3, a4, a5, u, k, v, l, w, L, al, a6, am int32
	var an, ao, ap, aq, e, f, ar, n, x, as, at, y, au, av, z, aw int32
	var ax, o, A, a7, a8, a9, B, ay, az, C, aA, aB, aC, p int32
	var ba, aD int64
	_, _, _ = aK, aU, a9
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	ba = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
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
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 10176
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+104387, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aC = m.G1
	Fn9234(m, aC+10157, 1030, aC+2736)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 10176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, A+104387, b+32)
	a = m.M
	goto c
s:
	o = g + 2
	goto b
t:
	o = g + 3
	goto b
f:
	Y = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[292])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[293])))
	if Z < 1 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aT != 20 {
		goto m
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[293]))) = ab
	i = *(*int32)(unsafe.Add(a, uint32(aa+879124+ab<<2)+2320))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(i))) = aD
	aU = m.Env.PyObject_Init(m, i, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
v:
	ai = m.Env.PySet_New(m, int32(0))
	a = m.M
	if ai != 0 {
		goto w
	}
	e = c
	f = 1038
a:
	ar = m.G1
	Fn9234(m, ar+10157, f, ar+2736)
	a = m.M
	n = 0
	x = e
x:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = n
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		p = n
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		p = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = n
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		J = l2
		goto y
	}
	H = l2
	I = b + 72 + l2<<2
	U = T
z:
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if aN == 0 {
		o = H
		goto b
	}
	V = H + 1
	W = U + -1
	if W != 0 {
		H = V
		I = I + 4
		U = W
		goto z
	}
	J = V
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = J
	h = b + 72 + J<<2
A:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		o = g
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto B
	}
	o = g + 1
	goto b
p:
	aL = m.G1
	aM = Fn9374(m, l3, O, b+56, b+72, l2, q, aL+10176)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto o
k:
	if l2 != 2 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto f
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	aG = m.G1
	aH = Fn9374(m, l3, O, b+56, b+72, l2, q, aG+10176)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto l
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto t
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto A
	}
	goto f
m:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+152))
	ac = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto u
	}
	ad = 1030
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		e = ae
		f = ad
		goto a
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	e = ag
	f = ad
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	t = 1040
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		e = c
		f = t
		goto a
	}
	aj = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[294])))
	aX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[295])))
	aY = m.Env.PyDict_SetItem(m, d, aW, aX)
	a = m.M
	if aY < 0 {
		goto i
	}
	ak = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[296])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[297])))
	a1 = m.Env.PyDict_SetItem(m, d, aZ, a0)
	a = m.M
	if a1 < 0 {
		goto i
	}
	j = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	u = Fn9225(m, j+783056, a2, c, a3, a4, a5)
	a = m.M
	if u == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = d
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	if k == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	v = 1147
	l = Fn9436(m, u, aS)
	a = m.M
	if l == 0 {
		e = c
		f = v
		goto a
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if w == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		am = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = a6
H:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = am
	n = w
	x = c
	goto x
G:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		e = c
		f = v
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		e = c
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = c
	f = v
	goto a
i:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		e = c
		f = t
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		e = c
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = c
	f = t
	goto a
}
