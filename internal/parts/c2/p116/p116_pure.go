//go:build !arm64 && !amd64

package p116

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p115"
	"unsafe"
)

func Fn430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ah, b, ai, u, v, y, w, aj, ak, f, n, al, am, an, o int32
	var z, c, ao, A, ap, B, aq, p, ar, as, at, C, D, au, j, av int32
	var E, aw, F, ax, ay, g, az, G, aA, H, aB, aC, d, aD, aE, aF int32
	var aG, I, J, K, q, L, N, O, aH, aI, aJ, aK, aL, aM, aN, k int32
	var aO, aP, P, Q, R, S, T, r, s, U, V, W, X, h, i, Y int32
	var Z, aa, ab, ac, ad, e, t, ae, af, ag, l int32
	var aQ int64
	_, _, _ = an, at, aL
	x = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	ai = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	if l3 == x {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 5667
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 104795
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+104387, b+16)
	a = m.M
a:
	ag = m.G1
	Fn225(m, ag+5615, 384, ag+2828)
	a = m.M
	l = 0
b:
	m.G0 = b + 96
	return l
j:
	if j == 0 {
		goto t
	}
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if F == 0 {
		goto u
	}
	ax = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	g = ax
v:
	if g != 0 {
		goto w
	}
	r = 0
	s = 388
d:
	U = m.G1
	Fn225(m, U+5615, s, U+2828)
	a = m.M
	h = r
	i = 0
e:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if g == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if h == 0 {
		e = i
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		e = i
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		e = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = i
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		l = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		l = e
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = e
	goto b
x:
	au = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	j = au
	goto j
y:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	ao = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[1])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if B == 0 {
		goto x
	}
	aq = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	j = aq
	goto j
h:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto g
i:
	w = 0
	aj = m.G1
	ak = Fn351(m, l3, l1+l2<<2, b+80, w, b+76, l2, u, aj+5667, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak < w {
		goto y
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 5667
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 104795
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+104387, b+48)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	X = m.G1
	Fn225(m, X+5615, 392, X+2828)
	a = m.M
	h = d
	i = 0
	goto e
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if K != 0 {
		goto B
	}
	if 1073741823 < q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
C:
	h = d
	i = c
	goto e
t:
	J = m.G1
	Fn225(m, J+5615, 387, J+2828)
	a = m.M
	e = 0
	goto c
u:
	ay = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	g = ay
	goto v
w:
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto D
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = aB
E:
	if d != 0 {
		goto F
	}
	r = 0
	s = 389
	goto d
D:
	aC = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = aC
	goto E
F:
	aD = m.G12
	if d == aD {
		goto o
	}
	aE = m.G11
	if d == aE {
		goto o
	}
	aF = m.G5
	if d != aF {
		goto G
	}
o:
	aG = m.G12
	K = base.B2i32(d == aG)
	goto n
G:
	I = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= I {
		K = I
		goto n
	}
	r = d
	s = 390
	goto d
B:
	if 1073741823 < q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
H:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if N == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O != 0 {
		goto J
	}
I:
	aH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = m.G1
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, aI+52717, b)
	a = m.M
	goto l
J:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	k = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, aN)
	a = m.M
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, aP, b+80, int32(-2147483644), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if P != 0 {
		h = d
		i = P
		goto e
	}
	r = d
	s = 392
	goto d
}
func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, q, b, aQ, aR, L, aS, aT, aU, aV, N, x, aW, O, aX, aY int32
	var f, p, P, aZ, Q, a0, R, a1, a2, y, S, T, a3, U, z, a4 int32
	var V, a5, a6, h, W, X, Y, Z, j, r, a7, a8, aa, ab, ac, s int32
	var a9, ad, t, ae, af, ag, ba, i, A, g, bb, ah, bc, B, ai, C int32
	var aj, ak, D, E, al, k, F, am, an, bd, be, bf, l, ao, ap, aq int32
	var ar, as, at, n, au, av, u, aw, ax, ay, G, bg, az, bh, bi, o int32
	var bj, aA, aB, aC, aD, aE, aF, aG, bk, bl, bm, bn, bo, bp, bq, aH int32
	var H, aI, aJ, I, aK, br, aL, v, aM, aN, c, d, e, J, bs, aO int32
	var w, K int32
	_ = bo
	aP = m.G0
	q = aP - 16
	m.G0 = q
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto r
	case 1:
		goto s
	default:
		K = 0
	}
h:
	m.G0 = q + 16
	return K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn252(m, l0)
	a = m.M
	K = w
	goto h
a:
	Fn206(m, e)
	a = m.M
	Fn206(m, c)
	a = m.M
	J = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bs == J {
		w = J
		goto c
	}
	aO = m.G1
	Fn366(m)
	a = m.M
	Fn225(m, aO+42859, d, aO+2828)
	a = m.M
	w = J
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	if u == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	ay = 0
	G = 1018
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = m.Env.PyObject_Size(m, bg)
	a = m.M
	if az == -1 {
		c = n
		d = G
		e = ay
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az <= bh {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn368(m, bi, -1, 1)
	a = m.M
	if o == 0 {
		c = n
		d = G
		e = ay
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = Fn443(m, o, bj)
	a = m.M
	if 0 <= aA {
		goto t
	}
	c = n
	d = G
	e = o
	goto a
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		w = aq
		goto c
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	w = as
	goto c
k:
	am = m.T0[F].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if am != 0 {
		at = al
		n = k
		au = am
		av = F
		goto i
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		l = k
		goto d
	}
	bd = m.G27
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn263(m, an, be)
	a = m.M
	if bf != 0 {
		goto u
	}
	c = k
	d = 1017
	e = 0
	goto a
f:
	bb = m.G37
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A != bb {
		goto v
	}
	if ah <= i {
		l = g
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = *(*int32)(unsafe.Add(a, uint32(bc+i<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if ai < 1073741824 {
		ak = ai
		D = B
		goto l
	}
	E = B
m:
	at = i + 1
	n = g
	au = E
	av = 0
	goto i
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	if l2 != 0 {
		goto w
	}
	c = t
	d = 1020
	e = ae
	goto a
r:
	aR = m.G5
	if l2 == aR {
		goto x
	}
	L = 0
	if l2 == L {
		goto y
	}
	aS = m.G1
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+29677)
	a = m.M
y:
	c = L
	d = 1014
	e = 0
	goto a
x:
	aV = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if O == 0 {
		goto z
	}
	aX = m.T0[O].(func(*base.Module, int32, int32) int32)(m, x, N)
	a = m.M
	f = aX
A:
	p = 0
	P = 1015
	if f != 0 {
		goto B
	}
	c = 0
	d = P
	e = p
	goto a
z:
	aY = m.Env.PyObject_GetAttr(m, x, N)
	a = m.M
	f = aY
	goto A
B:
	aZ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if R == 0 {
		goto C
	}
	a1 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	y = a1
D:
	if y != 0 {
		goto E
	}
	c = 0
	d = P
	e = f
	goto a
C:
	a2 = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	y = a2
	goto D
E:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	a3 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if V == 0 {
		goto F
	}
	a5 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, z, U)
	a = m.M
	h = a5
G:
	W = 1016
	if h != 0 {
		goto H
	}
	c = 0
	d = W
	e = p
	goto a
F:
	a6 = m.Env.PyObject_GetAttr(m, z, U)
	a = m.M
	h = a6
	goto G
H:
	X = m.Env.PyObject_Size(m, h)
	a = m.M
	if X == -1 {
		c = h
		d = W
		e = p
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = m.G37
	if r == a7 {
		goto I
	}
	a8 = m.G32
	if r != a8 {
		goto J
	}
I:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		i = aa
		A = r
		g = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	i = aa
	A = r
	g = j
	goto f
J:
	ac = 1017
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s == 0 {
		c = 0
		d = ac
		e = p
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+112))
	if ad == 0 {
		c = s
		d = ac
		e = p
		goto a
	}
	al = -1
	k = s
	F = ad
	goto k
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ag != 0 {
		al = af
		k = t
		F = ag
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = af
	A = ba
	g = t
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(D))) = ak + 1
	E = D
	goto m
v:
	if ah <= i {
		l = g
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+i<<2+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		E = C
		goto m
	}
	ak = aj
	D = C
	goto l
u:
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto d
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		aL = I
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = br
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = aL
	goto h
t:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if aA == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if aF == 0 {
		goto L
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG != 0 {
		goto M
	}
L:
	bk = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	bl = m.G1
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, bl+52717, q)
	a = m.M
q:
	c = n
	d = 1019
	e = 0
	goto a
N:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
M:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4])))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, aD, bq)
	a = m.M
	if aH != 0 {
		goto N
	}
	goto q
	goto q
}
func Fn875(m *base.Module) int32 {
	a := m.M
	var al, b, r, am, s, an, d, t, u, ao, v, e, ap, aq, w, x int32
	var ar, y, z, A, as, B, C, at, D, E, F, au, G, f, av, H int32
	var g, aw, ax, I, h, ay, az, J, i, aA, aB, K, j, aC, aD, L int32
	var k, aE, aF, N, l, aG, aH, O, P, aI, Q, aJ, aK, R, S, aL int32
	var T, aM, aN, U, n, aO, aP, aQ, V, W, aR, X, Y, Z, aS, aa int32
	var ab, o, aT, aU, ac, c, aV, aW, aX, aY, ad, ae, aZ, af, p, a0 int32
	var a1, ag, a2, a3, ah, a4, a5, ai, q, aj, ak int32
	var a6, a7, a8 int64
	al = m.G0
	b = al - 16
	m.G0 = b
	r = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))) = s
	if s == 0 {
		goto a
	}
	an = m.G1
	d = m.G5
	t = m.Env.PySlice_New(m, d, d, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[11]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	y = m.G5
	z = m.Env.PySlice_New(m, y, ar, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	D = m.G5
	E = m.Env.PySlice_New(m, at, D, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	a6 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	J = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36]))) = K
	if K == 0 {
		goto a
	}
	j = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))) = L
	if L == 0 {
		goto a
	}
	k = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[47]))) = Q
	if Q == 0 {
		goto a
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = m.G1
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[48]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[50]))) = T
	if T == 0 {
		goto a
	}
	aM = m.G49
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = m.G1
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[51]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	aQ = m.G5
	V = m.Env.PySlice_New(m, aO, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[53])))
	X = m.G5
	Y = m.Env.PySlice_New(m, aR, X, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[54]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[55])))
	aa = m.G5
	ab = m.Env.PySlice_New(m, aS, aa, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[56]))) = ab
	if ab == 0 {
		goto a
	}
	o = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59]))) = ac
	if ac == 0 {
		goto a
	}
	c = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	ad = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[65]))) = af
	if af == 0 {
		goto a
	}
	p = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68]))) = ag
	if ag == 0 {
		goto a
	}
	a2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = m.G1
	ah = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[69]))) = ah
	if ah == 0 {
		goto a
	}
	a4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = m.G1
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[70]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	aj = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73]))) = aj
	if aj != 0 {
		ak = 0
		goto b
	}
a:
	ak = -1
b:
	m.G0 = b + 16
	return ak
}
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, D, aq, k, E, s, F, t, G, ar, as, u, H, v, I int32
	var l, at, au, av, aw, ax, J, w, x, K, ay, L, N, y, d, e int32
	var az, aA, aB, aC, O, P, aD, z, aE, g, Q, R, aF, aG, aH, S int32
	var c, aI, aJ, A, B, T, U, V, W, f, X, h, Y, aK, aL, i int32
	var Z, aa, ab, ac, C, ad, ae, af, n, ag, ah, o, ai, aj, j, p int32
	var aM, aN, aO, q, ak, al, r, am, an, ao int32
	var aP int64
	_, _ = av, aO
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aP = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 57243
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+104387, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ao = m.G1
	Fn886(m, ao+57225, 1357, ao+2447)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 57243
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21106
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+104387, b+32)
	a = m.M
	goto c
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
f:
	P = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[76])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[77])))
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aD, z, aE)
	a = m.M
	if g == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		c = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	c = g
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G22
	if aI == aJ {
		goto v
	}
	f = 0
	X = -2147483647
	h = c
	Y = b + 60
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	i = Fn895(m, h, Y, X)
	a = m.M
	if f == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto b
	}
	C = 0
	Fn934(m, i, C, C, C)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
	af = m.G1
	Fn886(m, af+57225, 1358, af+2447)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto e
n:
	J = (2 - l2) & 3
	if J == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 72 + l2<<2
	K = J
y:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay == 0 {
		j = w
		goto a
	}
	L = w + 1
	N = K + -1
	if N != 0 {
		w = L
		x = x + 4
		K = N
		goto y
	}
	y = L
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = y
	e = b + 72 + y<<2
z:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if az == 0 {
		j = d
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aA != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	aw = m.G1
	ax = Fn978(m, l3, E, b+56, b+72, l2, k, aw+57243)
	a = m.M
	if ax < 0 {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto f
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ar = m.G1
	as = Fn978(m, l3, E, b+56, b+72, l2, k, ar+57243)
	a = m.M
	if as < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto k
A:
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aB == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aC == 0 {
		goto t
	}
	O = d + 4
	if O != 2 {
		d = O
		e = e + 16
		goto z
	}
	goto f
u:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto F
	}
	aF = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_GivenExceptionMatches(m, R, aG)
	a = m.M
	if aH == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	S = Fn899(m, z)
	a = m.M
	if S == 0 {
		goto b
	}
	c = S
	goto l
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
G:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
H:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	f = B
	X = 2
	h = A
	Y = b + 56
	goto w
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ar, b, as, v, w, B, at, au, f, p, av, aw, ax, q, C int32
	var c, ay, D, az, E, aA, r, aB, aC, aD, F, G, aE, e, aF, aG int32
	var aH, aI, H, I, J, K, aJ, L, aK, N, aL, aM, d, s, aN, O int32
	var P, Q, k, x, R, S, t, aO, T, U, V, aP, aQ, aR, y, aS int32
	var aT, W, X, aU, aV, aW, g, Y, Z, aa, ab, aX, aY, u, ac, ad int32
	var ae, af, ag, ah, ai, aj, h, i, ak, al, j, am, z, an, l, n int32
	var ao, ap, aq, o int32
	var aZ int64
	_, _ = ax, aD
	A = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	as = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == A {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 35187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104795
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+104387, b)
	a = m.M
a:
	aq = m.G1
	Fn886(m, aq+35169, 1735, aq+2447)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
l:
	if e != 0 {
		goto v
	}
	j = 1736
c:
	am = m.G1
	Fn886(m, am+35169, j, am+2447)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == z {
		o = z
		goto e
	}
	l = an
	n = z
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		o = n
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		o = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
	goto e
w:
	aE = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	e = aE
	goto l
x:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	ay = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[80])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if E == 0 {
		goto w
	}
	aA = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = aA
	goto l
j:
	if l2 != 1 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
k:
	at = m.G1
	au = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, v, at+35187)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 35187
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+104387, b+32)
	a = m.M
	goto a
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto k
v:
	aF = m.G12
	if e == aF {
		goto n
	}
	aG = m.G11
	if e == aG {
		goto n
	}
	aH = m.G5
	if e != aH {
		goto A
	}
n:
	aI = m.G12
	I = base.B2i32(e == aI)
B:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if I == 0 {
		goto C
	}
	aJ = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[80])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if N == 0 {
		goto D
	}
	aL = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = aL
E:
	if d != 0 {
		goto F
	}
	j = 1737
	goto c
f:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		j = h
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = h
	goto c
A:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= H {
		I = H
		goto B
	}
	h = 1736
	i = e
	goto f
d:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		l = c
		n = ah
		goto m
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	l = c
	n = aj
	goto m
p:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
G:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if u != 0 {
		goto H
	}
	j = 1739
	goto c
D:
	aM = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = aM
	goto E
F:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+84))
	O = aN & 96
	if O == 32 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if P == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q == 0 {
		goto h
	}
	k = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if k != 0 {
		goto I
	}
	h = 1737
	i = d
	goto f
b:
	if 0 <= g {
		goto J
	}
	h = 1737
	i = d
	goto f
h:
	t = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if t == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aO == 0 {
		goto r
	}
	T = -1
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if U == 0 {
		y = T
		goto s
	}
	V = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if V < 0 {
		goto K
	}
	y = V + -1
s:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, d, y, 0)
	a = m.M
	g = aT
	goto b
I:
	x = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, d, k, 0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		g = x
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		g = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = x
	goto b
r:
	if O != 32 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if W == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X == 0 {
		goto i
	}
	aU = Fn1173(m, d, X, -1)
	a = m.M
	g = aU
	goto b
K:
	aP = m.G36
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_ExceptionMatches(m, aQ)
	a = m.M
	if aR == 0 {
		h = 1737
		i = d
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = T
	goto s
i:
	aV = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	aW = Fn1174(m, d, aV)
	a = m.M
	g = aW
	goto b
J:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		ag = d
		goto p
	}
	goto d
H:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto d
	}
	ag = u
	goto p
}
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, av, b, x, y, z, G, A, H, B, aw, ax, I, ay, J, az int32
	var K, d, L, aA, N, aB, O, e, P, aC, Q, aD, R, f, aE, C int32
	var aF, D, S, E, T, aG, U, aH, aI, aJ, V, aK, aL, aM, W, aN int32
	var X, aO, aP, g, aQ, aR, aS, h, i, j, aT, aU, k, l, Y, Z int32
	var n, aa, ab, o, ac, ad, p, ae, af, q, ag, ah, ai, r, aV, aW int32
	var aX, s, aj, ak, t, al, am, u, an, ao, v, ap, aq, w, ar, as int32
	var at, c int32
	var au, aY, aZ, a0 int64
	_, _ = aS, aX
	F = 0
	av = m.G0
	b = av - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	x = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == F {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21106
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, g+104387, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	at = m.G1
	Fn1653(m, at+11559, 85, at+1412)
	a = m.M
	c = 0
b:
	m.G0 = b + 128
	return c
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 11591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+104387, b+32)
	a = m.M
	goto d
c:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = Fn1738(m, aT, aU, i, h, j)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		c = k
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		c = k
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		c = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = k
	goto b
m:
	if l2 != 2 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	aG = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < U {
		goto u
	}
	aH = m.G12
	*(*int32)(unsafe.Add(a, uint32(aH))) = U + 1
u:
	aI = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < V {
		goto v
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = V + 1
v:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	aM = m.G11
	W = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < W {
		goto w
	}
	aN = m.G11
	*(*int32)(unsafe.Add(a, uint32(aN))) = W + 1
w:
	X = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	aO = m.G12
	aP = m.G5
	h = aP
	i = aO
	j = X
	goto c
n:
	B = 0
	aw = m.G1
	ax = Fn1730(m, l3, l1+l2<<2, b+64, B, b+96, l2, y, aw+11591, B)
	a = m.M
	if ax < B {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I != 0 {
		d = I
		goto x
	}
	ay = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto y
	}
	az = m.G12
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
y:
	K = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	d = K
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L != 0 {
		e = L
		goto z
	}
	aA = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < N {
		goto A
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = N + 1
A:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	e = O
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P != 0 {
		f = P
		goto B
	}
	aC = m.G11
	Q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Q {
		goto C
	}
	aD = m.G11
	*(*int32)(unsafe.Add(a, uint32(aD))) = Q + 1
C:
	R = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	f = R
B:
	if 1 < uint32(l2) {
		h = e
		i = d
		j = f
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aE == 0 {
		ai = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		h = e
		i = d
		j = f
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aF == 0 {
		ai = C
		goto p
	}
	h = e
	i = d
	j = f
	goto c
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, s, t, y, ao, ap, f, k, aq, ar, as, l, z int32
	var c, g, at, au, av, n, aw, ax, ay, A, B, C, D, E, o, u int32
	var az, aA, aB, F, G, aC, aD, d, H, I, J, K, aE, aF, p, L int32
	var v, N, O, P, Q, R, aG, S, aH, T, aI, aJ, aK, aL, U, V int32
	var q, e, aM, W, aN, X, aO, aP, Y, r, Z, aQ, aa, aR, ab, aS int32
	var aT, aU, aV, ac, ad, ae, af, ag, h, ah, ai, aj, w, i, ak, al int32
	var j int32
	var aW int64
	_, _ = as, ay
	x = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	an = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == x {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104795
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104387, b)
	a = m.M
a:
	ai = m.G1
	Fn2077(m, ai+73147, 13, ai+2055)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		j = i
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto c
f:
	aj = m.G1
	Fn2077(m, aj+73147, 14, aj+2055)
	a = m.M
	w = 0
	if c == w {
		j = w
		goto c
	}
	i = w
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	D = b + 68
	E = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[86])))
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	if u != az {
		goto r
	}
	F = 24
s:
	G = *(*int32)(unsafe.Add(a, uint32(o+F)))
	if G == 0 {
		goto j
	}
	aC = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, D, -2147483646, 0)
	a = m.M
	d = aC
t:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if d == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
u:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aF, b+64, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto g
	}
	v = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		O = v
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto g
	}
	O = N
v:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if p == 0 {
		goto f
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
	aG = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[89])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if T == 0 {
		goto w
	}
	aI = m.G5
	aJ = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, aI)
	a = m.M
	U = aJ
x:
	V = 0
	if V <= U {
		goto y
	}
	h = 16
b:
	ah = m.G1
	Fn2077(m, ah+73147, h, ah+2055)
	a = m.M
	i = V
	goto d
z:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto p
	}
	at = m.G1
	au = m.G6
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+40175)
	a = m.M
	goto f
h:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	c = l
	goto e
i:
	ao = m.G1
	ap = Fn2118(m, l3, l1+l2<<2, b+64, b+60, l2, s, ao+77019)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < 0 {
		goto z
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+104387, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto i
j:
	aD = m.Env.PyObject_VectorcallDict(m, o, D, int32(-2147483646), int32(0))
	a = m.M
	d = aD
	goto t
r:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+85)))
	if aA&8 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	F = aB
	goto s
w:
	aK = m.G5
	aL = m.Env.PyObject_SetAttr(m, c, S, aK)
	a = m.M
	U = aL
	goto x
y:
	q = 17
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		h = q
		goto b
	}
	aM = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[90])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aN)+76))
	if X == 0 {
		goto B
	}
	aO = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, e)
	a = m.M
	Y = aO
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y < 0 {
		goto D
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[91])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if ab == 0 {
		goto E
	}
	aS = m.G5
	aT = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, aS)
	a = m.M
	ac = aT
F:
	if 0 <= ac {
		goto G
	}
	h = 18
	goto b
B:
	aP = m.Env.PyObject_SetAttr(m, c, W, e)
	a = m.M
	Y = aP
	goto C
D:
	if 1073741823 < r {
		h = q
		goto b
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		h = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = q
	goto b
E:
	aU = m.G5
	aV = m.Env.PyObject_SetAttr(m, c, aa, aU)
	a = m.M
	ac = aV
	goto F
G:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto d
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto d
}
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, at, b, w, x, y, J, z, K, A, L, au, av, N, aw, O int32
	var ax, P, c, Q, ay, R, az, S, d, aA, B, aB, C, aC, D, T int32
	var E, U, F, V, aD, h, aE, W, aF, G, i, aG, aH, aI, e, f int32
	var aJ, aK, aL, j, k, X, Y, l, Z, aa, n, ab, ac, o, ad, ae int32
	var p, af, ag, H, q, aM, aN, aO, r, ah, ai, s, aj, ak, t, al int32
	var am, u, an, ao, v, ap, aq, ar, g int32
	var as, aP, aQ, aR int64
	_, _ = aI, aO
	I = 0
	at = m.G0
	b = at - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	w = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == I {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 20268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21106
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, i+104387, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ar = m.G1
	Fn2171(m, ar+20241, 276, ar+1602)
	a = m.M
	g = 0
c:
	m.G0 = b + 128
	return g
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 20268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21106
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+104387, b+32)
	a = m.M
	goto d
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = Fn2316(m, aJ, aK, aL, f, e)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		g = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		g = j
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = j
	goto c
n:
	if l2 != 3 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	aD = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	if h < 1073741824 {
		goto x
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
r:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	e = G
	f = G
	goto a
o:
	au = m.G1
	av = Fn2280(m, l3, l1+l2<<2, b+64, b+96, l2, x, au+20268)
	a = m.M
	if av < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N != 0 {
		c = N
		goto y
	}
	aw = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < O {
		goto z
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = O + 1
z:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	c = P
y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q != 0 {
		d = Q
		goto A
	}
	ay = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < R {
		goto B
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = R + 1
B:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	d = S
A:
	if 2 < uint32(l2) {
		e = d
		f = c
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aA != 0 {
		goto C
	}
	H = l2
	goto i
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto p
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto q
C:
	B = l2 + 1
	if B == 3 {
		e = d
		f = c
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aB == 0 {
		H = B
		goto i
	}
	C = l2 + 2
	if C == 3 {
		e = d
		f = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aC == 0 {
		H = C
		goto i
	}
	e = d
	f = c
	goto a
x:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	if h == 1073741823 {
		goto r
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = h + 2
	goto r
}
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, au, b, r, av, aw, G, H, ax, ay, az, aA, I, w, aB, J int32
	var aC, aD, c, x, K, aE, aF, p, L, s, N, aG, O, aH, aI, aJ int32
	var y, t, P, Q, R, S, aK, T, aL, u, U, V, aM, l, W, aN int32
	var X, z, aO, Y, A, aP, Z, B, aQ, aa, aR, aS, d, ab, ac, aT int32
	var aU, ad, aV, ae, aW, aX, aY, aZ, a0, o, af, ag, ah, ai, aj, ak int32
	var al, C, e, a1, a2, am, a3, an, a4, a5, a6, a7, ao, a8, q, ap int32
	var aq, ar, as, a9, ba, bb, bc, bd, be, j, D, bf, bg, bh, bi, n int32
	var bj, bk, f, g, h, i, E, bl, at, v, F int32
	k = 0
	au = m.G0
	b = au - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch av {
	case 0:
		goto n
	case 1:
		goto o
	default:
		F = k
	}
f:
	m.G0 = b + 32
	return F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2473(m, l0)
	a = m.M
	F = v
	goto f
a:
	Fn2410(m, h)
	a = m.M
	Fn2410(m, g)
	a = m.M
	E = 0
	bl = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if bl == E {
		v = E
		goto b
	}
	at = m.G1
	Fn2807(m)
	a = m.M
	Fn2460(m, at+42789, i, at+2690)
	a = m.M
	v = E
	goto b
o:
	if l2 != 0 {
		goto p
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	Fn2773(m, l, b+8, b+4, b)
	a = m.M
	Fn2770(m, l, b+20, b+16, b+12)
	a = m.M
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[95])))
	z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if Y == W {
		goto q
	}
	A = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, z, X)
	a = m.M
	if A == 0 {
		D = A
		goto d
	}
	e = A
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = m.G37
	if a1 != a2 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if am <= a3>>1 {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+an<<2)))
	ao = a5
u:
	q = ao
v:
	if q == 0 {
		D = e
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn2774(m, l, a9, ba, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2485(m, l, bc, bd, be)
	a = m.M
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = l
	g = j
	h = j
	i = 3024
	goto a
n:
	aw = m.G5
	if l2 == aw {
		goto w
	}
	G = 3020
	H = 0
	if l2 != 0 {
		goto x
	}
	f = l1
	g = 0
	h = H
	i = G
	goto a
w:
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[95])))
	w = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if J == 0 {
		goto y
	}
	aC = m.T0[J].(func(*base.Module, int32, int32) int32)(m, w, I)
	a = m.M
	c = aC
z:
	x = 3022
	if c != 0 {
		goto A
	}
	K = 0
	f = l1
	g = K
	h = K
	i = x
	goto a
x:
	ax = m.G1
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+29677)
	a = m.M
	f = l1
	g = 0
	h = H
	i = G
	goto a
y:
	aD = m.Env.PyObject_GetAttr(m, w, I)
	a = m.M
	c = aD
	goto z
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G37
	p = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aE != aF {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= s {
		goto i
	}
	if s <= L>>1 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aG+s<<2))) = p
c:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aK = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < T {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = T + 1
D:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aM = m.G5
	F = aM
	goto f
B:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	y = 0
	t = m.Env.PyObject_VectorcallMethod(m, aJ, b+24, int32(-2147483646), y)
	a = m.M
	if t == y {
		f = l1
		g = y
		h = c
		i = x
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
i:
	O = 0
	aH = m.Env.PyList_Append(m, c, p)
	a = m.M
	if O <= aH {
		goto c
	}
	f = l1
	g = O
	h = c
	i = x
	goto a
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn2774(m, l, bf, bg, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2410(m, bi)
	a = m.M
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2410(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2410(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = l
	g = D
	h = n
	i = 3026
	goto a
q:
	C = m.Env.PyObject_GetAttr(m, z, X)
	a = m.M
	if C == 0 {
		D = C
		goto d
	}
	e = C
	goto r
p:
	aP = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[95])))
	B = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if aa == 0 {
		goto E
	}
	aR = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, B, Z)
	a = m.M
	d = aR
F:
	ab = 3026
	ac = 0
	if d != 0 {
		goto G
	}
	f = l1
	g = ac
	h = 0
	i = ab
	goto a
E:
	aS = m.Env.PyObject_GetAttr(m, B, Z)
	a = m.M
	d = aS
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G37
	if aT != aU {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad <= aV>>1 {
		goto I
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+ae<<2)))
	o = aX
k:
	if o == 0 {
		f = l1
		g = ac
		h = d
		i = ab
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		v = aj
		goto b
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	v = al
	goto b
H:
	a0 = Fn2922(m, d)
	a = m.M
	o = a0
	goto k
I:
	aY = m.G1
	aZ = Fn2916(m, aY+806204, d)
	a = m.M
	o = aZ
	goto k
s:
	a8 = Fn2922(m, e)
	a = m.M
	q = a8
	goto v
t:
	a6 = m.G1
	a7 = Fn2916(m, a6+806204, e)
	a = m.M
	ao = a7
	goto u
}
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, au, b, r, av, aw, G, H, ax, ay, az, aA, I, w, aB, J int32
	var aC, aD, c, x, K, aE, aF, p, L, s, N, aG, O, aH, aI, aJ int32
	var y, t, P, Q, R, S, aK, T, aL, u, U, V, aM, l, W, aN int32
	var X, z, aO, Y, A, aP, Z, B, aQ, aa, aR, aS, d, ab, ac, aT int32
	var aU, ad, aV, ae, aW, aX, aY, aZ, a0, o, af, ag, ah, ai, aj, ak int32
	var al, C, e, a1, a2, am, a3, an, a4, a5, a6, a7, ao, a8, q, ap int32
	var aq, ar, as, a9, ba, bb, bc, bd, be, j, D, bf, bg, bh, bi, n int32
	var bj, bk, f, g, h, i, E, bl, at, v, F int32
	k = 0
	au = m.G0
	b = au - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch av {
	case 0:
		goto n
	case 1:
		goto o
	default:
		F = k
	}
f:
	m.G0 = b + 32
	return F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2473(m, l0)
	a = m.M
	F = v
	goto f
a:
	Fn2410(m, h)
	a = m.M
	Fn2410(m, g)
	a = m.M
	E = 0
	bl = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if bl == E {
		v = E
		goto b
	}
	at = m.G1
	Fn2807(m)
	a = m.M
	Fn2460(m, at+42789, i, at+2690)
	a = m.M
	v = E
	goto b
o:
	if l2 != 0 {
		goto p
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	Fn2773(m, l, b+8, b+4, b)
	a = m.M
	Fn2770(m, l, b+20, b+16, b+12)
	a = m.M
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[95])))
	z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if Y == W {
		goto q
	}
	A = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, z, X)
	a = m.M
	if A == 0 {
		D = A
		goto d
	}
	e = A
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = m.G37
	if a1 != a2 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if am <= a3>>1 {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+an<<2)))
	ao = a5
u:
	q = ao
v:
	if q == 0 {
		D = e
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn2774(m, l, a9, ba, bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2485(m, l, bc, bd, be)
	a = m.M
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = l
	g = j
	h = j
	i = 3045
	goto a
n:
	aw = m.G5
	if l2 == aw {
		goto w
	}
	G = 3041
	H = 0
	if l2 != 0 {
		goto x
	}
	f = l1
	g = 0
	h = H
	i = G
	goto a
w:
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[95])))
	w = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if J == 0 {
		goto y
	}
	aC = m.T0[J].(func(*base.Module, int32, int32) int32)(m, w, I)
	a = m.M
	c = aC
z:
	x = 3043
	if c != 0 {
		goto A
	}
	K = 0
	f = l1
	g = K
	h = K
	i = x
	goto a
x:
	ax = m.G1
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+29677)
	a = m.M
	f = l1
	g = 0
	h = H
	i = G
	goto a
y:
	aD = m.Env.PyObject_GetAttr(m, w, I)
	a = m.M
	c = aD
	goto z
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G37
	p = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aE != aF {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= s {
		goto i
	}
	if s <= L>>1 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aG+s<<2))) = p
c:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aK = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < T {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = T + 1
D:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aM = m.G5
	F = aM
	goto f
B:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	y = 0
	t = m.Env.PyObject_VectorcallMethod(m, aJ, b+24, int32(-2147483646), y)
	a = m.M
	if t == y {
		f = l1
		g = y
		h = c
		i = x
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
i:
	O = 0
	aH = m.Env.PyList_Append(m, c, p)
	a = m.M
	if O <= aH {
		goto c
	}
	f = l1
	g = O
	h = c
	i = x
	goto a
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn2774(m, l, bf, bg, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2410(m, bi)
	a = m.M
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2410(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2410(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	f = l
	g = D
	h = n
	i = 3047
	goto a
q:
	C = m.Env.PyObject_GetAttr(m, z, X)
	a = m.M
	if C == 0 {
		D = C
		goto d
	}
	e = C
	goto r
p:
	aP = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[95])))
	B = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if aa == 0 {
		goto E
	}
	aR = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, B, Z)
	a = m.M
	d = aR
F:
	ab = 3047
	ac = 0
	if d != 0 {
		goto G
	}
	f = l1
	g = ac
	h = 0
	i = ab
	goto a
E:
	aS = m.Env.PyObject_GetAttr(m, B, Z)
	a = m.M
	d = aS
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G37
	if aT != aU {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad <= aV>>1 {
		goto I
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+ae<<2)))
	o = aX
k:
	if o == 0 {
		f = l1
		g = ac
		h = d
		i = ab
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		v = aj
		goto b
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	v = al
	goto b
H:
	a0 = Fn2922(m, d)
	a = m.M
	o = a0
	goto k
I:
	aY = m.G1
	aZ = Fn2916(m, aY+806204, d)
	a = m.M
	o = aZ
	goto k
s:
	a8 = Fn2922(m, e)
	a = m.M
	q = a8
	goto v
t:
	a6 = m.G1
	a7 = Fn2916(m, a6+806204, e)
	a = m.M
	ao = a7
	goto u
}
func Fn2989(m *base.Module) int32 {
	a := m.M
	var L, b, s, d, g, N, O, P, Q, R, S, T, t, h, U, V int32
	var W, X, Y, Z, u, i, aa, ab, ac, ad, ae, af, v, j, ag, ah int32
	var ai, aj, ak, al, w, k, am, an, ao, ap, aq, x, l, ar, as, at int32
	var au, av, y, n, aw, ax, ay, az, aA, z, c, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ, aR, aS, p, aT int32
	var aU, aV, aW, aX, aY, aZ, B, e, a0, a1, a2, a3, a4, a5, a6, C int32
	var D, a7, a8, a9, ba, E, f, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var F, G, H, q, I, r, J, K, o int32
	var bk, bl int64
	L = m.G0
	b = L - 160
	m.G0 = b
	s = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		o = s
		goto b
	}
	g = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	t = Fn3005(m, b+44, b+48, R, S, T, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	bk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(bk, int64(32))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	u = Fn3005(m, b+40, b+48, X, Y, Z, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	v = Fn3005(m, b+36, b+48, ad, ae, af, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	w = Fn3005(m, b+32, b+48, aj, ak, al, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	x = Fn3005(m, b+28, b+48, ao, ap, aq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	y = Fn3005(m, b+24, b+48, at, au, av, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	z = Fn3005(m, b+20, b+48, ay, az, aA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133]))) = z
	if z == 0 {
		goto a
	}
	c = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	bl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bl
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	B = Fn3005(m, b+16, b+48, aY, aX, aW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	E = Fn3005(m, b+12, b+48, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))) = E
	if E == 0 {
		goto a
	}
	f = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	F = Fn3005(m, b+8, b+48, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170]))) = F
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		o = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	q = 0
	if H == q {
		K = q
		goto c
	}
	o = q
b:
	m.G0 = b + 160
	return o
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = K
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		o = s
		goto b
	}
	r = -1
	J = I + r
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		o = r
		goto b
	}
	K = r
	goto c
}
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, aD, D, E, d, h, p, F, G, q, aE, aF, H, I, J int32
	var r, s, t, K, L, u, N, v, aG, O, P, aH, aI, w, Q, x int32
	var R, S, aJ, aK, T, U, V, W, X, Y, Z, aa, ab, y, ac, i int32
	var aL, aM, aN, ad, aO, z, aP, f, ae, af, aQ, aR, aS, ag, c, aT int32
	var aU, A, B, ah, ai, aj, ak, e, g, al, am, C, an, ao, ap, aq int32
	var ar, as, j, k, at, au, av, aw, l, aV, aW, aX, n, ax, ay, az int32
	var aA, aB, o int32
	var aY int64
	_, _ = aN, aX
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = m.G1
	D = 1
	if D < l2 {
		goto o
	}
	E = D
p:
	d = m.Env.PyTuple_FromArray(m, l1+4, E+-1)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	if l3 == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto g
	}
	if l2 == 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
q:
	G = 1
	if l2 < G {
		goto s
	}
	q = G
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+87)))
	if aF&4 == 0 {
		goto u
	}
	H = 2
	I = l1 + l2<<(uint(H)%32)
	J = q << (uint(H) % 32)
	r = b + 72 + J
	s = 0
v:
	t = s << 2
	K = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if L == 0 {
		goto w
	}
	u = r + 4
	N = L
	v = b + 64 + J
x:
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if aG == K {
		goto y
	}
	O = 4
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P != 0 {
		u = u + O
		N = P
		v = v + O
		goto x
	}
w:
	aH = m.G1
	aI = Fn3407(m, K, b+72, r, b+68, aH+87372)
	a = m.M
	switch aI + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto z
	}
h:
	S = s + 1
	if S != h {
		s = S
		goto v
	}
A:
	if 0 < l2 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = (1 - l2) & 7
	if U == 0 {
		Z = l2
		goto B
	}
	V = U
	W = l2
C:
	if T == 0 {
		goto i
	}
	X = W + 1
	Y = V + -1
	if Y != 0 {
		V = Y
		W = X
		goto C
	}
	Z = X
B:
	if uint32(l2+6) < 7 {
		goto c
	}
	aa = Z + -1
D:
	if T == 0 {
		goto i
	}
	ab = aa + 8
	if ab != 0 {
		aa = ab
		goto D
	}
c:
	ad = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[172])))
	z = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[173])))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aO, z, aP)
	a = m.M
	if f == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		c = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
	c = f
j:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G22
	if aT == aU {
		goto F
	}
	e = 0
	g = c
	al = b + 76
	am = -2147483648
G:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	an = Fn3295(m, g, al, am, C)
	a = m.M
	if e == C {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if an != 0 {
		j = an
		goto H
	}
l:
	as = m.G1
	Fn3304(m, as+87318, 291, as+2006)
	a = m.M
	j = 0
H:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if k == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		o = j
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		o = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = j
f:
	m.G0 = b + 80
	return o
o:
	E = l2
	goto p
a:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aB = m.G1
	Fn3304(m, aB+87318, 289, aB+2006)
	a = m.M
	o = 0
	goto f
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 87372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104795
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, l+104387, b+32)
	a = m.M
	goto b
g:
	if l2 < 1 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	goto c
s:
	q = l2
	goto t
u:
	aJ = m.G1
	aK = Fn3409(m, l3, b+72, b+64, q, h, aJ+87372, 1)
	a = m.M
	if aK < 0 {
		goto b
	}
	goto A
z:
	x = *(*int32)(unsafe.Add(a, uint32(I+t)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto h
y:
	w = *(*int32)(unsafe.Add(a, uint32(I+t)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 87372
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104795
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, i+104387, b)
	a = m.M
	goto a
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto M
	}
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, af, aR)
	a = m.M
	if aS == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ag = Fn3307(m, z)
	a = m.M
	if ag == 0 {
		goto l
	}
	c = ag
	goto j
F:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
N:
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ai + 1
O:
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
	e = B
	g = A
	al = b + 72
	am = 1
	goto G
}
func Fn3454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, s, t, C, u, aq, ar, g, j, as, at, au, k int32
	var D, v, h, av, aw, ax, l, ay, az, aA, E, F, G, H, I, n int32
	var w, aB, aC, aD, J, K, aE, aF, e, L, N, O, P, aG, aH, c int32
	var Q, x, R, S, T, aI, aJ, aK, U, V, W, y, z, o, X, d int32
	var Y, aL, aM, Z, aa, aN, p, ab, ac, ad, ae, af, ag, ah, ai, aO int32
	var A, q, aj, ak, al, f, r, am, an, i int32
	var aP int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == B {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 82623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104795
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+104387, b)
	a = m.M
a:
	ak = m.G1
	Fn3304(m, ak+82552, 354, ak+2006)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		i = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		i = f
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = f
	goto c
k:
	f = 0
	goto b
e:
	al = m.G1
	Fn3304(m, al+82552, 355, al+2006)
	a = m.M
	goto k
s:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = b + 68
	I = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[176])))
	if w != aB {
		goto u
	}
	J = 24
v:
	K = *(*int32)(unsafe.Add(a, uint32(n+J)))
	if K == 0 {
		goto l
	}
	aE = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, H, -2147483646, 0)
	a = m.M
	e = aE
w:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if e == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
x:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aH, b+64, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto f
	}
	x = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		S = x
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto f
	}
	S = R
y:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if c == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G37
	if aI != aJ {
		goto n
	}
	aK = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if aK == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= 1073741823 {
		goto z
	}
	d = c
g:
	Y = 0
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[178])))
	Z = m.Env.PySequence_Contains(m, d, aM)
	a = m.M
	if Y <= Z {
		goto A
	}
	ah = 356
B:
	ai = m.G1
	Fn3304(m, ai+82552, ah, ai+2006)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aO
	q = Y
C:
	if 1073741823 < A {
		f = q
		goto b
	}
	aj = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		f = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto b
D:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto s
	}
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+40175)
	a = m.M
	goto e
i:
	if l2 != 1 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	v = k
	goto h
j:
	u = 0
	aq = m.G1
	ar = Fn3405(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, aq+82623, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < u {
		goto D
	}
	if l2 != 0 {
		v = g
		goto h
	}
	if g != 0 {
		v = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 82623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104795
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, j+104387, b+32)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto j
l:
	aF = m.Env.PyObject_VectorcallDict(m, n, H, int32(-2147483646), int32(0))
	a = m.M
	e = aF
	goto w
u:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aC&8 == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	J = aD
	goto v
G:
	if 1073741823 < y {
		goto o
	}
	af = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ag = m.G1
	Fn3304(m, ag+82552, 355, ag+2006)
	a = m.M
	goto k
p:
	if 1073741823 < z {
		d = o
		goto g
	}
	X = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		d = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto g
n:
	W = m.Env.PySequence_List(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if W == 0 {
		goto G
	}
	z = y
	o = W
	goto p
z:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	z = V
	o = c
	goto p
A:
	if Z != 1 {
		goto d
	}
	aa = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[178])))
	p = Fn3448(m, aa+817124, d, aN)
	a = m.M
	if p != 0 {
		goto H
	}
	ah = 357
	goto B
d:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad <= 1073741823 {
		goto I
	}
	f = d
	goto b
H:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
I:
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	A = ae
	q = d
	goto C
}
func Fn4196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, B, an, l, C, r, D, s, E, t, ao, ap, u, F, v int32
	var G, n, aq, ar, as, w, at, au, H, x, y, I, av, J, K, z int32
	var e, f, aw, ax, ay, az, L, c, N, g, aA, O, aB, P, aC, aD int32
	var d, Q, aE, aF, h, R, A, S, T, U, aG, aH, V, W, X, Y int32
	var Z, aa, ab, ac, i, ad, ae, af, ag, j, o, aI, aJ, aK, p, ah int32
	var ai, q, aj, ak, al, k int32
	var aL int64
	_, _ = as, aK
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+104387, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	al = m.G1
	Fn4108(m, al+57127, 184, al+1242)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 57164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+104387, b+32)
	a = m.M
	goto b
s:
	j = e + 2
	goto a
t:
	j = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aA = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[181])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if P == 0 {
		goto v
	}
	aC = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	d = aC
w:
	if d == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto h
	}
	A = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		T = A
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto h
	}
	T = S
y:
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if V == 0 {
		goto f
	}
	i = V
z:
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
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
o:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto A
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
B:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av == 0 {
		j = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto B
	}
	z = J
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
C:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw == 0 {
		j = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax != 0 {
		goto D
	}
	j = e + 1
	goto a
p:
	w = 0
	at = m.G1
	au = Fn4159(m, l3, C, b+56, w, b+72, l2, l, at+57164, w)
	a = m.M
	if au < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ao = m.G1
	ap = Fn4159(m, l3, C, b+56, t, b+72, l2, l, ao+57164, t)
	a = m.M
	if ap < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
D:
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ay == 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if az == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto C
	}
	goto e
v:
	aD = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	d = aD
	goto w
f:
	ac = m.G1
	Fn4108(m, ac+57127, 189, ac+1242)
	a = m.M
	i = 0
	goto z
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn4832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, at, b, K, o, L, x, N, y, O, z, P, au, av, A, Q int32
	var B, R, C, S, p, aw, ax, ay, az, aA, T, U, D, E, aB, F int32
	var G, f, g, aC, aD, aE, aF, V, c, W, h, aG, aH, i, j, X int32
	var Y, H, I, Z, aa, d, e, q, r, k, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, s, ak, al, l, t, aI, aJ, aK, u, am, an, v, ao int32
	var ap, w, aq, ar, as, n int32
	var aL, aM int64
	_, _ = ay, aK
	J = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == J {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 47989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+104387, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	as = m.G1
	Fn4675(m, as+47771, 242, as+1805)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 47989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+104387, b+32)
	a = m.M
	goto b
t:
	l = g + 2
	goto a
u:
	l = g + 3
	goto a
v:
	l = l2 + E
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G22
	if aG == aH {
		goto x
	}
	d = 0
	e = c
	q = b + 68
	r = -2147483647
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = Fn4668(m, e, q, r)
	a = m.M
	if d == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if k != 0 {
		goto y
	}
	af = m.G1
	Fn4675(m, af+47771, 244, af+1805)
	a = m.M
y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if h == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		n = k
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		n = k
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = k
	goto d
p:
	T = 3
	U = l2 & T
	if U == T {
		G = l2
		goto z
	}
	D = b + 80 + l2<<2
	E = 0
A:
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if aB == 0 {
		goto v
	}
	F = E + 1
	if U^F != 3 {
		D = D + 4
		E = F
		goto A
	}
	G = l2 + F
z:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + G<<2
	g = G
B:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		l = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto C
	}
	l = g + 1
	goto a
q:
	az = m.G1
	aA = Fn4803(m, l3, L, b+64, b+80, l2, o, az+47989)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto p
k:
	if l2 != 3 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	au = m.G1
	av = Fn4803(m, l3, L, b+64, b+80, l2, o, au+47989)
	a = m.M
	if av < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
C:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto u
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto B
	}
	goto e
x:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
J:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
K:
	H = 2
	I = b + 64
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		d = j
		e = i
		q = I
		r = H
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		d = j
		e = i
		q = I
		r = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = j
	e = i
	q = I
	r = H
	goto h
}
func Fn5061(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, c, cs, d, ct, cu, e int32
	var f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(37))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[189])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[190])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[191])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[192])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[193])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[194])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[195])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[196])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[197])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[198])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[199])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[200])))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	aF = m.Env.PyDict_SetItem(m, b, aC, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[201])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = m.Env.PyDict_SetItem(m, b, aH, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[202])))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	aP = m.Env.PyDict_SetItem(m, b, aM, aO)
	a = m.M
	if aP < 0 {
		goto a
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[203])))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	aU = m.Env.PyDict_SetItem(m, b, aR, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[204])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+80))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[205])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	a4 = m.Env.PyDict_SetItem(m, b, a1, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[206])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	a9 = m.Env.PyDict_SetItem(m, b, a6, a8)
	a = m.M
	if a9 < 0 {
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[207])))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	be = m.Env.PyDict_SetItem(m, b, bb, bd)
	a = m.M
	if be < 0 {
		goto a
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[208])))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+96))
	bj = m.Env.PyDict_SetItem(m, b, bg, bi)
	a = m.M
	if bj < 0 {
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[209])))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+100))
	bo = m.Env.PyDict_SetItem(m, b, bl, bn)
	a = m.M
	if bo < 0 {
		goto a
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[210])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+104))
	bt = m.Env.PyDict_SetItem(m, b, bq, bs)
	a = m.M
	if bt < 0 {
		goto a
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[211])))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+108))
	by = m.Env.PyDict_SetItem(m, b, bv, bx)
	a = m.M
	if by < 0 {
		goto a
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[212])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+112))
	bD = m.Env.PyDict_SetItem(m, b, bA, bC)
	a = m.M
	if bD < 0 {
		goto a
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[213])))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+116))
	bI = m.Env.PyDict_SetItem(m, b, bF, bH)
	a = m.M
	if bI < 0 {
		goto a
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[214])))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+120))
	bN = m.Env.PyDict_SetItem(m, b, bK, bM)
	a = m.M
	if bN < 0 {
		goto a
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[215])))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+124))
	bS = m.Env.PyDict_SetItem(m, b, bP, bR)
	a = m.M
	if bS < 0 {
		goto a
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[216])))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	bX = m.Env.PyDict_SetItem(m, b, bU, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[217])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[218])))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	b7 = m.Env.PyDict_SetItem(m, b, b4, b6)
	a = m.M
	if b7 < 0 {
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[219])))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+140))
	cc = m.Env.PyDict_SetItem(m, b, b9, cb)
	a = m.M
	if cc < 0 {
		goto a
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[220])))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+144))
	ch = m.Env.PyDict_SetItem(m, b, ce, cg)
	a = m.M
	if ch < 0 {
		goto a
	}
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[221])))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+148))
	cm = m.Env.PyDict_SetItem(m, b, cj, cl)
	a = m.M
	if cm < 0 {
		goto a
	}
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[222])))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+152))
	cr = m.Env.PyDict_SetItem(m, b, co, cq)
	a = m.M
	if cr < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cs = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d {
		goto c
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cu
	return c
b:
	g = m.G1
	Fn5078(m, g+77754, 220, g+1639)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5073(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(35))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[189])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[190])))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = m.Env.PyDict_SetItem(m, b, B, D)
	a = m.M
	if E < 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	J = m.Env.PyDict_SetItem(m, b, G, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.Env.PyDict_SetItem(m, b, L, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[193])))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(S)+32))
	U = m.Env.PyDict_SetItem(m, b, R, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[194])))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	Z = m.Env.PyDict_SetItem(m, b, W, Y)
	a = m.M
	if Z < 0 {
		goto a
	}
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[195])))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	ae = m.Env.PyDict_SetItem(m, b, ab, ad)
	a = m.M
	if ae < 0 {
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[196])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	aj = m.Env.PyDict_SetItem(m, b, ag, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[197])))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	an = *(*int32)(unsafe.Add(a, uint32(am)+48))
	ao = m.Env.PyDict_SetItem(m, b, al, an)
	a = m.M
	if ao < 0 {
		goto a
	}
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[198])))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	at = m.Env.PyDict_SetItem(m, b, aq, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[199])))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	ay = m.Env.PyDict_SetItem(m, b, av, ax)
	a = m.M
	if ay < 0 {
		goto a
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[200])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+60))
	aD = m.Env.PyDict_SetItem(m, b, aA, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[201])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	aI = m.Env.PyDict_SetItem(m, b, aF, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[202])))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	aN = m.Env.PyDict_SetItem(m, b, aK, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[203])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[204])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[205])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+80))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[206])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+84))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[207])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+88))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[208])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[210])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+96))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[209])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+100))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[211])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+104))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[212])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+108))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[213])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+112))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[214])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+116))
	bL = m.Env.PyDict_SetItem(m, b, bI, bK)
	a = m.M
	if bL < 0 {
		goto a
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[215])))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+120))
	bQ = m.Env.PyDict_SetItem(m, b, bN, bP)
	a = m.M
	if bQ < 0 {
		goto a
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[218])))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+124))
	bV = m.Env.PyDict_SetItem(m, b, bS, bU)
	a = m.M
	if bV < 0 {
		goto a
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[219])))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+128))
	b0 = m.Env.PyDict_SetItem(m, b, bX, bZ)
	a = m.M
	if b0 < 0 {
		goto a
	}
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[220])))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+132))
	b5 = m.Env.PyDict_SetItem(m, b, b2, b4)
	a = m.M
	if b5 < 0 {
		goto a
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[216])))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+136))
	ca = m.Env.PyDict_SetItem(m, b, b7, b9)
	a = m.M
	if ca < 0 {
		goto a
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[217])))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+140))
	cf = m.Env.PyDict_SetItem(m, b, cc, ce)
	a = m.M
	if cf < 0 {
		goto a
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[221])))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+144))
	ck = m.Env.PyDict_SetItem(m, b, ch, cj)
	a = m.M
	if ck < 0 {
		goto a
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[222])))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+148))
	cp = m.Env.PyDict_SetItem(m, b, cm, co)
	a = m.M
	if cp < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn5078(m, l+77754, 1327, l+1639)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn5219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, aB, b, c, aC, B, s, t, C, aD, aE, h, u, D, v, E int32
	var i, aF, F, G, aG, aH, aI, H, I, w, J, q, x, g, K, aJ int32
	var aK, L, y, aL, aM, N, aN, aO, l, O, P, Q, R, S, aP, z int32
	var aQ, n, T, U, aR, aS, aT, V, d, e, W, X, aU, aV, aW, A int32
	var aX, aY, aZ, a0, a1, a2, Y, Z, a3, aa, a4, ab, a5, a6, ac, a7 int32
	var a8, a9, ba, ad, ae, af, ag, ah, ai, j, k, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, f, at, r, au, av, aw, ax, ay, az, aA, o int32
	var bb int64
	_ = aI
	p = 0
	aB = m.G0
	b = aB - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == p {
		o = p
		goto d
	}
	aC = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s <= -1 {
		goto b
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56016
	aF = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	if -1 < l2 {
		goto w
	}
	F = i + 5039
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if -1 < l2 {
		goto y
	}
	G = i + 21106
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, i+104387, b)
	a = m.M
b:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aA = m.G1
	Fn5078(m, aA+55990, 462, aA+1639)
	a = m.M
	o = p
d:
	m.G0 = b + 32
	return o
c:
	K = 0
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[186])))
	L = m.Env.PyDict_Contains(m, c, aK)
	a = m.M
	if K <= L {
		goto A
	}
	f = 486
a:
	at = m.G1
	Fn5078(m, at+55990, f, at+1639)
	a = m.M
	r = K
B:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		o = r
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		o = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = r
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
	g = q
	goto c
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= J {
		g = w
		goto c
	}
	q = w
	x = J
	goto f
D:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	switch l2 {
	case 0:
		goto E
	case 1:
		goto C
	default:
		goto v
	}
i:
	aD = m.G1
	aE = Fn5203(m, l3, l1+l2<<2, b+24, c, b+20, l2, s, aD+56016, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aE < 0 {
		goto D
	}
	if h != 0 {
		g = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if D < 1073741824 {
		q = u
		x = D
		goto f
	}
	g = u
	goto c
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	goto i
E:
	v = *(*int32)(unsafe.Add(a, uint32(B)+8))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if E < 1073741824 {
		q = v
		x = E
		goto f
	}
	g = v
	goto c
w:
	F = i + 4536
	goto x
y:
	G = i + 104795
	goto z
A:
	if L != 1 {
		goto G
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	N = 487
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	l = Fn5063(m, aO, b+28, -2147483647, y)
	a = m.M
	if l == y {
		f = N
		goto a
	}
	O = 0
	Fn5112(m, l, O, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		f = N
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	R = 487
	if Q == 0 {
		ar = R
		as = l
		goto l
	}
	f = R
	goto a
l:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	f = ar
	goto a
G:
	S = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[224])))
	z = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[225])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aP, z, aQ)
	a = m.M
	if n == 0 {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	d = n
m:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto I
	}
	W = 0
	j = W
	k = W
n:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if j == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	an = 488
	if k == 0 {
		f = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		f = an
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	aq = 488
	if ap != 0 {
		f = aq
		goto a
	}
	ar = aq
	as = k
	goto l
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto p
	}
	aR = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT != 0 {
		goto J
	}
	f = 488
	goto a
p:
	V = Fn5081(m, z)
	a = m.M
	if V != 0 {
		d = V
		goto m
	}
	f = 488
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
I:
	X = 0
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[187])))
	aW = m.Env.PyDict_SetItem(m, e, aV, g)
	a = m.M
	if !(X <= aW) {
		j = X
		k = e
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(A)+84))
	aY = m.G38
	if A == aY {
		goto q
	}
	if aX&536870912 != 0 {
		goto q
	}
	aZ = m.G38
	a0 = m.Env.PyType_IsSubtype(m, A, aZ)
	a = m.M
	if a0 == 0 {
		goto K
	}
q:
	a1 = Fn5220(m, e, c)
	a = m.M
	Y = a1
L:
	Z = 0
	if Y < Z {
		goto e
	}
	a3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[227])))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+64))
	if ab == 0 {
		goto M
	}
	a5 = m.G1
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+8445)
	a = m.M
	if a6 != 0 {
		goto e
	}
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, aa, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ac != 0 {
		ae = ac
		goto r
	}
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 != 0 {
		goto e
	}
	a8 = m.G1
	a9 = m.G18
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+40250)
	a = m.M
e:
	j = e
	k = Z
	goto n
K:
	a2 = Fn5221(m, e, c)
	a = m.M
	Y = a2
	goto L
r:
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
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	r = ae
	goto B
M:
	ad = m.Env.PyObject_Call(m, d, aa, e)
	a = m.M
	if ad == 0 {
		goto e
	}
	ae = ad
	goto r
}
func Fn5241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, au, b, av, u, v, B, w, aw, ax, f, p, ay, az, aA, q int32
	var C, e, aB, D, aC, E, aD, r, aE, aF, aG, F, G, aH, h, H int32
	var I, aI, J, aJ, x, aK, l, K, L, aL, aM, aN, N, d, aO, O int32
	var aP, P, aQ, aR, c, s, Q, aS, R, aT, S, aU, aV, i, aW, aX int32
	var y, z, T, U, V, W, n, X, j, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, k, aq, g, t, ar int32
	var as, at, o int32
	var aY int64
	_, _ = aA, aG
	A = 0
	au = m.G0
	b = au - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	av = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	if l3 == A {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 59807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104795
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+104387, b)
	a = m.M
a:
	at = m.G1
	Fn5078(m, at+59781, 884, at+1639)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
j:
	if h != 0 {
		goto t
	}
	k = 890
b:
	aq = m.G1
	Fn5078(m, aq+59781, k, aq+1639)
	a = m.M
	g = 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = g
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		o = g
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = g
	goto c
u:
	aH = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	h = aH
	goto j
v:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aB = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[188])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if E == 0 {
		goto u
	}
	aD = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	h = aD
	goto j
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	e = q
	goto e
i:
	w = 0
	aw = m.G1
	ax = Fn5203(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, aw+59807, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax < w {
		goto v
	}
	if l2 != 0 {
		e = f
		goto e
	}
	if f != 0 {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 59807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+104387, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
t:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aI = m.G5
	if h == aI {
		goto y
	}
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[224])))
	x = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[229])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, x, aK)
	a = m.M
	if l == 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	d = l
l:
	aO = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[230])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if P == 0 {
		goto A
	}
	aQ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	c = aQ
B:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto C
	}
	if 1073741823 < s {
		goto m
	}
	Q = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aS = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[188])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if S == 0 {
		goto D
	}
	aU = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	i = aU
E:
	if i == 0 {
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G22
	if aW == aX {
		goto G
	}
	n = c
	X = b + 60
	j = 0
	Y = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	Z = 0
	aa = Fn5063(m, n, X, Y, Z)
	a = m.M
	if j == Z {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if aa != 0 {
		g = aa
		goto d
	}
g:
	k = 891
	goto b
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
F:
	am = 891
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		k = am
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		k = am
		goto b
	}
	ap = c
	goto p
C:
	ak = 891
	if 1073741823 < s {
		k = ak
		goto b
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		ap = d
		goto p
	}
	k = ak
	goto b
y:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		g = ah
		goto d
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	g = aj
	goto d
z:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto I
	}
	aL = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, L, aM)
	a = m.M
	if aN == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	N = Fn5081(m, x)
	a = m.M
	if N == 0 {
		goto g
	}
	d = N
	goto l
A:
	aR = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	c = aR
	goto B
D:
	aV = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	i = aV
	goto E
G:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
J:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
K:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto q
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	n = y
	X = b + 56
	j = z
	Y = 2
	goto H
}
func Fn6368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, e, c, aI, aJ, aK, aL, aM, i, L, aN, aO, aP, N, aQ, aR int32
	var O, P, q, aS, Q, R, w, aT, aU, b, n, x, g, aV, aW, S int32
	var aX, y, T, z, U, A, V, B, W, X, aY, aZ, a0, Y, Z, aa int32
	var ab, ac, ad, C, r, ae, af, ag, a1, D, a2, o, ah, ai, a3, a4 int32
	var a5, aj, f, a6, a7, E, F, ak, al, am, an, p, ao, ap, j, a8 int32
	var a9, ba, d, aq, ar, as, at, G, bb, bc, bd, be, au, av, aw, ax int32
	var bf, ay, H, bg, az, bh, bi, I, s, aA, aB, k, l, t, u, aC int32
	var aD, h, aE, aF, J, bj, aG, v, K int32
	_ = aP
	aH = m.G0
	e = aH - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
k:
	m.G0 = e + 16
	return K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6261(m, l0)
	a = m.M
	K = v
	goto k
a:
	J = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == J {
		v = J
		goto c
	}
	aG = m.G1
	Fn6373(m)
	a = m.M
	Fn6248(m, aG+29050, 112, aG+1761)
	a = m.M
	v = J
	goto c
d:
	if h == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = u
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		h = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto d
b:
	if k == 0 {
		h = l
		goto d
	}
	t = k
	u = l
	goto l
f:
	g = x
w:
	if n != 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G37
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aV != aW {
		goto y
	}
	if S <= g {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aX+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T < 1073741824 {
		A = y
		V = T
		goto m
	}
	B = y
n:
	ad = B
	C = g + 1
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[231])))
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[232])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if o == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G22
	if a6 == a7 {
		goto B
	}
	p = f
	ao = -2147483646
	ap = e + 8
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	d = Fn6243(m, p, ap, ao)
	a = m.M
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
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	G = 0
	if d == G {
		k = b
		l = G
		goto b
	}
	bb = m.G12
	if d == bb {
		goto q
	}
	bc = m.G11
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto D
	}
q:
	be = m.G12
	av = base.B2i32(d == be)
E:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if av == 0 {
		g = C
		goto w
	}
	bf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[233])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if az == 0 {
		goto F
	}
	bh = m.T0[az].(func(*base.Module, int32, int32) int32)(m, H, ay)
	a = m.M
	I = bh
G:
	if I == 0 {
		k = b
		l = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = I
	goto k
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if l2 == w {
		k = R
		l = w
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = R
	n = aT
	x = aU
	goto f
u:
	aJ = m.G5
	if l2 == aJ {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+29677)
	a = m.M
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = L + 99464
		aN = m.G35
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, L+5851, e)
		a = m.M
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G37
	if N == aQ {
		goto I
	}
	aR = m.G32
	if N != aR {
		goto J
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	P = 0
K:
	b = i
	n = P
	x = 0
	goto f
J:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		b = q
		n = Q
		x = -1
		goto f
	}
	t = q
	u = 0
	goto l
j:
	k = b
	l = 0
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		v = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	v = ac
	goto c
x:
	W = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		C = g
		goto z
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto e
	}
	aY = m.G27
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn6272(m, X, aZ)
	a = m.M
	if a0 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	B = A
	goto n
y:
	if S <= g {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		B = z
		goto n
	}
	A = z
	V = U
	goto m
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto L
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ai, a4)
	a = m.M
	if a5 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn6251(m, D)
	a = m.M
	if aj != 0 {
		f = aj
		goto o
	}
	goto j
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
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
	p = E
	ao = 3
	ap = e + 4
	j = F
	goto C
D:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		av = au
		goto E
	}
	k = b
	l = d
	goto b
F:
	bi = m.Env.PyObject_GetAttr(m, H, ay)
	a = m.M
	I = bi
	goto G
}
func Fn6370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, e, c, aI, aJ, aK, aL, aM, i, L, aN, aO, aP, N, aQ, aR int32
	var O, P, q, aS, Q, R, w, aT, aU, b, n, x, g, aV, aW, S int32
	var aX, y, T, z, U, A, V, B, W, X, aY, aZ, a0, Y, Z, aa int32
	var ab, ac, ad, C, r, ae, af, ag, a1, D, a2, o, ah, ai, a3, a4 int32
	var a5, aj, f, a6, a7, E, F, ak, al, am, an, p, ao, ap, j, a8 int32
	var a9, ba, d, aq, ar, as, at, G, bb, bc, bd, be, au, av, aw, ax int32
	var bf, ay, H, bg, az, bh, bi, I, s, aA, aB, k, l, t, u, aC int32
	var aD, h, aE, aF, J, bj, aG, v, K int32
	_ = aP
	aH = m.G0
	e = aH - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
k:
	m.G0 = e + 16
	return K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6261(m, l0)
	a = m.M
	K = v
	goto k
a:
	J = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == J {
		v = J
		goto c
	}
	aG = m.G1
	Fn6373(m)
	a = m.M
	Fn6248(m, aG+29050, 113, aG+1761)
	a = m.M
	v = J
	goto c
d:
	if h == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = u
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		h = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto d
b:
	if k == 0 {
		h = l
		goto d
	}
	t = k
	u = l
	goto l
f:
	g = x
w:
	if n != 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G37
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aV != aW {
		goto y
	}
	if S <= g {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aX+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T < 1073741824 {
		A = y
		V = T
		goto m
	}
	B = y
n:
	ad = B
	C = g + 1
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[231])))
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[232])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if o == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G22
	if a6 == a7 {
		goto B
	}
	p = f
	ao = -2147483646
	ap = e + 8
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	d = Fn6243(m, p, ap, ao)
	a = m.M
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
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	G = 0
	if d == G {
		k = b
		l = G
		goto b
	}
	bb = m.G12
	if d == bb {
		goto q
	}
	bc = m.G11
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto D
	}
q:
	be = m.G12
	av = base.B2i32(d == be)
E:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if av == 0 {
		g = C
		goto w
	}
	bf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[234])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if az == 0 {
		goto F
	}
	bh = m.T0[az].(func(*base.Module, int32, int32) int32)(m, H, ay)
	a = m.M
	I = bh
G:
	if I == 0 {
		k = b
		l = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = I
	goto k
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if l2 == w {
		k = R
		l = w
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = R
	n = aT
	x = aU
	goto f
u:
	aJ = m.G5
	if l2 == aJ {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+29677)
	a = m.M
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = L + 99464
		aN = m.G35
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, L+5851, e)
		a = m.M
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G37
	if N == aQ {
		goto I
	}
	aR = m.G32
	if N != aR {
		goto J
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	P = 0
K:
	b = i
	n = P
	x = 0
	goto f
J:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		b = q
		n = Q
		x = -1
		goto f
	}
	t = q
	u = 0
	goto l
j:
	k = b
	l = 0
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		v = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	v = ac
	goto c
x:
	W = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		C = g
		goto z
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto e
	}
	aY = m.G27
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn6272(m, X, aZ)
	a = m.M
	if a0 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	B = A
	goto n
y:
	if S <= g {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		B = z
		goto n
	}
	A = z
	V = U
	goto m
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto L
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ai, a4)
	a = m.M
	if a5 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn6251(m, D)
	a = m.M
	if aj != 0 {
		f = aj
		goto o
	}
	goto j
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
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
	p = E
	ao = 3
	ap = e + 4
	j = F
	goto C
D:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		av = au
		goto E
	}
	k = b
	l = d
	goto b
F:
	bi = m.Env.PyObject_GetAttr(m, H, ay)
	a = m.M
	I = bi
	goto G
}
func Fn6371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, e, c, aI, aJ, aK, aL, aM, i, L, aN, aO, aP, N, aQ, aR int32
	var O, P, q, aS, Q, R, w, aT, aU, b, n, x, g, aV, aW, S int32
	var aX, y, T, z, U, A, V, B, W, X, aY, aZ, a0, Y, Z, aa int32
	var ab, ac, ad, C, r, ae, af, ag, a1, D, a2, o, ah, ai, a3, a4 int32
	var a5, aj, f, a6, a7, E, F, ak, al, am, an, p, ao, ap, j, a8 int32
	var a9, ba, d, aq, ar, as, at, G, bb, bc, bd, be, au, av, aw, ax int32
	var bf, ay, H, bg, az, bh, bi, I, s, aA, aB, k, l, t, u, aC int32
	var aD, h, aE, aF, J, bj, aG, v, K int32
	_ = aP
	aH = m.G0
	e = aH - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
k:
	m.G0 = e + 16
	return K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6261(m, l0)
	a = m.M
	K = v
	goto k
a:
	J = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == J {
		v = J
		goto c
	}
	aG = m.G1
	Fn6373(m)
	a = m.M
	Fn6248(m, aG+29050, 114, aG+1761)
	a = m.M
	v = J
	goto c
d:
	if h == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = u
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		h = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto d
b:
	if k == 0 {
		h = l
		goto d
	}
	t = k
	u = l
	goto l
f:
	g = x
w:
	if n != 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G37
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aV != aW {
		goto y
	}
	if S <= g {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aX+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T < 1073741824 {
		A = y
		V = T
		goto m
	}
	B = y
n:
	ad = B
	C = g + 1
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[231])))
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[232])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if o == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G22
	if a6 == a7 {
		goto B
	}
	p = f
	ao = -2147483646
	ap = e + 8
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	d = Fn6243(m, p, ap, ao)
	a = m.M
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
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	G = 0
	if d == G {
		k = b
		l = G
		goto b
	}
	bb = m.G12
	if d == bb {
		goto q
	}
	bc = m.G11
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto D
	}
q:
	be = m.G12
	av = base.B2i32(d == be)
E:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if av == 0 {
		g = C
		goto w
	}
	bf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[235])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if az == 0 {
		goto F
	}
	bh = m.T0[az].(func(*base.Module, int32, int32) int32)(m, H, ay)
	a = m.M
	I = bh
G:
	if I == 0 {
		k = b
		l = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = I
	goto k
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if l2 == w {
		k = R
		l = w
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = R
	n = aT
	x = aU
	goto f
u:
	aJ = m.G5
	if l2 == aJ {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+29677)
	a = m.M
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = L + 99464
		aN = m.G35
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, L+5851, e)
		a = m.M
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G37
	if N == aQ {
		goto I
	}
	aR = m.G32
	if N != aR {
		goto J
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	P = 0
K:
	b = i
	n = P
	x = 0
	goto f
J:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		b = q
		n = Q
		x = -1
		goto f
	}
	t = q
	u = 0
	goto l
j:
	k = b
	l = 0
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		v = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	v = ac
	goto c
x:
	W = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		C = g
		goto z
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto e
	}
	aY = m.G27
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn6272(m, X, aZ)
	a = m.M
	if a0 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	B = A
	goto n
y:
	if S <= g {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		B = z
		goto n
	}
	A = z
	V = U
	goto m
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto L
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ai, a4)
	a = m.M
	if a5 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn6251(m, D)
	a = m.M
	if aj != 0 {
		f = aj
		goto o
	}
	goto j
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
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
	p = E
	ao = 3
	ap = e + 4
	j = F
	goto C
D:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		av = au
		goto E
	}
	k = b
	l = d
	goto b
F:
	bi = m.Env.PyObject_GetAttr(m, H, ay)
	a = m.M
	I = bi
	goto G
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, e, c, aI, aJ, aK, aL, aM, i, L, aN, aO, aP, N, aQ, aR int32
	var O, P, q, aS, Q, R, w, aT, aU, b, n, x, g, aV, aW, S int32
	var aX, y, T, z, U, A, V, B, W, X, aY, aZ, a0, Y, Z, aa int32
	var ab, ac, ad, C, r, ae, af, ag, a1, D, a2, o, ah, ai, a3, a4 int32
	var a5, aj, f, a6, a7, E, F, ak, al, am, an, p, ao, ap, j, a8 int32
	var a9, ba, d, aq, ar, as, at, G, bb, bc, bd, be, au, av, aw, ax int32
	var bf, ay, H, bg, az, bh, bi, I, s, aA, aB, k, l, t, u, aC int32
	var aD, h, aE, aF, J, bj, aG, v, K int32
	_ = aP
	aH = m.G0
	e = aH - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
k:
	m.G0 = e + 16
	return K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6261(m, l0)
	a = m.M
	K = v
	goto k
a:
	J = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == J {
		v = J
		goto c
	}
	aG = m.G1
	Fn6373(m)
	a = m.M
	Fn6248(m, aG+29050, 115, aG+1761)
	a = m.M
	v = J
	goto c
d:
	if h == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		h = u
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		h = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto d
b:
	if k == 0 {
		h = l
		goto d
	}
	t = k
	u = l
	goto l
f:
	g = x
w:
	if n != 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = m.G37
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aV != aW {
		goto y
	}
	if S <= g {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aX+g<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T < 1073741824 {
		A = y
		V = T
		goto m
	}
	B = y
n:
	ad = B
	C = g + 1
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[231])))
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[232])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if o == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		f = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	f = o
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G22
	if a6 == a7 {
		goto B
	}
	p = f
	ao = -2147483646
	ap = e + 8
	j = 0
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a8
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	d = Fn6243(m, p, ap, ao)
	a = m.M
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
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	G = 0
	if d == G {
		k = b
		l = G
		goto b
	}
	bb = m.G12
	if d == bb {
		goto q
	}
	bc = m.G11
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto D
	}
q:
	be = m.G12
	av = base.B2i32(d == be)
E:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if av == 0 {
		g = C
		goto w
	}
	bf = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[236])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if az == 0 {
		goto F
	}
	bh = m.T0[az].(func(*base.Module, int32, int32) int32)(m, H, ay)
	a = m.M
	I = bh
G:
	if I == 0 {
		k = b
		l = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = I
	goto k
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if l2 == w {
		k = R
		l = w
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = R
	n = aT
	x = aU
	goto f
u:
	aJ = m.G5
	if l2 == aJ {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+29677)
	a = m.M
	goto a
H:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = L + 99464
		aN = m.G35
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, L+5851, e)
		a = m.M
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G37
	if N == aQ {
		goto I
	}
	aR = m.G32
	if N != aR {
		goto J
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	P = 0
K:
	b = i
	n = P
	x = 0
	goto f
J:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		b = q
		n = Q
		x = -1
		goto f
	}
	t = q
	u = 0
	goto l
j:
	k = b
	l = 0
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		v = aa
		goto c
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	v = ac
	goto c
x:
	W = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		C = g
		goto z
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto e
	}
	aY = m.G27
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn6272(m, X, aZ)
	a = m.M
	if a0 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	B = A
	goto n
y:
	if S <= g {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		B = z
		goto n
	}
	A = z
	V = U
	goto m
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto L
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, ai, a4)
	a = m.M
	if a5 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aj = Fn6251(m, D)
	a = m.M
	if aj != 0 {
		f = aj
		goto o
	}
	goto j
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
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
	p = E
	ao = 3
	ap = e + 4
	j = F
	goto C
D:
	au = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= au {
		av = au
		goto E
	}
	k = b
	l = d
	goto b
F:
	bi = m.Env.PyObject_GetAttr(m, H, ay)
	a = m.M
	I = bi
	goto G
}
func Fn7510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, I, at, o, J, u, K, v, L, w, au, av, x, N, y int32
	var O, p, aw, ax, ay, z, az, aA, P, A, B, Q, aB, R, S, C int32
	var f, g, aC, aD, aE, aF, T, D, aG, aH, aI, aJ, U, aK, aL, V int32
	var W, c, X, aM, E, aN, h, Y, Z, aO, aP, aQ, aa, d, ab, ac int32
	var ad, ae, af, aR, aS, i, ag, F, G, ah, H, ai, j, k, aj, ak int32
	var e, q, al, am, l, r, aT, aU, aV, s, an, ao, t, ap, aq, ar int32
	var n int32
	var aW int64
	_, _ = ay, aV
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aW = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto i
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, p+104387, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ar = m.G1
	Fn7346(m, ar+118, 424, ar+1454)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+104387, b+32)
	a = m.M
	goto b
s:
	l = f + 2
	goto a
t:
	l = f + 3
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aI = m.Env.PyObject_GetOptionalAttr(m, aG, aH, b+56)
	a = m.M
	if aI != 0 {
		goto u
	}
	aJ = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < U {
		goto v
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = U + 1
v:
	aL = m.G5
	c = aL
w:
	X = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[239])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[240])))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aM, E, aN)
	a = m.M
	if h == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		d = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
	d = h
k:
	ab = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	if ab == -1 {
		F = c
		G = d
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aR = m.G11
	aS = m.G12
	if ab != 0 {
		goto y
	}
	i = aR
z:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		j = i
		k = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	j = i
	k = D
n:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		e = j
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		e = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = j
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		n = e
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		n = e
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = e
	goto d
o:
	P = (2 - l2) & 3
	if P == 0 {
		C = l2
		goto A
	}
	A = l2
	B = b + 72 + l2<<2
	Q = P
B:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		l = A
		goto a
	}
	R = A + 1
	S = Q + -1
	if S != 0 {
		A = R
		B = B + 4
		Q = S
		goto B
	}
	C = R
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
C:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		l = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto D
	}
	l = f + 1
	goto a
p:
	z = 0
	az = m.G1
	aA = Fn7464(m, l3, J, b+56, z, b+72, l2, o, az+142, z)
	a = m.M
	if aA < z {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	au = m.G1
	av = Fn7464(m, l3, J, b+56, w, b+72, l2, o, au+142, w)
	a = m.M
	if av < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
D:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto t
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto C
	}
	goto e
g:
	Fn7317(m, F)
	a = m.M
	Fn7317(m, G)
	a = m.M
	ah = m.G1
	Fn7346(m, ah+118, 425, ah+1454)
	a = m.M
	H = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == H {
		e = H
		goto h
	}
	j = H
	k = ai
	goto n
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V != 0 {
		c = V
		goto w
	}
	W = 0
	F = W
	G = W
	goto g
x:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto I
	}
	aO = m.G17
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, Z, aP)
	a = m.M
	if aQ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aa = Fn7352(m, E)
	a = m.M
	if aa != 0 {
		d = aa
		goto k
	}
J:
	F = c
	G = 0
	goto g
y:
	i = aS
	goto z
}
func Fn7535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[241])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[242])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[243])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[241])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[241]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[242]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[242])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[244])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[244]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[241]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[242])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[242])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[242]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn7649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[245])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[246])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[247])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[245])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[245]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[246]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[246])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[248])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[248]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[245]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[246])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[246])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[246]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn7746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, at, b, d, t, u, g, v, w, au, r, s, x, y, z, av int32
	var aw, h, A, B, C, D, E, F, G, H, I, J, n, K, o, ax int32
	var ay, az, c, aA, L, aB, N, aC, aD, e, O, f, aE, P, aF, aG int32
	var Q, aH, aI, aJ, aK, R, l, S, T, U, V, W, aL, aM, p, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, j, ah, ai, aj, ak, al, am int32
	var an, q, aN, aO, aP, ao, ap, aq, ar, as, k int32
	var aQ int64
	_, _ = az, aP
	i = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		k = i
		goto b
	}
	t = 1
	if t < l2 {
		goto s
	}
	u = t
t:
	g = m.Env.PyTuple_FromArray(m, l1+4, u+-1)
	a = m.M
	if g != 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		k = i
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		an = i
		goto g
	}
	k = i
b:
	m.G0 = b + 64
	return k
a:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	as = m.G1
	Fn7649(m, as+40205, 132, as+1729)
	a = m.M
	k = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 40245
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104795
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+104387, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = an
	goto b
u:
	au = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	if l2 == 0 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
v:
	y = 1
	if l2 < y {
		goto x
	}
	z = y
y:
	av = m.G1
	aw = Fn7715(m, l3, l1+l2<<2, b+56, d, b+52, z, r, av+40245, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto z
	}
	if 0 < l2 {
		c = h
		goto c
	}
	A = (1 - l2) & 7
	if A == 0 {
		F = l2
		goto A
	}
	B = l2
	C = A
B:
	if h == 0 {
		goto j
	}
	D = B + 1
	E = C + -1
	if E != 0 {
		B = D
		C = E
		goto B
	}
	F = D
A:
	if uint32(l2+6) < 7 {
		c = h
		goto c
	}
	G = F + -1
C:
	if h == 0 {
		goto j
	}
	H = G + 8
	if H != 0 {
		G = H
		goto C
	}
	c = h
c:
	aA = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[250])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if N == 0 {
		goto D
	}
	aC = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	e = aC
E:
	if e != 0 {
		goto F
	}
	O = m.G1
	Fn7649(m, O+40205, 133, O+1729)
	a = m.M
	j = 0
d:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		k = j
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		k = j
		goto b
	}
	an = j
	goto g
s:
	u = l2
	goto t
k:
	if l2 < 1 {
		goto G
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		c = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	c = n
	goto c
x:
	z = l2
	goto y
z:
	if h == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 40245
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104795
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+104387, b)
	a = m.M
	goto a
D:
	aD = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	e = aD
	goto E
F:
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	if P == 0 {
		goto H
	}
	aF = m.G1
	aG = m.Env.Py_EnterRecursiveCall(m, aF+8445)
	a = m.M
	if aG != 0 {
		goto e
	}
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e, g, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Q != 0 {
		l = Q
		goto n
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH != 0 {
		goto e
	}
	aI = m.G1
	aJ = m.G18
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+40250)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ag = m.G1
	Fn7649(m, ag+40205, 133, ag+1729)
	a = m.M
	j = 0
	goto d
n:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto q
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto r
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if p != 0 {
		goto J
	}
	Z = m.G1
	Fn7649(m, Z+40205, 134, Z+1729)
	a = m.M
J:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		j = p
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		j = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = p
	goto d
H:
	R = m.Env.PyObject_Call(m, e, g, f)
	a = m.M
	if R == 0 {
		goto e
	}
	l = R
	goto n
}
func Fn7795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[252])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[253])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[254])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[252])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[252]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[253]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[253])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[255])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[255]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[252]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[253])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[253])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[253]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[256])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[257])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[258])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[256])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[256]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[257]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[257])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[259])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[259]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[256]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[257])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[257])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[257]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn8086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aq, b, D, k, E, r, F, s, G, t, H, ar, as, u, I int32
	var v, J, w, K, l, at, au, av, aw, ax, L, N, x, y, ay, z int32
	var A, d, e, az, aA, aB, aC, O, aD, P, f, g, c, aE, Q, aF int32
	var aG, R, S, aH, T, aI, U, aJ, aK, V, aL, W, aM, X, aN, aO int32
	var aP, aQ, Y, Z, aa, ab, B, ac, h, ad, ae, af, ag, ah, ai, i int32
	var n, aR, aS, aT, o, aj, ak, p, al, am, q, an, ao, ap, j int32
	var aU, aV int64
	_, _ = av, aT
	C = 0
	aq = m.G0
	b = aq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == C {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21106
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ap = m.G1
	Fn7978(m, ap+73787, 53, ap+1015)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, n+104387, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
u:
	i = l2 + y
	goto a
e:
	aD = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[262])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if Q == 0 {
		goto v
	}
	aF = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, g)
	a = m.M
	R = aF
w:
	S = 0
	if S <= R {
		goto x
	}
	B = 54
l:
	ac = m.G1
	Fn7978(m, ac+73787, B, ac+1015)
	a = m.M
	h = S
m:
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
	if f == 0 {
		j = h
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		j = h
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	L = 3
	N = l2 & L
	if N == L {
		A = l2
		goto y
	}
	x = b + 80 + l2<<2
	y = 0
z:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay == 0 {
		goto u
	}
	z = y + 1
	if N^z != 3 {
		x = x + 4
		y = z
		goto z
	}
	A = l2 + z
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + A<<2
	e = A
A:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az == 0 {
		i = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aA != 0 {
		goto B
	}
	i = e + 1
	goto a
p:
	aw = m.G1
	ax = Fn8079(m, l3, E, b+64, b+80, l2, k, aw+77019)
	a = m.M
	if ax < 0 {
		goto b
	}
	goto o
i:
	if l2 != 3 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ar = m.G1
	as = Fn8079(m, l3, E, b+64, b+80, l2, k, ar+77019)
	a = m.M
	if as < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto o
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	aB = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aB == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aC == 0 {
		goto t
	}
	O = e + 4
	if O != 3 {
		d = d + 16
		e = O
		goto A
	}
	goto e
v:
	aG = m.Env.PyObject_SetAttr(m, c, P, g)
	a = m.M
	R = aG
	goto w
x:
	aH = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[263])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aI)+76))
	if U == 0 {
		goto I
	}
	aJ = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, f)
	a = m.M
	V = aJ
J:
	if 0 <= V {
		goto K
	}
	B = 55
	goto l
I:
	aK = m.Env.PyObject_SetAttr(m, c, T, f)
	a = m.M
	V = aK
	goto J
K:
	aL = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[264])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+76))
	if X == 0 {
		goto L
	}
	aN = m.G5
	aO = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, aN)
	a = m.M
	Y = aO
M:
	if 0 <= Y {
		goto N
	}
	B = 56
	goto l
L:
	aP = m.G5
	aQ = m.Env.PyObject_SetAttr(m, c, W, aP)
	a = m.M
	Y = aQ
	goto M
N:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto m
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto m
}
func Fn8134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[265])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[266])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[267])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[265])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[265]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[266]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[266])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[268])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[268]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[265]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[266])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[266])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[266]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn8287(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[269])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[270])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[271])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[269])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[269]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[270]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[270])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[272])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[272]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[269]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[270])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[270])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[270]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn8524(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[273])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[274])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[275])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[273])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[273]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[274]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[274])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[276])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[276]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[273]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[274])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[274])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[274]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn8637(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[277])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[278])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[279])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[277])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[277]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[278]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[278])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[280])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[280]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[277]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[278])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[278])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[278]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn8777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, au, b, c, u, av, l, H, v, I, w, J, x, K, y, L int32
	var aw, ax, z, N, A, O, B, P, C, Q, n, ay, az, aA, aB, aC int32
	var R, S, D, T, E, aD, U, V, F, d, e, aE, aF, aG, aH, W int32
	var X, f, g, h, i, G, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var j, o, aI, aJ, aK, p, ai, aj, q, ak, al, r, am, an, s, ao int32
	var ap, aq, ar, as, k int32
	var at, aL, aM int64
	_, _ = aA, aK
	t = 0
	au = m.G0
	b = au - 112
	m.G0 = b
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == t {
		k = t
		goto c
	}
	u = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aL = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto d
	}
	if l == 0 {
		goto m
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+104387, b)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	as = m.G1
	Fn8637(m, as+71870, 123, as+2181)
	a = m.M
	k = t
c:
	m.G0 = b + 112
	return k
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+104387, b+32)
	a = m.M
	goto d
v:
	j = e + 2
	goto a
w:
	j = e + 3
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = Fn8778(m, l0, f, g, h, i, c)
	a = m.M
	if f == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ag {
		k = G
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		k = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = G
	goto c
r:
	R = 0
	S = (R - l2) & 3
	if S == R {
		F = l2
		goto x
	}
	D = b + 96 + l2<<2
	T = S
	E = l2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		j = E
		goto a
	}
	U = E + 1
	V = T + -1
	if V != 0 {
		D = D + 4
		T = V
		E = U
		goto y
	}
	F = U
x:
	if uint32(l2+-1) < 3 {
		goto b
	}
	d = b + 96 + F<<2
	e = F
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aF != 0 {
		goto A
	}
	j = e + 1
	goto a
s:
	aB = m.G1
	aC = Fn8768(m, l3, H, b+64, c, b+96, l2, l, aB+72120, 1)
	a = m.M
	if aC < 0 {
		goto d
	}
	goto r
m:
	if l2 != 4 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	aw = m.G1
	ax = Fn8768(m, l3, H, b+64, c, b+96, l2, l, aw+72120, 1)
	a = m.M
	if ax < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto r
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto o
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto p
A:
	aG = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aH == 0 {
		goto w
	}
	W = 4
	X = e + W
	if X != W {
		d = d + 16
		e = X
		goto z
	}
	goto b
	goto b
}
func Fn8910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[284])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[285])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[286])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[284])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[284]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[285]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[285])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[287])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[287]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[284]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[285])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[285])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[285]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn9141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[288])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[289])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[290])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[288])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[288]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[289]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[289])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[291])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[291]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[288]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[289])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[289])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[289]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn9234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, aO, q, aP, u, U, aQ, C, v, r, D, E, F, aR, V, W int32
	var G, X, aS, w, Y, e, H, h, Z, d, aa, I, ab, ac, ad, ae int32
	var af, ag, aT, aU, ah, ai, n, o, b, x, aj, ak, al, am, an, ao int32
	var aV, i, y, ap, aq, aW, f, ar, aX, z, J, s, K, L, N, aY int32
	var as, at, t, O, aZ, P, au, av, aw, j, a0, a1, ax, Q, R, a2 int32
	var A, g, S, ay, B, az, T, k, aA, aB, aC, aD, aE, a3, a4, aF int32
	var a5, aG, aH, c, a6, a7, aI, l, a8, aJ, aK, aL, aM, aN int32
	var a9, ba, bb, bc, bd int64
	_, _ = aU, a8
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	if l1 == 0 {
		goto c
	}
	aO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[292])))
	if q == 0 {
		goto c
	}
	aP = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[293])))
	if u < 1 {
		goto i
	}
	U = u + -1
	aQ = *(*int32)(unsafe.Add(a, uint32(q+U<<3)+4))
	if aQ < l1 {
		goto c
	}
	if u == 1 {
		goto i
	}
	C = U
	v = 0
o:
	r = int32(uint32(C-v)>>1) + v
	D = *(*int32)(unsafe.Add(a, uint32(q+r<<3)+4))
	if l1 < D {
		E = v
		F = r
		goto p
	}
	if l1 <= D {
		G = r
		goto q
	}
	E = r + 1
	F = C
p:
	if E < F {
		C = F
		v = E
		goto o
	}
	V = r
	W = D
r:
	G = V + base.B2i32(W < l1)
q:
	if u <= G {
		goto c
	}
	X = q + G<<3
	aS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aS != l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	c = w
a:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[294])))
	aI = 0
	l = m.Env.PyFrame_New(m, p, c, a7, aI)
	a = m.M
	if l == aI {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l1
	a8 = m.Env.PyTraceBack_Here(m, l)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto b
	}
	aN = l
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)+88))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = H
	if e == H {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if d == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
k:
	I = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if I != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		aN = d
		goto t
	}
	goto b
i:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	V = 0
	W = aR
	goto r
d:
	x = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = e
	if x == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aV = m.G1
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[292])))
	if i != 0 {
		goto x
	}
	y = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if y == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[292]))) = y
	*(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[293]))) = 274877906945
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	c = b
	goto a
u:
	ah = 0
	ai = m.Env.PyCode_NewEmpty(m, l2, l0, l1)
	a = m.M
	if ai == ah {
		goto b
	}
	n = H
	o = ah
	b = ai
	goto d
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aT == d {
		n = h
		o = d
		b = I
		goto d
	}
	aU = m.Env.PyException_SetTraceback(m, e, d)
	a = m.M
	n = h
	o = d
	b = I
	goto d
x:
	aW = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[293])))
	if f < 1 {
		goto n
	}
	ar = f + -1
	aX = *(*int32)(unsafe.Add(a, uint32(i+ar<<3)+4))
	if aX < l1 {
		j = f
		goto h
	}
	if f == 1 {
		goto n
	}
	z = 0
	J = ar
y:
	s = int32(uint32(J-z)>>1) + z
	K = *(*int32)(unsafe.Add(a, uint32(i+s<<3)+4))
	if l1 < K {
		L = s
		N = z
		goto z
	}
	if l1 <= K {
		t = s
		goto A
	}
	L = J
	N = s + 1
z:
	if N < L {
		z = N
		J = L
		goto y
	}
	as = K
	at = s
B:
	t = at + base.B2i32(as < l1)
A:
	if f <= t {
		j = t
		goto h
	}
	O = i + t<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aZ != l1 {
		j = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		c = b
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aw
	if aw != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = b
	goto a
h:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[295])))
	if f != a1 {
		A = i
		g = f
		goto D
	}
	ax = f + 64
	Q = m.Env.PyMem_Realloc(m, i, ax<<3)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[295]))) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[292]))) = Q
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[293])))
	A = Q
	g = a2
D:
	if g <= j {
		aF = g
		goto E
	}
	S = (g - j) & 3
	if S == 0 {
		T = g
		goto F
	}
	ay = S
	B = g<<3 + A + -8
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = a9
	az = ay + -1
	if az != 0 {
		ay = az
		B = B + -8
		goto G
	}
	T = g - S
F:
	if 4294967292 < uint32(j-g) {
		goto H
	}
	k = T<<3 + A + -32
	aA = T
I:
	aB = k + 24
	ba = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = ba
	aC = k + 16
	bb = *(*int64)(unsafe.Add(a, uint32(aC)))
	aD = k + 8
	bc = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = bc
	*(*int64)(unsafe.Add(a, uint32(aB))) = bb
	bd = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bd
	aE = aA + -4
	if j < aE {
		k = k + -32
		aA = aE
		goto I
	}
H:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[293])))
	aF = a4
E:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[293]))) = aF + 1
	aG = A + j<<3
	*(*int32)(unsafe.Add(a, uint32(aG))) = b
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l1
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 1
	c = b
	goto a
n:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = aY
	at = 0
	goto B
}
func Fn9402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, j, w, x, C, ap, aq, D, ar, E, as, F, c, G int32
	var at, H, au, I, d, av, e, f, g, h, y, aw, ax, ay, az, k int32
	var aA, aB, aC, l, aD, aE, aF, i, z, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, n, Y, aG, aH, aI, aJ, aK, o, Z int32
	var aa, p, ab, ac, q, ad, ae, r, af, ag, s, ah, ai, t, aj, ak int32
	var u, al, am, an, v int32
	var A, aL, aM, aN, aO int64
	_, _, _, _ = az, aC, aF, aK
	B = 0
	ao = m.G0
	b = ao - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	j = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	if l3 == B {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 68246
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 104795
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+104387, b+16)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if s == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	an = m.G1
	Fn9234(m, an+68227, 432, an+2736)
	a = m.M
	v = 0
j:
	m.G0 = b + 160
	return v
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
c:
	Y = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 68246
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, Y+91793, b+80)
	a = m.M
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z = Fn9403(m, i, e, f, g, c, d, h)
	a = m.M
	if i == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		v = z
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		v = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = z
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 68246
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 104795
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+104387, b+48)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 68246
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, y+91793, b)
	a = m.M
	goto a
m:
	ap = m.G1
	aq = Fn9374(m, l3, l1+l2<<2, b+96, b+128, l2, w, ap+68246)
	a = m.M
	if aq < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if D != 0 {
		c = D
		goto w
	}
	ar = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto x
	}
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
x:
	F = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	c = F
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if G != 0 {
		d = G
		goto y
	}
	at = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < H {
		goto z
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = H + 1
z:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	d = I
y:
	if l2 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if av == 0 {
		goto v
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e != 0 {
		goto B
	}
	n = b + 96 | 4
	goto c
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto m
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		n = b + 96 | 8
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		n = b + 96 | 12
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if h != 0 {
		goto u
	}
	n = b + 112
	goto c
}
func Fn9419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, j, w, x, C, ap, aq, D, ar, E, as, F, c, G int32
	var at, H, au, I, d, av, e, f, g, h, y, aw, ax, ay, az, k int32
	var aA, aB, aC, l, aD, aE, aF, i, z, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, n, Y, aG, aH, aI, aJ, aK, o, Z int32
	var aa, p, ab, ac, q, ad, ae, r, af, ag, s, ah, ai, t, aj, ak int32
	var u, al, am, an, v int32
	var A, aL, aM, aN, aO int64
	_, _, _, _ = az, aC, aF, aK
	B = 0
	ao = m.G0
	b = ao - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	j = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	if l3 == B {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 62723
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 104795
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+104387, b+16)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if s == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	an = m.G1
	Fn9234(m, an+62704, 681, an+2736)
	a = m.M
	v = 0
j:
	m.G0 = b + 160
	return v
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
c:
	Y = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 62723
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, Y+91793, b+80)
	a = m.M
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z = Fn9420(m, i, e, f, g, c, d, h)
	a = m.M
	if i == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		v = z
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		v = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = z
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 62723
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 104795
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+104387, b+48)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 62723
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, y+91793, b)
	a = m.M
	goto a
m:
	ap = m.G1
	aq = Fn9374(m, l3, l1+l2<<2, b+96, b+128, l2, w, ap+62723)
	a = m.M
	if aq < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if D != 0 {
		c = D
		goto w
	}
	ar = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto x
	}
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
x:
	F = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	c = F
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if G != 0 {
		d = G
		goto y
	}
	at = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < H {
		goto z
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = H + 1
z:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	d = I
y:
	if l2 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if av == 0 {
		goto v
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e != 0 {
		goto B
	}
	n = b + 96 | 4
	goto c
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto m
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		n = b + 96 | 8
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		n = b + 96 | 12
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if h != 0 {
		goto u
	}
	n = b + 112
	goto c
}
func Fn9423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, j, w, x, C, ap, aq, D, ar, E, as, F, c, G int32
	var at, H, au, I, d, av, e, f, g, h, y, aw, ax, ay, az, k int32
	var aA, aB, aC, l, aD, aE, aF, i, z, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, n, Y, aG, aH, aI, aJ, aK, o, Z int32
	var aa, p, ab, ac, q, ad, ae, r, af, ag, s, ah, ai, t, aj, ak int32
	var u, al, am, an, v int32
	var A, aL, aM, aN, aO int64
	_, _, _, _ = az, aC, aF, aK
	B = 0
	ao = m.G0
	b = ao - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	j = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	if l3 == B {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 64224
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 104795
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+104387, b+16)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if q == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if s == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	an = m.G1
	Fn9234(m, an+64205, 826, an+2736)
	a = m.M
	v = 0
j:
	m.G0 = b + 160
	return v
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
c:
	Y = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 64224
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, Y+91793, b+80)
	a = m.M
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z = Fn9424(m, i, e, f, g, c, d, h)
	a = m.M
	if i == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		v = z
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		v = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = z
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 64224
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 104795
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+104387, b+48)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 64224
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, y+91793, b)
	a = m.M
	goto a
m:
	ap = m.G1
	aq = Fn9374(m, l3, l1+l2<<2, b+96, b+128, l2, w, ap+64224)
	a = m.M
	if aq < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if D != 0 {
		c = D
		goto w
	}
	ar = m.G11
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto x
	}
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
x:
	F = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	c = F
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if G != 0 {
		d = G
		goto y
	}
	at = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < H {
		goto z
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = H + 1
z:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	d = I
y:
	if l2 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if av == 0 {
		goto v
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e != 0 {
		goto B
	}
	n = b + 96 | 4
	goto c
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto m
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		n = b + 96 | 8
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		n = b + 96 | 12
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if h != 0 {
		goto u
	}
	n = b + 112
	goto c
}
