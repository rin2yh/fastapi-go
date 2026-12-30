//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p101"
	"unsafe"
)

func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, J, aJ, p, K, z, L, A, N, aK, aL, B, O, C, P int32
	var q, aM, aN, aO, aP, aQ, Q, D, E, R, aR, S, T, F, g, h int32
	var aS, aT, aU, aV, U, G, d, V, aW, W, aX, X, aY, aZ, c, Y int32
	var H, a0, Z, aa, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, r int32
	var bc, s, I, ab, e, bd, be, i, ac, ad, ae, bf, f, af, bg, bh int32
	var t, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, j, k, as int32
	var at, au, av, aw, ax, ay, l, u, az, aA, v, aB, aC, n, w, bi int32
	var bj, bk, x, aD, aE, y, aF, aG, aH, o int32
	var bl int64
	_, _ = aO, bk
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+88888, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aH = m.G1
	Fn363(m, aH+81523, 772, aH+1587)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 18628
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, w+88888, b+32)
	a = m.M
	goto b
B:
	n = g + 2
	goto a
C:
	n = g + 3
	goto a
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
D:
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto E
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, G, W)
	a = m.M
	c = aY
F:
	if c != 0 {
		goto G
	}
	Y = 0
	j = Y
	k = Y
m:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if k == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if j == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ay = m.G1
	Fn363(m, ay+81523, 774, ay+1587)
	a = m.M
	l = 0
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = l
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		o = l
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		o = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = l
	goto d
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 56 + l2<<2
	R = Q
I:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR == 0 {
		n = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto I
	}
	F = S
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = F
	h = b + 56 + F<<2
J:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 0 {
		n = g
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aT != 0 {
		goto K
	}
	n = g + 1
	goto a
y:
	aP = m.G1
	aQ = Fn574(m, l3, K, b+64, b+56, l2, p, aP+81547)
	a = m.M
	if aQ < 0 {
		goto b
	}
	goto p
k:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aK = m.G1
	aL = Fn574(m, l3, K, b+64, b+56, l2, p, aK+81547)
	a = m.M
	if aL < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
K:
	aU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aU == 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aV == 0 {
		goto C
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto J
	}
	goto e
E:
	aZ = m.Env.PyObject_GetAttr(m, G, W)
	a = m.M
	c = aZ
	goto F
G:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G10
	if H != a0 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z <= 1073741823 {
		goto Q
	}
	e = c
j:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	i = m.Env.PyUnicode_Concat(m, be, e)
	a = m.M
	if i != 0 {
		goto R
	}
	j = e
	k = 0
	goto m
q:
	j = 0
	k = ar
	goto m
r:
	if 1073741823 < I {
		e = s
		goto j
	}
	ab = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		e = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = s
	goto j
P:
	a1 = m.G26
	if H != a1 {
		goto S
	}
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = a4
s:
	if r == 0 {
		ar = c
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r
	I = bc
	goto r
Q:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	s = c
	I = aa
	goto r
S:
	a5 = m.G27
	if H == a5 {
		a6 = m.G27
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		r = a8
		goto s
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	bb = m.Env.PyObject_Format(m, c, ba)
	a = m.M
	r = bb
	goto s
R:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ae = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	f = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[6])))
	if f == 0 {
		ar = i
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
T:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[7])))
	t = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), f)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if t == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto x
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		l = ao
		goto o
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	l = aq
	goto o
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, E, aF, q, F, w, G, x, H, aG, aH, y, I, z, J int32
	var r, aI, aJ, aK, aL, aM, K, A, B, L, aN, N, O, C, h, i int32
	var aO, aP, aQ, aR, P, c, d, Q, R, S, aS, aT, aU, aV, aW, aX int32
	var aY, e, aZ, T, a0, U, a1, a2, V, W, X, Y, Z, aa, a3, a4 int32
	var a5, a6, a7, a8, a9, f, ba, ab, bb, ac, bc, bd, ad, ae, af, ag int32
	var be, bf, g, ah, ai, bg, aj, bh, ak, bi, bj, al, am, an, ao, ap int32
	var aq, l, n, ar, as, o, at, au, D, j, av, aw, k, ax, ay, p int32
	var s, bk, bl, bm, t, az, aA, u, aB, aC, aD, v int32
	var bn int64
	_, _, _, _ = aK, aW, a7, bm
	aE = m.G0
	b = aE - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	E = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	bn = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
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
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 18628
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+88888, b+32)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	aD = m.G1
	Fn363(m, aD+65668, 998, aD+1587)
	a = m.M
	v = 0
g:
	m.G0 = b + 112
	return v
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 18628
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, s+88888, b+64)
	a = m.M
	goto b
u:
	p = h + 2
	goto a
v:
	p = h + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	if R == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S != 0 {
		goto x
	}
w:
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = m.G1
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, aT+52105, b)
	a = m.M
y:
	au = m.G1
	Fn363(m, au+65668, 999, au+1587)
	a = m.M
	D = 0
	if c == D {
		k = D
		goto h
	}
	j = D
i:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		k = j
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		k = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
h:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		v = k
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		v = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = k
	goto g
l:
	K = (2 - l2) & 3
	if K == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 104 + l2<<2
	L = K
A:
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if aN == 0 {
		p = A
		goto a
	}
	N = A + 1
	O = L + -1
	if O != 0 {
		A = N
		B = B + 4
		L = O
		goto A
	}
	C = N
z:
	if uint32(l2+1) < 3 {
		goto d
	}
	h = C
	i = b + 104 + C<<2
B:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if aO == 0 {
		p = h
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aP != 0 {
		goto C
	}
	p = h + 1
	goto a
r:
	aL = m.G1
	aM = Fn574(m, l3, F, b+88, b+104, l2, q, aL+68419)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto l
j:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aG = m.G1
	aH = Fn574(m, l3, F, b+88, b+104, l2, q, aG+68419)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto l
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto k
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aR == 0 {
		goto v
	}
	P = h + 4
	if P != 2 {
		h = P
		i = i + 16
		goto B
	}
	goto d
x:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[10])))
	e = m.T0[S].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	if e == 0 {
		goto y
	}
	aZ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[11])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if U == 0 {
		goto H
	}
	a1 = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, e)
	a = m.M
	V = a1
I:
	if 0 <= V {
		goto J
	}
	l = e
	n = 999
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		o = n
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		o = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
e:
	at = m.G1
	Fn363(m, at+65668, o, at+1587)
	a = m.M
	j = 0
	goto i
H:
	a2 = m.Env.PyObject_SetAttr(m, c, T, e)
	a = m.M
	V = a2
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	if Z == 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa != 0 {
		goto L
	}
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = m.G1
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+52105, b+16)
	a = m.M
M:
	o = 1000
	goto e
L:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[12])))
	f = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	if f == 0 {
		goto M
	}
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[13])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if ac == 0 {
		goto N
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, f)
	a = m.M
	ad = bc
O:
	if 0 <= ad {
		goto P
	}
	l = f
	n = 1000
	goto m
N:
	bd = m.Env.PyObject_SetAttr(m, c, ab, f)
	a = m.M
	ad = bd
	goto O
P:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bf, b+88, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if g == 0 {
		o = 1001
		goto e
	}
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+76))
	if ak == 0 {
		goto R
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, g)
	a = m.M
	al = bi
S:
	if 0 <= al {
		goto T
	}
	l = g
	n = 1001
	goto m
R:
	bj = m.Env.PyObject_SetAttr(m, c, aj, g)
	a = m.M
	al = bj
	goto S
T:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto i
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto i
}
func Fn1919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, K, aJ, z, A, L, B, aK, aL, N, aM, q, O, C, aN int32
	var r, aO, aP, aQ, s, P, Q, D, R, aR, t, S, c, aS, T, aT int32
	var l, aU, aV, u, aW, aX, aY, v, U, V, W, E, aZ, a0, a1, a2 int32
	var X, f, a3, a4, a5, a6, a7, F, Y, Z, aa, a8, ab, a9, ac, ba int32
	var ad, bb, bc, d, ae, bd, G, be, n, af, ag, bf, bg, bh, ah, g int32
	var bi, bj, H, I, ai, aj, ak, al, h, e, am, an, ao, bk, k, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, J, az, aA, i, j, aB, w int32
	var o, aC, aD, x, aE, aF, y, aG, aH, p int32
	var bl int64
	_, _ = aQ, aY
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 60502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 89434
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+88888, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	W = m.G1
	Fn1783(m, W+60476, 436, W+2303)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
o:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		p = o
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		p = o
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = o
	goto c
a:
	aB = m.G1
	Fn1783(m, aB+60476, j, aB+2303)
	a = m.M
	w = i
	o = 0
	goto o
d:
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	G = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[20])))
	be = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bd, G, be)
	a = m.M
	if n == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		g = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	g = n
q:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bj = m.G28
	if bi == bj {
		goto B
	}
	h = g
	e = 0
	am = b + 64 | 4
	an = -2147483648
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	ao = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	k = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[22])))
	if k == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
E:
	aq = m.Env.PyObject_Vectorcall(m, h, am, an, k)
	a = m.M
	if e == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if aq != 0 {
		w = d
		o = aq
		goto o
	}
	i = d
	j = 447
	goto a
e:
	a8 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ab {
		goto F
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab + 1
F:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = m.G5
	if 1073741823 < ac {
		d = ba
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	bb = m.G5
	if ad != 0 {
		d = bb
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bc = m.G5
	d = bc
	goto d
t:
	if aa != 0 {
		goto e
	}
	d = c
	goto d
f:
	X = 444
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f != 0 {
		goto G
	}
	i = c
	j = X
	goto a
H:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G27
	if E == aZ {
		goto f
	}
	a0 = m.G26
	if E != a0 {
		goto I
	}
	if c == l {
		goto e
	}
	goto f
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
J:
	aT = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[18])))
	aU = m.G5
	if l != aU {
		goto H
	}
	aV = m.G5
	if c != aV {
		goto f
	}
	goto e
m:
	if l2 != 1 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aR = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[18])))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto k
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	B = 0
	aK = m.G1
	aL = Fn1888(m, l3, l1+l2<<2, b+64, B, b+56, l2, z, aK+60502, B)
	a = m.M
	if aL < B {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N != 0 {
		C = N
		goto M
	}
	aM = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[18])))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	C = q
M:
	if l2 != 0 {
		c = C
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN != 0 {
		c = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 60502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, r+88888, b+32)
	a = m.M
	goto g
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	goto n
I:
	a1 = m.G10
	if E != a1 {
		goto f
	}
	if c == l {
		goto e
	}
	a2 = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	aa = base.B2i32(a2 != 0)
	goto t
G:
	a3 = m.G11
	if f == a3 {
		goto u
	}
	a4 = m.G12
	if f == a4 {
		goto u
	}
	a5 = m.G5
	if f != a5 {
		goto P
	}
u:
	a6 = m.G11
	F = base.B2i32(f == a6)
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto v
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if 0 <= F {
		aa = F
		goto t
	}
	i = c
	j = X
	goto a
P:
	a7 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	F = a7
	goto Q
A:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto w
	}
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh != 0 {
		goto R
	}
	i = d
	j = 447
	goto a
w:
	ah = Fn1799(m, G)
	a = m.M
	if ah != 0 {
		g = ah
		goto q
	}
	i = d
	j = 447
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
B:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
S:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
T:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	h = H
	e = I
	am = b + 64
	an = 1
	goto C
D:
	if e == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	J = 447
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		i = d
		j = J
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		i = d
		j = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = d
	j = J
	goto a
}
func Fn1938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, w, aP, x, y, K, z, aQ, aR, L, aS, N, aT, O, A int32
	var P, aU, Q, aV, R, B, S, aW, T, aX, U, C, aY, k, aZ, a0 int32
	var a1, l, V, W, D, X, a2, g, a3, Y, a4, Z, a5, n, E, F int32
	var G, aa, a6, a7, H, a8, h, ab, o, a9, ba, bb, p, ac, ad, q int32
	var ae, af, r, ag, ah, ai, aj, bc, bd, be, ak, d, bf, bg, I, J int32
	var al, am, an, ao, c, e, ap, aq, ar, bh, f, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, i, s, aF, aG, t, aH, aI, u int32
	var aJ, aK, v, aL, aM, j int32
	var aN, bi, bj int64
	_, _ = a1, bb
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	w = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	bi = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 61389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+88888, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn1783(m, ai+61363, 1364, ai+2303)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		j = i
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		j = i
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = i
	goto c
a:
	aE = m.G1
	Fn1783(m, aE+61363, 1388, aE+2303)
	a = m.M
	i = 0
	goto q
k:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G28
	if bf == bg {
		goto x
	}
	c = 0
	e = d
	ap = b + 80 | 4
	aq = -2147483648
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	ar = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	f = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	if f == 0 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
A:
	at = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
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
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if at == 0 {
		goto a
	}
	i = at
	goto q
B:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto C
	}
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, aj, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	ak = Fn1799(m, H)
	a = m.M
	if ak == 0 {
		goto a
	}
	d = ak
	goto k
m:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19])))
	H = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if h == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		d = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	d = h
	goto k
o:
	if l2 != 1 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	a2 = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	if g < 1073741824 {
		goto E
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
F:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
t:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	E = n
	F = n
	G = n
	goto m
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
p:
	z = 0
	aQ = m.G1
	aR = Fn1888(m, l3, l1+l2<<2, b+80, z, b+64, l2, x, aQ+61389, z)
	a = m.M
	if aR < z {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L != 0 {
		A = L
		goto G
	}
	aS = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < N {
		goto H
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = N + 1
H:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	A = O
G:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		B = P
		goto I
	}
	aU = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Q {
		goto J
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q + 1
J:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	B = R
I:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S != 0 {
		C = S
		goto K
	}
	aW = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < T {
		goto L
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = T + 1
L:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	C = U
K:
	if l2 != 0 {
		E = A
		F = C
		G = B
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aY != 0 {
		E = A
		F = C
		G = B
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 61389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, k+88888, b+32)
	a = m.M
	goto d
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	goto p
N:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if 1073741821 < g {
		goto t
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = g + 3
	goto t
E:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	if g != 1073741823 {
		goto N
	}
	goto F
x:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
O:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = am + 1
P:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	c = J
	e = I
	ap = b + 80
	aq = 1
	goto y
z:
	if c == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, w, aP, x, y, K, z, aQ, aR, L, aS, N, aT, O, A int32
	var P, aU, Q, aV, R, B, S, aW, T, aX, U, C, aY, k, aZ, a0 int32
	var a1, l, V, W, D, X, a2, g, a3, Y, a4, Z, a5, n, E, F int32
	var G, aa, a6, a7, H, a8, h, ab, o, a9, ba, bb, p, ac, ad, q int32
	var ae, af, r, ag, ah, ai, aj, bc, bd, be, ak, d, bf, bg, I, J int32
	var al, am, an, ao, c, e, ap, aq, ar, bh, f, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, i, s, aF, aG, t, aH, aI, u int32
	var aJ, aK, v, aL, aM, j int32
	var aN, bi, bj int64
	_, _ = a1, bb
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	w = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	bi = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	if l3 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 61062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 89434
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+88888, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ai = m.G1
	Fn1783(m, ai+61036, 3317, ai+2303)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		j = i
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		j = i
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = i
	goto c
a:
	aE = m.G1
	Fn1783(m, aE+61036, 3348, aE+2303)
	a = m.M
	i = 0
	goto q
k:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G28
	if bf == bg {
		goto x
	}
	c = 0
	e = d
	ap = b + 80 | 4
	aq = -2147483648
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	ar = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	f = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	if f == 0 {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
A:
	at = m.Env.PyObject_Vectorcall(m, e, ap, aq, f)
	a = m.M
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
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if at == 0 {
		goto a
	}
	i = at
	goto q
B:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto C
	}
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, aj, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	ak = Fn1799(m, H)
	a = m.M
	if ak == 0 {
		goto a
	}
	d = ak
	goto k
m:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19])))
	H = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if h == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		d = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	d = h
	goto k
o:
	if l2 != 1 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	a2 = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	if g < 1073741824 {
		goto E
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
F:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
t:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	E = n
	F = n
	G = n
	goto m
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
p:
	z = 0
	aQ = m.G1
	aR = Fn1888(m, l3, l1+l2<<2, b+80, z, b+64, l2, x, aQ+61062, z)
	a = m.M
	if aR < z {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L != 0 {
		A = L
		goto G
	}
	aS = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < N {
		goto H
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = N + 1
H:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	A = O
G:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		B = P
		goto I
	}
	aU = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Q {
		goto J
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q + 1
J:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	B = R
I:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S != 0 {
		C = S
		goto K
	}
	aW = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < T {
		goto L
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = T + 1
L:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	C = U
K:
	if l2 != 0 {
		E = A
		F = C
		G = B
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aY != 0 {
		E = A
		F = C
		G = B
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 61062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 89434
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, k+88888, b+32)
	a = m.M
	goto d
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	goto p
N:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if 1073741821 < g {
		goto t
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = g + 3
	goto t
E:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	if g != 1073741823 {
		goto N
	}
	goto F
x:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
O:
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = am + 1
P:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	c = J
	e = I
	ap = b + 80
	aq = 1
	goto y
z:
	if c == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, z, aO, A, B, L, C, N, D, aP, aQ, O, aR, P, aS int32
	var Q, j, R, aT, S, aU, T, k, aV, E, aW, F, U, G, V, aX int32
	var l, aY, W, aZ, H, n, a0, a1, a2, o, p, X, a3, a4, a5, I int32
	var a6, g, Y, Z, a7, a8, a9, aa, d, ba, bb, J, K, ab, ac, ad int32
	var ae, e, c, af, ag, bc, f, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, h, q, au, av, r, aw, ax, s, ay, az, t, aA int32
	var aB, aC, u, bd, be, bf, v, aD, aE, w, aF, aG, x, aH, aI, y int32
	var aJ, aK, aL, i int32
	var aM, bg, bh int64
	_, _ = a2, bf
	aN = m.G0
	b = aN - 112
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	z = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	if l3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 27104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+88888, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aL = m.G1
	Fn1783(m, aL+27078, 4155, aL+2303)
	a = m.M
	i = 0
c:
	m.G0 = b + 112
	return i
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 27104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+88888, b+32)
	a = m.M
	goto e
d:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[20])))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, a5, I, a6)
	a = m.M
	if g == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		d = g
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	d = g
r:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G28
	if ba == bb {
		goto z
	}
	e = d
	c = 0
	af = b + 80 | 4
	ag = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bc = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[36])))
	if f == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
C:
	ai = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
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
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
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
	if ai == 0 {
		goto a
	}
	h = ai
D:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		i = h
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		i = h
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto c
n:
	if l2 != 2 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aX = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	if l < 1073741824 {
		goto G
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
u:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	o = H
	p = H
	goto d
o:
	D = 0
	aP = m.G1
	aQ = Fn1888(m, l3, l1+l2<<2, b+80, D, b+64, l2, A, aP+27104, D)
	a = m.M
	if aQ < D {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		j = O
		goto H
	}
	aR = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < P {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	j = Q
H:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		k = R
		goto J
	}
	aT = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < S {
		goto K
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = S + 1
K:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	k = T
J:
	if 1 < uint32(l2) {
		o = j
		p = k
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aV == 0 {
		aC = l2
		goto q
	}
	E = l2 + 1
	if E == 2 {
		o = j
		p = k
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+64+E<<2)))
	if aW == 0 {
		aC = E
		goto q
	}
	o = j
	p = k
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto o
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto p
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if l == 1073741823 {
		goto u
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l + 2
	goto u
a:
	at = m.G1
	Fn1783(m, at+27078, 4182, at+2303)
	a = m.M
	h = 0
	goto D
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, Z, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn1799(m, I)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto r
z:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	e = J
	c = K
	af = b + 80
	ag = 1
	goto A
B:
	if c == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, z, aO, A, B, L, C, N, D, aP, aQ, O, aR, P, aS int32
	var Q, j, R, aT, S, aU, T, k, aV, E, aW, F, U, G, V, aX int32
	var l, aY, W, aZ, H, n, a0, a1, a2, o, p, X, a3, a4, a5, I int32
	var a6, g, Y, Z, a7, a8, a9, aa, d, ba, bb, J, K, ab, ac, ad int32
	var ae, e, c, af, ag, bc, f, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, h, q, au, av, r, aw, ax, s, ay, az, t, aA int32
	var aB, aC, u, bd, be, bf, v, aD, aE, w, aF, aG, x, aH, aI, y int32
	var aJ, aK, aL, i int32
	var aM, bg, bh int64
	_, _ = a2, bf
	aN = m.G0
	b = aN - 112
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	z = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	if l3 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 27150
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, n+88888, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aL = m.G1
	Fn1783(m, aL+27124, 4271, aL+2303)
	a = m.M
	i = 0
c:
	m.G0 = b + 112
	return i
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 27150
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+88888, b+32)
	a = m.M
	goto e
d:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	I = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[20])))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, a5, I, a6)
	a = m.M
	if g == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		d = g
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	d = g
r:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G28
	if ba == bb {
		goto z
	}
	e = d
	c = 0
	af = b + 80 | 4
	ag = -2147483648
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bc = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[36])))
	if f == 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
C:
	ai = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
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
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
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
	if ai == 0 {
		goto a
	}
	h = ai
D:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		i = h
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		i = h
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto c
n:
	if l2 != 2 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aX = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	if l < 1073741824 {
		goto G
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
u:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	o = H
	p = H
	goto d
o:
	D = 0
	aP = m.G1
	aQ = Fn1888(m, l3, l1+l2<<2, b+80, D, b+64, l2, A, aP+27150, D)
	a = m.M
	if aQ < D {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		j = O
		goto H
	}
	aR = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < P {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = P + 1
I:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	j = Q
H:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		k = R
		goto J
	}
	aT = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < S {
		goto K
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = S + 1
K:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	k = T
J:
	if 1 < uint32(l2) {
		o = j
		p = k
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aV == 0 {
		aC = l2
		goto q
	}
	E = l2 + 1
	if E == 2 {
		o = j
		p = k
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+64+E<<2)))
	if aW == 0 {
		aC = E
		goto q
	}
	o = j
	p = k
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto o
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto p
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if l == 1073741823 {
		goto u
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l + 2
	goto u
a:
	at = m.G1
	Fn1783(m, at+27124, 4306, at+2303)
	a = m.M
	h = 0
	goto D
y:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto N
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, Z, a8)
	a = m.M
	if a9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aa = Fn1799(m, I)
	a = m.M
	if aa == 0 {
		goto a
	}
	d = aa
	goto r
z:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
P:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	e = J
	c = K
	af = b + 80
	ag = 1
	goto A
B:
	if c == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aK, b, c, J, aL, p, K, y, L, z, N, aM, aN, A, O int32
	var B, P, q, aO, aP, aQ, aR, aS, Q, C, D, R, aT, S, T, E int32
	var f, g, aU, aV, aW, aX, U, V, aY, aZ, a0, F, a1, k, W, X int32
	var a2, a3, a4, Y, d, e, Z, aa, a5, a6, a7, G, a8, a9, ba, bb int32
	var bc, bd, ab, ac, be, bf, H, I, ad, ae, af, ag, ah, l, h, ai int32
	var aj, ak, al, am, an, ao, ap, i, j, aq, ar, as, at, au, av, aw int32
	var r, s, ax, ay, t, az, aA, aB, aC, n, u, bg, bh, bi, v, aD int32
	var aE, w, aF, aG, aH, aI, aJ, o int32
	var bj int64
	_, _ = aQ, bi
	x = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == x {
		o = x
		goto c
	}
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto l
	}
	K = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 32654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+88888, b)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aJ = m.G1
	Fn1783(m, aJ+32628, 5063, aJ+2303)
	a = m.M
	o = x
c:
	m.G0 = b + 80
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 32654
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+88888, b+32)
	a = m.M
	goto d
z:
	n = f + 2
	goto b
A:
	n = f + 3
	goto b
f:
	V = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a0, F, a1)
	a = m.M
	if k == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	d = k
o:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto C
	}
	Z = 0
	i = Z
	j = Z
p:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if j == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	aw = m.G1
	Fn1783(m, aw+32628, 5065, aw+2303)
	a = m.M
	r = 0
D:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aB {
		o = r
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		o = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = r
	goto c
r:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto E
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
F:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto F
	}
	E = S
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
G:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU == 0 {
		n = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aV != 0 {
		goto H
	}
	n = f + 1
	goto b
w:
	aR = m.G1
	aS = Fn1888(m, l3, K, b+56, c, b+72, l2, p, aR+32654, 1)
	a = m.M
	if aS < 0 {
		goto d
	}
	goto r
l:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aM = m.G1
	aN = Fn1888(m, l3, K, b+56, c, b+72, l2, p, aM+32654, 1)
	a = m.M
	if aN < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto m
H:
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aW == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aX == 0 {
		goto A
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto G
	}
	goto f
B:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto M
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, X, a3)
	a = m.M
	if a4 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Y = Fn1799(m, F)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto o
C:
	aa = 0
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[40])))
	a7 = m.Env.PyDict_SetItem(m, e, a6, aY)
	a = m.M
	if !(aa <= a7) {
		i = e
		j = aa
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+84))
	a9 = m.G22
	if G == a9 {
		goto s
	}
	if a8&536870912 != 0 {
		goto s
	}
	ba = m.G22
	bb = m.Env.PyType_IsSubtype(m, G, ba)
	a = m.M
	if bb == 0 {
		goto N
	}
s:
	bc = Fn2016(m, e, c)
	a = m.M
	ab = bc
O:
	ac = 0
	if ac <= ab {
		goto P
	}
	i = ac
	j = e
	goto p
N:
	bd = Fn2017(m, e, c)
	a = m.M
	ab = bd
	goto O
P:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G28
	if be == bf {
		goto Q
	}
	ah = b + 60
	l = d
	h = 0
	ai = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = m.Env.PyObject_VectorcallDict(m, l, ah, ai, e)
	a = m.M
	if h == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if aj != 0 {
		r = aj
		goto D
	}
	goto a
Q:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ah = b + 56
	l = H
	h = I
	ai = 2
	goto R
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, G, aJ, s, H, y, I, z, J, aK, aL, A, K, B, L int32
	var t, aM, aN, aO, aP, aQ, N, C, D, O, aR, P, Q, E, i, j int32
	var aS, aT, aU, aV, R, aW, S, k, c, aX, T, aY, aZ, f, g, U int32
	var V, l, h, n, W, X, Y, Z, aa, ab, ac, ad, a0, ae, a1, af int32
	var a2, a3, ag, u, ah, a4, a5, a6, ai, a7, aj, a8, a9, o, ak, al int32
	var am, ba, bb, bc, an, bd, ao, be, ap, bf, bg, e, aq, ar, bh, bi int32
	var as, at, F, au, av, aw, ax, d, ay, p, az, aA, aB, aC, q, v int32
	var bj, bk, bl, w, aD, aE, x, aF, aG, aH, r int32
	var bm int64
	_, _ = aO, bl
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bm = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto i
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto j
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 18628
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+88888, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aH = m.G1
	Fn2215(m, aH+42950, 2117, aH+741)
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
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, v+88888, b+32)
	a = m.M
	goto c
w:
	q = i + 2
	goto b
x:
	q = i + 3
	goto b
f:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[43])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto y
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	f = aY
z:
	g = 2127
	if f == 0 {
		d = g
		goto a
	}
	U = 0
	V = m.Env.PyObject_Size(m, k)
	a = m.M
	if V == -1 {
		n = U
		goto k
	}
	l = m.Env.PyLong_FromSsize_t(m, V)
	a = m.M
	if l == 0 {
		n = U
		goto k
	}
	h = Fn2413(m, f, l, 1)
	a = m.M
	if h != 0 {
		goto A
	}
	n = l
k:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if n == 0 {
		d = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		d = g
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = g
a:
	ay = m.G1
	Fn2215(m, ay+42950, d, ay+741)
	a = m.M
	p = 0
B:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if k == 0 {
		r = p
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		r = p
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = p
	goto e
n:
	N = (2 - l2) & 3
	if N == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 72 + l2<<2
	O = N
D:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR == 0 {
		q = C
		goto b
	}
	P = C + 1
	Q = O + -1
	if Q != 0 {
		C = P
		D = D + 4
		O = Q
		goto D
	}
	E = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 72 + E<<2
E:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if aS == 0 {
		q = i
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aT != 0 {
		goto F
	}
	q = i + 1
	goto b
t:
	aP = m.G1
	aQ = Fn2322(m, l3, H, b+56, b+72, l2, s, aP+43508)
	a = m.M
	if aQ < 0 {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aK = m.G1
	aL = Fn2322(m, l3, H, b+56, b+72, l2, s, aK+43508)
	a = m.M
	if aL < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
F:
	aU = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aU == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aV == 0 {
		goto x
	}
	R = i + 4
	if R != 2 {
		i = R
		j = j + 16
		goto E
	}
	goto f
y:
	aZ = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	f = aZ
	goto z
A:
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
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	a0 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if af == 0 {
		goto K
	}
	a2 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, h)
	a = m.M
	ag = a2
L:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if ag < 0 {
		goto M
	}
	if 1073741823 < u {
		goto q
	}
	ah = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[44])))
	if a5 == 0 {
		goto r
	}
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[45])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if aj == 0 {
		goto N
	}
	a8 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = a8
O:
	ak = 2129
	if o == 0 {
		d = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	ba = m.G5
	if o != ba {
		goto r
	}
	bb = m.G50
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	an = 0
	Fn2252(m, bc, an, an)
	a = m.M
	d = ak
	goto a
K:
	a3 = m.Env.PyObject_SetAttr(m, c, ae, h)
	a = m.M
	ag = a3
	goto L
M:
	if 1073741823 < u {
		d = g
		goto a
	}
	ax = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = g
	goto a
r:
	bd = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[45])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ap == 0 {
		goto P
	}
	bf = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = bf
Q:
	aq = 2130
	if e == 0 {
		d = aq
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	as = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto h
	}
	F = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		av = F
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto h
	}
	av = au
S:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if as == 0 {
		d = aq
		goto a
	}
	p = as
	goto B
N:
	a9 = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = a9
	goto O
P:
	bg = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = bg
	goto Q
}
func Fn3241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aG, b, G, w, x, H, y, I, z, J, aH, aI, K, aJ, L int32
	var aK, N, l, aL, A, aM, n, O, B, C, P, D, Q, aN, R, aO int32
	var S, i, aP, T, U, aQ, aR, aS, g, aT, V, j, f, aU, W, aV int32
	var aW, c, X, aX, aY, k, Y, E, Z, aa, ab, aZ, ac, a0, ad, a1 int32
	var a2, e, a3, ae, a4, af, a5, a6, d, o, ag, ah, a7, a8, ai, aj int32
	var F, ak, al, am, an, ao, p, ap, aq, ar, h, as, at, au, av, aw int32
	var ax, ay, q, a9, ba, bb, r, az, aA, s, aB, aC, t, aD, aE, aF int32
	var u int32
	var bc, bd int64
	_, _, _ = aP, aS, bb
	v = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == v {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8899
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 18628
	aP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	T = i + 4318
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 2 {
		goto y
	}
	U = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, i+88888, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aF = m.G1
	Fn3185(m, aF+8831, 69, aF+1049)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 8899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 18628
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, q+88888, b+32)
	a = m.M
	goto d
a:
	aT = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[49])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if W == 0 {
		goto A
	}
	aV = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	c = aV
B:
	if c == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto h
	}
	E = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		aa = E
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
D:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if k == 0 {
		goto q
	}
	aZ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[49])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ad == 0 {
		goto E
	}
	a1 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	e = a1
F:
	if e == 0 {
		goto b
	}
	a3 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[51])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if af == 0 {
		goto G
	}
	a5 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	d = a5
H:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto I
	}
	if 1073741823 < o {
		goto r
	}
	ag = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ai = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	F = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		al = F
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
K:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if ai == 0 {
		goto b
	}
	p = ai
L:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		h = p
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		h = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = p
j:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if j == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		u = h
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		u = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = h
	goto g
l:
	switch l2 + -2 {
	case 0:
		B = v
		goto t
	case 1:
		goto M
	default:
		goto v
	}
m:
	aH = m.G1
	aI = Fn3225(m, l3, l1+l2<<2, b+64, b+80, l2, w, aH+8899)
	a = m.M
	if aI < 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K != 0 {
		l = K
		goto N
	}
	aJ = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < L {
		goto O
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = L + 1
O:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	l = N
N:
	if 1 < uint32(l2) {
		g = l
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aL == 0 {
		ay = l2
		goto p
	}
	A = l2 + 1
	if A == 2 {
		g = l
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+80+A<<2)))
	if aM == 0 {
		ay = A
		goto p
	}
	g = l
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto n
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto o
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	if B != 0 {
		g = B
		goto a
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto U
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
U:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	g = S
	goto a
M:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	B = n
	goto t
w:
	T = i + 5029
	goto x
y:
	U = 2
	goto z
A:
	aW = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	c = aW
	goto B
q:
	ar = m.G1
	Fn3185(m, ar+8831, 70, ar+1049)
	a = m.M
	h = 0
	goto j
E:
	a2 = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	e = a2
	goto F
b:
	ao = m.G1
	Fn3185(m, ao+8831, 71, ao+1049)
	a = m.M
	p = 0
	goto L
G:
	a6 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	d = a6
	goto H
I:
	if 1073741823 < o {
		goto b
	}
	an = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aj, b, ak, s, t, y, al, z, am, e, n, an, ao, ap, o int32
	var A, h, B, aq, u, ar, i, C, p, as, at, au, D, E, F, av int32
	var aw, ax, G, d, ay, H, az, I, aA, aB, c, q, J, aC, K, aD int32
	var L, aE, aF, f, aG, aH, v, w, N, O, P, Q, g, j, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, au
	x = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == x {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 37412
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 89434
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+88888, b)
	a = m.M
b:
	ai = m.G1
	Fn3477(m, ai+37405, 665, ai+1979)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		l = k
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		l = k
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	af = m.G1
	Fn3477(m, af+37405, 666, af+1979)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[56])))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if I == 0 {
		goto q
	}
	aA = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	c = aA
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	J = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aC = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[57])))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if L == 0 {
		goto t
	}
	aE = m.T0[L].(func(*base.Module, int32, int32) int32)(m, h, K)
	a = m.M
	f = aE
u:
	if f == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G28
	if aG == aH {
		goto w
	}
	g = 0
	j = c
	R = b + 60
	S = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	T = 0
	U = Fn3502(m, j, R, S, T)
	a = m.M
	if g == T {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if U == 0 {
		goto a
	}
	k = U
	goto i
y:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto z
	}
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, F, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn3501(m, u)
	a = m.M
	if G == 0 {
		goto a
	}
	d = G
	goto d
A:
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
f:
	B = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54])))
	u = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[55])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aq, u, ar)
	a = m.M
	if i == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	d = i
	goto d
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	h = o
	goto f
h:
	al = m.G1
	z = 0
	am = Fn3620(m, l3, l1+l2<<2, b+56, b+52, l2, s, al+37412, z)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < z {
		goto A
	}
	if l2 != 0 {
		h = e
		goto f
	}
	if e != 0 {
		h = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 37412
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 89434
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+88888, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
q:
	aB = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	c = aB
	goto r
m:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto a
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto a
	}
	ae = c
	goto m
s:
	if 1073741823 < q {
		goto a
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		ae = d
		goto m
	}
	goto a
t:
	aF = m.Env.PyObject_GetAttr(m, h, K)
	a = m.M
	f = aF
	goto u
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	g = w
	j = v
	R = b + 56
	S = 2
	goto x
}
func Fn3707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aN, b, R, k, v, S, w, T, x, U, aO, aP, y, V, z int32
	var A, B, W, X, Y, C, D, aQ, Z, aa, aR, aS, E, ab, F, ac int32
	var aT, ad, aU, aV, ae, af, G, H, aW, I, J, d, e, aX, aY, aZ int32
	var a0, ag, K, ah, L, ai, N, aj, l, a1, a2, a3, ak, n, al, a4 int32
	var a5, a6, am, a7, c, a8, a9, ba, bb, bc, O, P, an, ao, ap, aq int32
	var g, f, ar, as, at, au, av, aw, ax, ay, az, h, o, aA, aB, p int32
	var aC, aD, q, aE, aF, i, r, bd, be, bf, s, aG, aH, t, aI, aJ int32
	var u, aK, aL, aM, j int32
	var bg, bh int64
	_, _, _ = a3, a6, bf
	Q = 0
	aN = m.G0
	b = aN - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	R = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	if l3 == Q {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 58239
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 18628
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, l+88888, b+16)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aM = m.G1
	Fn3477(m, aM+58225, 856, aM+1979)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 58239
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 18628
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, r+88888, b+48)
	a = m.M
	goto b
t:
	i = e + 2
	goto a
u:
	i = e + 3
	goto a
v:
	i = l2 + H
	goto a
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if n != 0 {
		goto w
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 58176
	a4 = m.G19
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, al+48262, b)
	a = m.M
x:
	az = m.G1
	Fn3477(m, az+58225, 857, az+1979)
	a = m.M
	h = 0
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		j = h
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		j = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = h
	goto d
k:
	if l2 != 3 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	goto e
l:
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+87)))
	if aP&4 == 0 {
		goto C
	}
	y = l2 << 2
	V = l1 + y
	z = b + 96 + y
	A = 0
D:
	B = A << 2
	W = *(*int32)(unsafe.Add(a, uint32(l3+16+B)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if X == 0 {
		goto E
	}
	Y = X
	C = z + 4
	D = b + 80 + y
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aQ == W {
		goto G
	}
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if aa != 0 {
		Y = aa
		C = C + Z
		D = D + Z
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aR = m.G1
	aS = Fn3622(m, W, b+96, z, b+92, aR+58239)
	a = m.M
	switch aS + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto H
	}
o:
	ad = A + 1
	if ad != k {
		A = ad
		goto D
	}
I:
	if 2 < l2 {
		goto e
	}
	ae = 3
	af = l2 & ae
	if af == ae {
		J = l2
		goto J
	}
	G = b + 80 + l2<<2
	H = 0
K:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if aW == 0 {
		goto v
	}
	I = H + 1
	if af^I != 3 {
		G = G + 4
		H = I
		goto K
	}
	J = l2 + I
J:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + J<<2
	e = J
L:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == 0 {
		i = e
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aY != 0 {
		goto M
	}
	i = e + 1
	goto a
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
C:
	aU = m.G1
	aV = Fn3623(m, l3, b+96, b+80, l2, k, aU+58239, 1)
	a = m.M
	if aV < 0 {
		goto b
	}
	goto I
H:
	F = *(*int32)(unsafe.Add(a, uint32(V+B)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+80+aT<<2))) = F
	goto o
G:
	E = *(*int32)(unsafe.Add(a, uint32(V+B)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	goto o
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aZ == 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a0 == 0 {
		goto u
	}
	ag = e + 4
	if ag != 3 {
		d = d + 16
		e = ag
		goto L
	}
	goto e
w:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		c = n
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c = a7
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G28
	if bb == bc {
		goto T
	}
	g = c
	f = 0
	ar = -2147483645
	as = b + 96 | 4
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	at = 0
	au = Fn3502(m, g, as, ar, at)
	a = m.M
	if f == at {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if au != 0 {
		h = au
		goto y
	}
	goto x
T:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
V:
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
W:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	g = O
	f = P
	ar = 4
	as = b + 96
	goto U
}
func Fn3873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aL, b, aM, y, z, J, aN, aO, f, s, aP, aQ, aR, t, K int32
	var A, L, aS, B, aT, k, N, u, aU, aV, aW, O, P, Q, aX, aY int32
	var aZ, R, d, a0, S, a1, T, a2, a3, e, v, U, a4, a5, C, D int32
	var V, W, X, Y, l, h, Z, aa, n, ab, ac, ad, ae, af, a6, E int32
	var a7, o, ag, ah, a8, a9, ba, ai, c, aj, bb, F, bc, p, ak, al int32
	var bd, be, bf, am, i, bg, bh, G, H, an, ao, ap, aq, ar, q, j int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, w, aG int32
	var aH, g, x, aI, aJ, aK, r int32
	var bi int64
	_, _ = aR, aW
	I = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aM = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == I {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 36804
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 89434
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+88888, b)
	a = m.M
a:
	aK = m.G1
	Fn3775(m, aK+36797, 62, aK+1996)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = g
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		r = g
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		r = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = g
	goto c
l:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		g = w
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		g = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = w
	goto d
b:
	aF = m.G1
	Fn3775(m, aF+36797, 65, aF+1996)
	a = m.M
	w = 0
	goto l
m:
	g = 0
	goto d
e:
	aE = m.G1
	Fn3775(m, aE+36797, 64, aE+1996)
	a = m.M
	goto m
f:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[63])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto z
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	e = a2
A:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto B
	}
	if 1073741823 < v {
		goto n
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G28
	if a4 == a5 {
		goto C
	}
	l = e
	h = 0
	Z = b + 68
	aa = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = Fn3774(m, l, Z, aa)
	a = m.M
	if h == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if n == 0 {
		goto e
	}
	af = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[61])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a6, E, a7)
	a = m.M
	if o == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		c = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	c = o
p:
	aj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[61])))
	F = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[65])))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bb, F, bc)
	a = m.M
	if p == 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		i = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
	i = p
q:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G28
	if bg == bh {
		goto G
	}
	ar = b + 68
	q = c
	j = 0
	as = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	at = Fn3774(m, q, ar, as)
	a = m.M
	if j == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if at != 0 {
		w = at
		goto l
	}
	goto b
I:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto J
	}
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Q, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	R = Fn3778(m, B)
	a = m.M
	if R == 0 {
		goto e
	}
	d = R
	goto f
K:
	if f == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[61])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[62])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if k == 0 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		d = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	d = k
	goto f
j:
	if l2 != 1 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	A = t
	goto i
k:
	aN = m.G1
	aO = Fn3859(m, l3, l1+l2<<2, b+64, b+60, l2, y, aN+36804)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO < 0 {
		goto K
	}
	if l2 != 0 {
		A = f
		goto i
	}
	if f != 0 {
		A = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 36804
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 89434
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+88888, b+32)
	a = m.M
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
z:
	a3 = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	e = a3
	goto A
B:
	if 1073741823 < v {
		goto t
	}
	aC = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aD = m.G1
	Fn3775(m, aD+36797, 64, aD+1996)
	a = m.M
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
O:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto u
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = C
	h = D
	Z = b + 64
	aa = 2
	goto D
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ah, a9)
	a = m.M
	if ba == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn3778(m, E)
	a = m.M
	if ai == 0 {
		goto b
	}
	c = ai
	goto p
v:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
F:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, al, be)
	a = m.M
	if bf == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn3778(m, F)
	a = m.M
	if am == 0 {
		goto v
	}
	i = am
	goto q
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
R:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
S:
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
	ar = b + 64
	q = G
	j = H
	as = 3
	goto H
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aL, b, aM, y, z, J, aN, aO, f, s, aP, aQ, aR, t, K int32
	var A, L, aS, B, aT, k, N, u, aU, aV, aW, O, P, Q, aX, aY int32
	var aZ, R, d, a0, S, a1, T, a2, a3, e, v, U, a4, a5, C, D int32
	var V, W, X, Y, l, h, Z, aa, n, ab, ac, ad, ae, af, a6, E int32
	var a7, o, ag, ah, a8, a9, ba, ai, c, aj, bb, F, bc, p, ak, al int32
	var bd, be, bf, am, i, bg, bh, G, H, an, ao, ap, aq, ar, q, j int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, w, aG int32
	var aH, g, x, aI, aJ, aK, r int32
	var bi int64
	_, _ = aR, aW
	I = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aM = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == I {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 8105
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 89434
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+88888, b)
	a = m.M
a:
	aK = m.G1
	Fn3775(m, aK+8098, 82, aK+1996)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = g
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		r = g
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		r = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = g
	goto c
l:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		g = w
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		g = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = w
	goto d
b:
	aF = m.G1
	Fn3775(m, aF+8098, 85, aF+1996)
	a = m.M
	w = 0
	goto l
m:
	g = 0
	goto d
e:
	aE = m.G1
	Fn3775(m, aE+8098, 84, aE+1996)
	a = m.M
	goto m
f:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[67])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto z
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	e = a2
A:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto B
	}
	if 1073741823 < v {
		goto n
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G28
	if a4 == a5 {
		goto C
	}
	l = e
	h = 0
	Z = b + 68
	aa = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = Fn3774(m, l, Z, aa)
	a = m.M
	if h == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if n == 0 {
		goto e
	}
	af = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[61])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a6, E, a7)
	a = m.M
	if o == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		c = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	c = o
p:
	aj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[61])))
	F = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[68])))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bb, F, bc)
	a = m.M
	if p == 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		i = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
	i = p
q:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = m.G28
	if bg == bh {
		goto G
	}
	ar = b + 68
	q = c
	j = 0
	as = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	at = Fn3774(m, q, ar, as)
	a = m.M
	if j == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if at != 0 {
		w = at
		goto l
	}
	goto b
I:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto J
	}
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Q, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	R = Fn3778(m, B)
	a = m.M
	if R == 0 {
		goto e
	}
	d = R
	goto f
K:
	if f == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
i:
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[61])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[62])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if k == 0 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		d = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	d = k
	goto f
j:
	if l2 != 1 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	A = t
	goto i
k:
	aN = m.G1
	aO = Fn3859(m, l3, l1+l2<<2, b+64, b+60, l2, y, aN+8105)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO < 0 {
		goto K
	}
	if l2 != 0 {
		A = f
		goto i
	}
	if f != 0 {
		A = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 8105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 89434
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+88888, b+32)
	a = m.M
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
z:
	a3 = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	e = a3
	goto A
B:
	if 1073741823 < v {
		goto t
	}
	aC = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aD = m.G1
	Fn3775(m, aD+8098, 84, aD+1996)
	a = m.M
	goto m
C:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
O:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto u
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = C
	h = D
	Z = b + 64
	aa = 2
	goto D
E:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ah, a9)
	a = m.M
	if ba == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn3778(m, E)
	a = m.M
	if ai == 0 {
		goto b
	}
	c = ai
	goto p
v:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
F:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, al, be)
	a = m.M
	if bf == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn3778(m, F)
	a = m.M
	if am == 0 {
		goto v
	}
	i = am
	goto q
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
R:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
S:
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
	ar = b + 64
	q = G
	j = H
	as = 3
	goto H
}
func Fn4031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, p, J, y, K, z, L, aM, aN, A, N, B, O int32
	var q, aO, aP, aQ, aR, aS, P, C, D, Q, aT, R, S, E, e, f int32
	var aU, aV, aW, aX, T, U, aY, g, aZ, F, a0, j, V, W, a1, a2 int32
	var a3, X, d, a4, Y, a5, Z, a6, a7, c, r, aa, ab, ac, a8, a9 int32
	var k, ad, ae, ba, bb, G, H, af, ag, ah, ai, h, aj, l, ak, s int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var i, t, aB, aC, u, aD, aE, n, v, bc, bd, be, w, aF, aG, x int32
	var aH, aI, aJ, o int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 51896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+88888, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aJ = m.G1
	Fn3895(m, aJ+51882, 547, aJ+820)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 51896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+88888, b+32)
	a = m.M
	goto c
y:
	n = e + 2
	goto b
z:
	n = e + 3
	goto b
f:
	U = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[71])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[72])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, F, a0)
	a = m.M
	if j == 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	d = j
l:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto B
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	c = a6
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto D
	}
	if 1073741823 < r {
		goto m
	}
	aa = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, a9, b+64, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if k == 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G28
	if ba == bb {
		goto G
	}
	h = 0
	aj = b + 68
	l = c
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	s = Fn3901(m, l, aj, ak)
	a = m.M
	if h == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if s == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		goto r
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		o = i
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		o = i
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		o = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = i
	goto e
s:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto I
	}
	C = l2
	D = b + 56 + l2<<2
	Q = P
J:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto J
	}
	E = R
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
K:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		n = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto L
	}
	n = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn3974(m, l3, J, b+64, b+56, l2, p, aR+51896)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto s
j:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aM = m.G1
	aN = Fn3974(m, l3, J, b+64, b+56, l2, p, aM+51896)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
L:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto z
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto K
	}
	goto f
a:
	aA = m.G1
	Fn3895(m, aA+51882, 548, aA+820)
	a = m.M
	i = 0
	goto r
A:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto Q
	}
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, W, a2)
	a = m.M
	if a3 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	X = Fn3919(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	d = X
	goto l
B:
	a7 = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	c = a7
	goto C
t:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto a
	}
	az = c
	goto t
D:
	if 1073741823 < r {
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		az = d
		goto t
	}
	goto a
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	h = H
	aj = b + 64
	l = G
	ak = 3
	goto H
}
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, p, J, y, K, z, L, aM, aN, A, N, B, O int32
	var q, aO, aP, aQ, aR, aS, P, C, D, Q, aT, R, S, E, e, f int32
	var aU, aV, aW, aX, T, U, aY, g, aZ, F, a0, j, V, W, a1, a2 int32
	var a3, X, d, a4, Y, a5, Z, a6, a7, c, r, aa, ab, ac, a8, a9 int32
	var k, ad, ae, ba, bb, G, H, af, ag, ah, ai, h, aj, l, ak, s int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var i, t, aB, aC, u, aD, aE, n, v, bc, bd, be, w, aF, aG, x int32
	var aH, aI, aJ, o int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 51896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+88888, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aJ = m.G1
	Fn3895(m, aJ+51882, 552, aJ+820)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 51896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+88888, b+32)
	a = m.M
	goto c
y:
	n = e + 2
	goto b
z:
	n = e + 3
	goto b
f:
	U = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[71])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[72])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, F, a0)
	a = m.M
	if j == 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	d = j
l:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[75])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto B
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	c = a6
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto D
	}
	if 1073741823 < r {
		goto m
	}
	aa = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, a9, b+64, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if k == 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G28
	if ba == bb {
		goto G
	}
	h = 0
	aj = b + 68
	l = c
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	s = Fn3901(m, l, aj, ak)
	a = m.M
	if h == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if s == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		goto r
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		o = i
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		o = i
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		o = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = i
	goto e
s:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto I
	}
	C = l2
	D = b + 56 + l2<<2
	Q = P
J:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto J
	}
	E = R
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
K:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		n = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto L
	}
	n = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn3974(m, l3, J, b+64, b+56, l2, p, aR+51896)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto s
j:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aM = m.G1
	aN = Fn3974(m, l3, J, b+64, b+56, l2, p, aM+51896)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
L:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto z
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto K
	}
	goto f
a:
	aA = m.G1
	Fn3895(m, aA+51882, 553, aA+820)
	a = m.M
	i = 0
	goto r
A:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto Q
	}
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, W, a2)
	a = m.M
	if a3 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	X = Fn3919(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	d = X
	goto l
B:
	a7 = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	c = a7
	goto C
t:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto a
	}
	az = c
	goto t
D:
	if 1073741823 < r {
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		az = d
		goto t
	}
	goto a
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	h = H
	aj = b + 64
	l = G
	ak = 3
	goto H
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, u, aN, v, w, L, x, N, y, O, z, P, A, aO, aP int32
	var Q, aQ, R, aR, S, g, aS, B, aT, C, aU, l, T, D, E, U int32
	var F, V, G, W, aV, X, aW, Y, h, aX, Z, aa, aY, aZ, a0, d int32
	var a1, ab, i, j, f, a2, ac, a3, a4, c, H, ad, I, a5, e, ae int32
	var a6, a7, n, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, J, aq int32
	var ar, as, at, k, au, av, aw, ax, ay, az, aA, aB, K, o, a8, a9 int32
	var ba, p, aC, aD, q, aE, aF, r, aG, aH, s, aI, aJ, aK, t int32
	var aL, bb, bc int64
	_, _, _ = aX, a0, ba
	aM = m.G0
	b = aM - 112
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	u = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bb = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6014
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	aX = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	Z = h + 4318
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 3 {
		goto B
	}
	aa = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, h+88888, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aK = m.G1
	Fn4298(m, aK+5981, 98, aK+1355)
	a = m.M
	t = 0
h:
	m.G0 = b + 112
	return t
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 6014
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, o+88888, b+32)
	a = m.M
	goto d
a:
	a1 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[79])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ac == 0 {
		goto D
	}
	a3 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	c = a3
E:
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		I = H
		goto F
	}
	ad = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	I = ad
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[80])))
	if e == 0 {
		goto G
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
H:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[81])))
	n = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483646), e)
	a = m.M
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
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if n == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		k = an
		goto u
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	k = ap
u:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if j == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		t = k
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		t = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = k
	goto h
l:
	switch l2 + -3 {
	case 0:
		D = 0
		goto w
	case 1:
		goto I
	default:
		goto y
	}
m:
	A = 0
	aO = m.G1
	aP = Fn4385(m, l3, l1+l2<<2, b+64, A, b+96, l2, v, aO+6014, A)
	a = m.M
	if aP < A {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		g = Q
		goto J
	}
	aQ = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < R {
		goto K
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = R + 1
K:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	g = S
J:
	if 2 < uint32(l2) {
		d = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aS != 0 {
		goto L
	}
	K = l2
	goto i
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto o
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto p
L:
	B = l2 + 1
	if B == 3 {
		d = g
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aT == 0 {
		K = B
		goto i
	}
	C = l2 + 2
	if C == 3 {
		d = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aU == 0 {
		K = C
		goto i
	}
	d = g
	goto a
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if D != 0 {
		d = D
		goto a
	}
	aV = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < X {
		goto T
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = X + 1
T:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	d = Y
	goto a
I:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	D = l
	goto w
z:
	Z = h + 5029
	goto A
B:
	aa = 3
	goto C
D:
	a4 = m.Env.PyObject_GetAttr(m, f, ab)
	a = m.M
	c = a4
	goto E
b:
	at = m.G1
	Fn4298(m, at+5981, 99, at+1355)
	a = m.M
	k = 0
	goto u
G:
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		ar = J
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq
V:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, u, aN, v, w, L, x, N, y, O, z, P, A, aO, aP int32
	var Q, aQ, R, aR, S, g, aS, B, aT, C, aU, l, T, D, E, U int32
	var F, V, G, W, aV, X, aW, Y, h, aX, Z, aa, aY, aZ, a0, d int32
	var a1, ab, i, j, f, a2, ac, a3, a4, c, H, ad, I, a5, e, ae int32
	var a6, a7, n, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, J, aq int32
	var ar, as, at, k, au, av, aw, ax, ay, az, aA, aB, K, o, a8, a9 int32
	var ba, p, aC, aD, q, aE, aF, r, aG, aH, s, aI, aJ, aK, t int32
	var aL, bb, bc int64
	_, _, _ = aX, a0, ba
	aM = m.G0
	b = aM - 112
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	u = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bb = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 4509
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	aX = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	Z = h + 4318
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 3 {
		goto B
	}
	aa = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, h+88888, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aK = m.G1
	Fn4298(m, aK+4476, 101, aK+1355)
	a = m.M
	t = 0
h:
	m.G0 = b + 112
	return t
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 4509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 18628
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, o+88888, b+32)
	a = m.M
	goto d
a:
	a1 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[79])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ac == 0 {
		goto D
	}
	a3 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	c = a3
E:
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		I = H
		goto F
	}
	ad = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	I = ad
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a5 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[80])))
	if e == 0 {
		goto G
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
H:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[85])))
	n = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483646), e)
	a = m.M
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
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if n == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		k = an
		goto u
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	k = ap
u:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if j == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		t = k
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		t = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = k
	goto h
l:
	switch l2 + -3 {
	case 0:
		D = 0
		goto w
	case 1:
		goto I
	default:
		goto y
	}
m:
	A = 0
	aO = m.G1
	aP = Fn4385(m, l3, l1+l2<<2, b+64, A, b+96, l2, v, aO+4509, A)
	a = m.M
	if aP < A {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		g = Q
		goto J
	}
	aQ = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < R {
		goto K
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = R + 1
K:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	g = S
J:
	if 2 < uint32(l2) {
		d = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aS != 0 {
		goto L
	}
	K = l2
	goto i
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto o
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto p
L:
	B = l2 + 1
	if B == 3 {
		d = g
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aT == 0 {
		K = B
		goto i
	}
	C = l2 + 2
	if C == 3 {
		d = g
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aU == 0 {
		K = C
		goto i
	}
	d = g
	goto a
w:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if D != 0 {
		d = D
		goto a
	}
	aV = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < X {
		goto T
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = X + 1
T:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	d = Y
	goto a
I:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	D = l
	goto w
z:
	Z = h + 5029
	goto A
B:
	aa = 3
	goto C
D:
	a4 = m.Env.PyObject_GetAttr(m, f, ab)
	a = m.M
	c = a4
	goto E
b:
	at = m.G1
	Fn4298(m, at+4476, 102, at+1355)
	a = m.M
	k = 0
	goto u
G:
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		ar = J
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq
V:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn5262(m, aR+79494, 37, aR+778)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+88888, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[89])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[90])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 28 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[90]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+800052+ak<<2)+664))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	p = Fn5376(m, bb, ba+2812, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + K<<2
	g = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn5368(m, l3, R, b+64, b+96, l2, l, a0+79869)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn5368(m, l3, R, b+64, b+96, l2, l, aV+79869)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn5262(m, av+79494, 37, av+778)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn5543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, l, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, N, O, P, Q, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, z int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn5422(m, aR+55276, 151, aR+1140)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 55317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+88888, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[100])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 32 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[100]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+800916+ak<<2)+908))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	p = Fn5531(m, bb, ba+2904, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn5522(m, l3, R, b+64, b+96, l2, l, a0+55317)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn5522(m, l3, R, b+64, b+96, l2, l, aV+55317)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn5422(m, av+55276, 151, av+1140)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn5679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, z, aT, k, Q, A, R, B, S, C, T, D, U, aU, aV int32
	var E, V, F, W, G, X, H, Y, l, aW, aX, aY, aZ, a0, Z, aa int32
	var I, ab, J, a1, ac, ad, K, e, f, a2, a3, a4, a5, ae, af, ag int32
	var n, L, N, O, P, ah, a6, ai, aj, o, a7, a8, ak, al, am, an int32
	var c, ao, ap, aq, ar, a9, g, ba, bb, bc, bd, be, p, as, at, h int32
	var au, av, aw, ax, ay, az, d, q, aA, aB, r, aC, aD, s, aE, aF int32
	var t, aG, aH, i, u, bf, bg, bh, v, aI, aJ, w, aK, aL, x, aM int32
	var aN, y, aO, aP, aQ, j int32
	var aR, bi, bj int64
	_, _, _ = aY, a7, bh
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	z = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, l+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aQ = m.G1
	Fn5565(m, aQ+79630, 149, aQ+1102)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+88888, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[110])))
	if ah < 1 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != 68 {
		goto r
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[110]))) = aj
	o = *(*int32)(unsafe.Add(a, uint32(ai+801908+aj<<2)+900))
	base.MemoryFill(m, o, int32(0), int32(68))
	a7 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
D:
	a9 = m.G2
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	p = Fn5681(m, ba, a9+2987, bb, c, bc, bd, be)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = p
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		j = d
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	Z = 0
	aa = (Z - l2) & 3
	if aa == Z {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ab = aa
	J = l2
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a1 == 0 {
		i = J
		goto a
	}
	ac = J + 1
	ad = ab + -1
	if ad != 0 {
		I = I + 4
		ab = ad
		J = ac
		goto F
	}
	K = ac
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		i = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a3 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	aZ = m.G1
	a0 = Fn5674(m, l3, Q, b+64, b+96, l2, k, aZ+79869)
	a = m.M
	if a0 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aU = m.G1
	aV = Fn5674(m, l3, Q, b+64, b+96, l2, k, aU+79869)
	a = m.M
	if aV < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a4 == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a5 == 0 {
		goto y
	}
	ae = 4
	af = f + ae
	if af != ae {
		e = e + 16
		f = af
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	d = az
	goto f
j:
	au = m.G1
	Fn5565(m, au+79630, 149, au+1102)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		d = 0
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	ax = 0
	if aw != 0 {
		d = ax
		goto f
	}
	ay = h
	az = ax
	goto s
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto z
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
	goto j
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn5721(m, aR+79739, 47, aR+1313)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+88888, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[119])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[120])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 28 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[120]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+803012+ak<<2)+564))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	p = Fn5834(m, bb, ba+3076, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + K<<2
	g = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn5822(m, l3, R, b+64, b+96, l2, l, a0+79869)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn5822(m, l3, R, b+64, b+96, l2, l, aV+79869)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn5721(m, av+79739, 47, av+1313)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, A, aU, l, R, B, S, C, T, D, U, E, V, aV, aW int32
	var F, W, G, X, H, Y, I, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var J, ac, K, a2, ad, ae, L, f, g, a3, a4, a5, a6, af, ag, ah int32
	var o, N, O, P, Q, ai, a7, aj, ak, e, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, z int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	A = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn5875(m, aR+79689, 61, aR+1686)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+88888, b+32)
	a = m.M
	goto b
x:
	j = g + 2
	goto a
y:
	j = g + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[129])))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[130])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 32 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[130]))) = ak
	e = *(*int32)(unsafe.Add(a, uint32(aj+803732+ak<<2)+1036))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	a8 = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	p = Fn6014(m, bb, ba+3169, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		L = l2
		goto E
	}
	J = b + 96 + l2<<2
	ac = ab
	K = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2 == 0 {
		j = K
		goto a
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		J = J + 4
		ac = ae
		K = ad
		goto F
	}
	L = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + L<<2
	g = L
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3 == 0 {
		j = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a4 != 0 {
		goto H
	}
	j = g + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn6007(m, l3, R, b+64, b+96, l2, l, a0+79869)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aV = m.G1
	aW = Fn6007(m, l3, R, b+64, b+96, l2, l, aV+79869)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = g + af
	if ag != af {
		f = f + 16
		g = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn5875(m, av+79689, 61, av+1686)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn6021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn5875(m, aR+79071, 102, aR+1686)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+88888, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[136])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[137])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[137]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+803732+ak<<2)+1072))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	p = Fn6014(m, bb, ba+3170, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn6007(m, l3, R, b+64, b+96, l2, l, a0+79869)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn6007(m, l3, R, b+64, b+96, l2, l, aV+79869)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn5875(m, av+79071, 102, av+1686)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn6642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, z, aV, k, S, A, T, B, U, C, V, D, W, E, aW int32
	var aX, F, X, G, Y, H, Z, I, aa, l, aY, aZ, a0, J, a1, a2 int32
	var ab, ac, K, ad, L, a3, ae, af, N, e, f, a4, a5, a6, a7, ag int32
	var ah, ai, n, O, P, Q, R, aj, a8, ak, al, o, a9, ba, am, an int32
	var ao, ap, c, aq, ar, as, at, bb, g, bc, bd, be, bf, bg, p, au int32
	var av, h, aw, ax, ay, az, aA, aB, d, q, aC, aD, r, aE, aF, s int32
	var aG, aH, t, aI, aJ, i, u, bh, bi, bj, v, aK, aL, w, aM, aN int32
	var x, aO, aP, y, aQ, aR, aS, j int32
	var aT, bk, bl int64
	_, _, _ = a0, a9, bj
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 35311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aS = m.G1
	Fn6328(m, aS+35286, 666, aS+2057)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 35311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+88888, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ai = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[143])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[144])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 84 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+806180+al<<2)+3116))
	base.MemoryFill(m, o, int32(0), int32(84))
	a9 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
D:
	bb = m.G2
	g = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	p = Fn6535(m, bc, bb+3458, bd, c, be, bf, bg)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = p
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av == 0 {
		aA = c
		aB = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		j = d
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	ab = 0
	ac = (ab - l2) & 3
	if ac == ab {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ad = ac
	L = l2
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a3 == 0 {
		i = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto F
	}
	N = ae
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		i = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a5 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	J = 0
	a1 = m.G1
	a2 = Fn6525(m, l3, S, b+64, J, b+96, l2, k, a1+35311, J)
	a = m.M
	if a2 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aW = m.G1
	aX = Fn6525(m, l3, S, b+64, E, b+96, l2, k, aW+35311, E)
	a = m.M
	if aX < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a6 == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a7 == 0 {
		goto y
	}
	ag = 4
	ah = f + ag
	if ah != ag {
		e = e + 16
		f = ah
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	d = aB
	goto f
j:
	aw = m.G1
	Fn6328(m, aw+35286, 666, aw+2057)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		d = 0
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = 0
	if ay != 0 {
		d = az
		goto f
	}
	aA = h
	aB = az
	goto s
r:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+152))
	am = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if am != 0 {
		c = am
		goto z
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		h = an
		goto j
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	h = ap
	goto j
}
func Fn6647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, z, aV, k, S, A, T, B, U, C, V, D, W, E, aW int32
	var aX, F, X, G, Y, H, Z, I, aa, l, aY, aZ, a0, J, a1, a2 int32
	var ab, ac, K, ad, L, a3, ae, af, N, e, f, a4, a5, a6, a7, ag int32
	var ah, ai, n, O, P, Q, R, aj, a8, ak, al, o, a9, ba, am, an int32
	var ao, ap, c, aq, ar, as, at, bb, g, bc, bd, be, bf, bg, p, au int32
	var av, h, aw, ax, ay, az, aA, aB, d, q, aC, aD, r, aE, aF, s int32
	var aG, aH, t, aI, aJ, i, u, bh, bi, bj, v, aK, aL, w, aM, aN int32
	var x, aO, aP, y, aQ, aR, aS, j int32
	var aT, bk, bl int64
	_, _, _ = a0, a9, bj
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	z = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aS = m.G1
	Fn6328(m, aS+29383, 699, aS+2057)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 29574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+88888, b+32)
	a = m.M
	goto b
x:
	i = f + 2
	goto a
y:
	i = f + 3
	goto a
e:
	ai = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[150])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[151])))
	if aj < 1 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a8 != 72 {
		goto r
	}
	ak = m.G1
	al = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[151]))) = al
	o = *(*int32)(unsafe.Add(a, uint32(ak+806180+al<<2)+3188))
	base.MemoryFill(m, o, int32(0), int32(72))
	a9 = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
z:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
D:
	bb = m.G2
	g = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	p = Fn6535(m, bc, bb+3460, bd, c, be, bf, bg)
	a = m.M
	if p == 0 {
		h = c
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = p
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av == 0 {
		aA = c
		aB = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		j = d
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto d
t:
	ab = 0
	ac = (ab - l2) & 3
	if ac == ab {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ad = ac
	L = l2
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a3 == 0 {
		i = L
		goto a
	}
	ae = L + 1
	af = ad + -1
	if af != 0 {
		K = K + 4
		ad = af
		L = ae
		goto F
	}
	N = ae
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + N<<2
	f = N
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4 == 0 {
		i = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a5 != 0 {
		goto H
	}
	i = f + 1
	goto a
u:
	J = 0
	a1 = m.G1
	a2 = Fn6525(m, l3, S, b+64, J, b+96, l2, k, a1+29574, J)
	a = m.M
	if a2 < J {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	aW = m.G1
	aX = Fn6525(m, l3, S, b+64, E, b+96, l2, k, aW+29574, E)
	a = m.M
	if aX < E {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a6 == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a7 == 0 {
		goto y
	}
	ag = 4
	ah = f + ag
	if ah != ag {
		e = e + 16
		f = ah
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	d = aB
	goto f
j:
	aw = m.G1
	Fn6328(m, aw+29383, 699, aw+2057)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		d = 0
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = 0
	if ay != 0 {
		d = az
		goto f
	}
	aA = h
	aB = az
	goto s
r:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+152))
	am = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if am != 0 {
		c = am
		goto z
	}
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		h = an
		goto j
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	h = ap
	goto j
}
func Fn7183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, aY, b, l, aZ, a0, L, a1, a2, a3, a4, N, C, a5, O, a6 int32
	var a7, d, P, t, Q, R, a8, a9, j, S, T, U, V, W, X, y int32
	var ba, bb, Y, z, Z, D, aa, bc, e, bd, ab, E, be, ac, bf, bg int32
	var f, bh, ad, F, bi, ae, bj, bk, k, af, ag, bl, ah, G, bm, ai int32
	var bn, bo, n, bp, bq, H, I, aj, ak, al, am, u, o, an, ao, v int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, J, aD int32
	var aE, A, aF, aG, aH, br, bs, B, bt, bu, w, aI, aJ, aK, aL, aM int32
	var aN, bv, p, q, r, s, x, aO, aP, aQ, aR, g, h, i, aS, aT int32
	var aU, aV, c, bw, aW, bx, aX int32
	K = 0
	aY = m.G0
	b = aY - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aZ {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aX = K
	}
w:
	m.G0 = b + 32
	return aX
i:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aX = bx
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6947(m, l0)
	a = m.M
	goto i
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		goto c
	}
	Fn7141(m, 0)
	a = m.M
	aW = m.G1
	Fn6933(m, aW+46460, c, aW+944)
	a = m.M
	goto c
b:
	if g == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if i == 0 {
		c = h
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		c = h
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = h
	goto a
f:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if q == 0 {
		g = p
		h = r
		i = s
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		g = p
		h = r
		i = s
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		g = p
		h = r
		i = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = p
	h = r
	i = s
	goto b
d:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		goto c
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aN + 1
	goto c
x:
	if 1073741823 < z {
		c = y
		goto a
	}
	aL = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = y
	goto a
y:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	B = 193
	bt = m.G6
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	w = Fn6937(m, bu, b+4, -2147483647)
	a = m.M
	if w == aH {
		c = B
		goto a
	}
	aI = 0
	Fn6970(m, w, aI, aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		c = B
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = B
	goto a
v:
	if l2 != 0 {
		goto d
	}
	c = 191
	goto a
u:
	a0 = m.G5
	if l2 == a0 {
		goto z
	}
	L = 189
	if l2 == 0 {
		c = L
		goto a
	}
	a1 = m.G1
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+48817)
	a = m.M
	c = L
	goto a
z:
	a4 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[155])))
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	O = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if O == 0 {
		goto A
	}
	a6 = m.T0[O].(func(*base.Module, int32, int32) int32)(m, C, N)
	a = m.M
	d = a6
B:
	if d != 0 {
		goto C
	}
	c = 190
	goto a
A:
	a7 = m.Env.PyObject_GetAttr(m, C, N)
	a = m.M
	d = a7
	goto B
C:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
D:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		Q = 0
		p = Q
		q = d
		r = 190
		s = Q
		x = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	R = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	j = m.Env.PyObject_VectorcallMethod(m, a9, b, int32(-2147483645), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	y = 190
	if j == 0 {
		c = y
		goto a
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[158])))
	Y = m.Env.PySequence_Contains(m, j, bb)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y < 0 {
		goto x
	}
	if 1073741823 < z {
		goto n
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if Y != 1 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		e = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = bc
E:
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[155])))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ac == 0 {
		goto F
	}
	bf = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, E, ab)
	a = m.M
	f = bf
G:
	if f != 0 {
		goto H
	}
	g = e
	h = 191
	i = 0
	goto b
F:
	bg = m.Env.PyObject_GetAttr(m, E, ab)
	a = m.M
	f = bg
	goto G
H:
	bh = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[160])))
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ae == 0 {
		goto I
	}
	bj = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, F, ad)
	a = m.M
	k = bj
J:
	af = 191
	ag = 0
	if k != 0 {
		goto K
	}
	p = e
	q = ag
	r = af
	s = 0
	x = f
	goto f
I:
	bk = m.Env.PyObject_GetAttr(m, F, ad)
	a = m.M
	k = bk
	goto J
K:
	bl = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[161])))
	G = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ai == 0 {
		goto L
	}
	bn = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, G, ah)
	a = m.M
	n = bn
M:
	if n == 0 {
		p = e
		q = ag
		r = af
		s = k
		x = f
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = m.G28
	if bp == bq {
		goto N
	}
	u = e
	o = 0
	an = b | 4
	ao = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	v = Fn6937(m, u, an, ao)
	a = m.M
	if o == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	az = 191
	if v == 0 {
		c = az
		goto a
	}
	aA = Fn7139(m, l0, v, b+28)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if aA == 1 {
		goto P
	}
	if aA != 0 {
		c = az
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
L:
	bo = m.Env.PyObject_GetAttr(m, G, ah)
	a = m.M
	n = bo
	goto M
N:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	u = H
	o = I
	an = b
	ao = 4
	goto O
P:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, z, aU, l, R, A, S, B, T, C, U, D, V, aV, aW int32
	var E, W, F, X, G, Y, H, Z, n, aX, aY, aZ, a0, a1, aa, ab int32
	var I, ac, J, a2, ad, ae, K, e, f, a3, a4, a5, a6, af, ag, ah int32
	var o, L, N, O, P, ai, a7, aj, ak, g, a8, a9, al, am, an, ao int32
	var c, ap, aq, ar, as, ba, h, bb, bc, bd, be, bf, p, at, au, i int32
	var av, aw, ax, ay, az, aA, d, q, aB, aC, r, aD, aE, s, aF, aG int32
	var t, aH, aI, j, u, bg, bh, bi, v, aJ, aK, w, aL, aM, x, aN int32
	var aO, y, aP, aQ, aR, k int32
	var aS, bj, bk, Q int64
	_, _, _ = aZ, a8, bi
	aT = m.G0
	b = aT - 112
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	z = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	bj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto n
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, n+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aR = m.G1
	Fn6933(m, aR+79385, 201, aR+944)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+88888, b+32)
	a = m.M
	goto b
x:
	j = f + 2
	goto a
y:
	j = f + 3
	goto a
e:
	ah = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[165])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[166])))
	if ai < 1 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a7 != 24 {
		goto r
	}
	aj = m.G1
	ak = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[166]))) = ak
	g = *(*int32)(unsafe.Add(a, uint32(aj+811844+ak<<2)+1552))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	a8 = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ap {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ap + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = as + 1
D:
	ba = m.G2
	h = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	p = Fn7137(m, bb, ba+3810, bc, c, bd, be, bf)
	a = m.M
	if p == 0 {
		i = c
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		d = p
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = c
		aA = p
		goto s
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		k = d
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		k = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
t:
	aa = 0
	ab = (aa - l2) & 3
	if ab == aa {
		K = l2
		goto E
	}
	I = b + 96 + l2<<2
	ac = ab
	J = l2
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == 0 {
		j = J
		goto a
	}
	ad = J + 1
	ae = ac + -1
	if ae != 0 {
		I = I + 4
		ac = ae
		J = ad
		goto F
	}
	K = ad
E:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + K<<2
	f = K
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 == 0 {
		j = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a4 != 0 {
		goto H
	}
	j = f + 1
	goto a
u:
	a0 = m.G1
	a1 = Fn7124(m, l3, R, b+64, b+96, l2, l, a0+79869)
	a = m.M
	if a1 < 0 {
		goto b
	}
	goto t
n:
	if l2 != 4 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	aV = m.G1
	aW = Fn7124(m, l3, R, b+64, b+96, l2, l, aV+79869)
	a = m.M
	if aW < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if a6 == 0 {
		goto y
	}
	af = 4
	ag = f + af
	if ag != af {
		e = e + 16
		f = ag
		goto G
	}
	goto e
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto f
j:
	av = m.G1
	Fn6933(m, av+79385, 201, av+944)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		d = 0
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = 0
	if ax != 0 {
		d = ay
		goto f
	}
	az = i
	aA = ay
	goto s
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	al = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if al != 0 {
		c = al
		goto z
	}
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		i = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	i = ao
	goto j
}
func Fn7451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aG, b, aH, v, w, E, aI, aJ, h, p, aK, aL, aM, q, F int32
	var c, G, H, aN, x, aO, k, I, r, aP, aQ, aR, J, K, L, aS int32
	var aT, aU, N, O, e, aV, aW, y, z, P, Q, R, S, T, l, i int32
	var U, V, d, W, X, Y, Z, aX, aY, aa, aZ, ab, a0, ac, ad, ae int32
	var a1, af, ag, a2, a3, ah, a4, ai, aj, a5, ak, al, a6, am, a7, an int32
	var a8, ao, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, n, A, bj, f int32
	var ap, aq, ar, as, B, s, C, at, g, bk, bl, t, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, j, u, aE, aF, o int32
	var bm int64
	_, _, _ = aM, aR, bh
	D = 0
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	aH = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	if l3 == D {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 3113
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 89434
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+88888, b+16)
	a = m.M
a:
	O = m.G1
	Fn7350(m, O+3103, 378, O+2462)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		o = j
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		o = j
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = j
	goto e
b:
	aD = m.G1
	Fn7350(m, aD+3103, 381, aD+2462)
	a = m.M
	j = 0
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bl, b+72, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if t == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		j = aA
		goto h
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	j = aC
	goto h
r:
	if 1073741823 < C {
		g = s
		goto c
	}
	at = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		g = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = s
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	s = d
	C = B
	goto r
d:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
i:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = m.G28
	if aV == aW {
		goto B
	}
	T = b + 76
	l = e
	i = 0
	U = -2147483648
C:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	d = Fn7342(m, l, T, U)
	a = m.M
	if i == V {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto u
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if d != 0 {
		goto D
	}
	f = 0
	goto d
E:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto v
	}
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, L, aT)
	a = m.M
	if aU != 0 {
		goto F
	}
	f = 0
	goto d
G:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
H:
	H = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[173])))
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[174])))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, x, aO)
	a = m.M
	if k == 0 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		e = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	e = k
	goto i
m:
	if l2 != 1 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	c = q
	goto k
n:
	aI = m.G1
	aJ = Fn7406(m, l3, l1+l2<<2, b+72, b+68, l2, v, aI+3113)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aJ < 0 {
		goto G
	}
	if l2 != 0 {
		c = h
		goto k
	}
	if h != 0 {
		c = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 3113
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 89434
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+88888, b+48)
	a = m.M
	goto a
z:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto n
v:
	N = Fn7352(m, x)
	a = m.M
	if N != 0 {
		e = N
		goto i
	}
	f = 0
	goto d
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
B:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
K:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
L:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto w
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	T = b + 72
	l = y
	i = z
	U = 1
	goto C
D:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G26
	if aX != aY {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G26
	if aa != aZ {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ab) {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = a0 * (1 - ab&3)
	if ac != 0 {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		A = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	A = c
x:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	s = A
	C = bj
	goto r
f:
	if n == 0 {
		f = d
		goto d
	}
	A = n
	goto x
M:
	bi = m.Env.PyNumber_Or(m, d, c)
	a = m.M
	n = bi
	goto f
l:
	ak = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if ak == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	if al == 0 {
		goto g
	}
	a6 = m.G43
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if a6 != am {
		n = am
		goto f
	}
	a7 = m.G43
	an = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < an {
		goto g
	}
	a8 = m.G43
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ao
	if ao != 0 {
		goto g
	}
	a9 = m.G43
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 124
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, be+89279, b)
	a = m.M
	f = d
	goto d
y:
	a4 = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	if ai == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+60))
	if aj == 0 {
		goto l
	}
	a5 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	n = a5
	goto f
N:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a3&1 == 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto P
	}
	g = d
	goto c
O:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ae) {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = a1 * (1 - ae&3)
	if af != 0 {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag <= 1073741823 {
		goto R
	}
	g = d
	goto c
Q:
	a2 = m.Env.PyLong_FromSsize_t(m, af|ac)
	a = m.M
	n = a2
	goto f
R:
	B = ag + 1
	goto s
P:
	B = ah + 1
	goto s
}
func Fn8061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aG, b, aH, z, A, E, B, aI, aJ, i, r, aK, aL, aM, s int32
	var F, c, aN, G, aO, H, aP, t, aQ, aR, aS, I, J, aT, d, aU int32
	var K, L, aV, aW, aX, aY, N, u, O, P, Q, aZ, a0, v, a1, a2 int32
	var k, R, S, a3, T, a4, U, a5, a6, g, V, W, X, a7, Y, a8 int32
	var a9, Z, aa, ba, ab, bb, ac, bc, bd, f, be, ad, bf, ae, bg, bh int32
	var bi, bj, af, bk, ag, bl, ah, bm, bn, e, ai, aj, ak, bo, bp, w int32
	var al, C, am, an, ao, ap, aq, x, ar, as, at, au, av, aw, l, n int32
	var ax, o, p, ay, az, aA, aB, j, aC, h, y, aD, aE, aF, q int32
	var bq int64
	var br float64
	_, _ = aM, aS
	D = 0
	aG = m.G0
	b = aG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aH = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	if l3 == D {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 41612
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 89434
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+88888, b)
	a = m.M
a:
	aF = m.G1
	Fn7925(m, aF+41595, 249, aF+2114)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
k:
	if d != 0 {
		goto t
	}
	j = 250
b:
	aC = m.G1
	Fn7925(m, aC+41595, j, aC+2114)
	a = m.M
u:
	h = 0
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		q = h
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		q = h
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		q = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = h
	goto d
v:
	aT = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = aT
	goto k
w:
	if i == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	aN = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[177])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if H == 0 {
		goto v
	}
	aP = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = aP
	goto k
i:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
j:
	B = 0
	aI = m.G1
	aJ = Fn8017(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aI+41612, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ < B {
		goto w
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 41612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+88888, b+32)
	a = m.M
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto j
t:
	aU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[178])))
	if d != K {
		goto z
	}
	u = 1
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if u == 0 {
		goto A
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	v = 251
	a1 = m.G6
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	k = Fn7937(m, a2, b+60, -2147483647)
	a = m.M
	if k == Q {
		j = v
		goto b
	}
	Fn8051(m, k, 0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		j = v
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	j = v
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if o == 0 {
		h = p
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		h = p
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		h = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
	goto e
c:
	ax = m.G1
	Fn7925(m, ax+41595, n, ax+2114)
	a = m.M
	o = l
	p = aa
	goto m
o:
	l = 0
	n = aw
	goto c
B:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	av = m.G1
	Fn7925(m, av+41595, 250, av+2114)
	a = m.M
	goto u
z:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G26
	if L == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
		u = aW & 1
		goto g
	}
	aX = m.G27
	if L == aX {
		br = *(*float64)(unsafe.Add(a, uint32(d)+8))
		u = base.F64_eq(br, float64(0))
		goto g
	}
	aY = m.Env.PyObject_RichCompare(m, d, K, int32(2))
	a = m.M
	N = Fn8048(m, aY)
	a = m.M
	if N < 0 {
		goto B
	}
	u = N
	goto g
A:
	a3 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[177])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if U == 0 {
		goto C
	}
	a5 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	g = a5
D:
	if g != 0 {
		goto E
	}
	j = 252
	goto b
C:
	a6 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	g = a6
	goto D
E:
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[178])))
	X = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if Y == 0 {
		goto F
	}
	a8 = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, W)
	a = m.M
	Z = a8
G:
	aa = 0
	if aa <= Z {
		goto H
	}
	aw = 253
	goto o
F:
	a9 = m.Env.PyObject_SetAttr(m, c, X, W)
	a = m.M
	Z = a9
	goto G
H:
	ba = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[179])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ac == 0 {
		goto I
	}
	bc = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = bc
J:
	if f != 0 {
		goto K
	}
	aw = 254
	goto o
I:
	bd = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = bd
	goto J
K:
	be = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[179])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ae == 0 {
		goto L
	}
	bg = m.G5
	bh = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, bg)
	a = m.M
	af = bh
M:
	if 0 <= af {
		goto N
	}
	l = f
	n = 255
	goto c
L:
	bi = m.G5
	bj = m.Env.PyObject_SetAttr(m, c, ad, bi)
	a = m.M
	af = bj
	goto M
N:
	bk = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[180])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ah == 0 {
		goto O
	}
	bm = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	e = bm
P:
	ai = 256
	if e == 0 {
		l = f
		n = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
Q:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	w = m.Env.PyObject_VectorcallMethod(m, bp, b+56, int32(-2147483647), ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto h
	}
	C = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		an = C
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto h
	}
	an = am
R:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if w == 0 {
		l = f
		n = ai
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if x != 0 {
		goto S
	}
	l = f
	n = 257
	goto c
O:
	bn = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	e = bn
	goto P
S:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
T:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = g
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = f
	o = f
	p = x
	goto m
}
func Fn8251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aA, d, aB, y, z, P, aC, aD, f, s, aE, aF, aG, t, Q int32
	var c, R, aH, A, aI, l, S, u, aJ, aK, aL, T, U, V, aM, aN int32
	var aO, W, b, n, aP, X, aQ, aR, aS, B, aT, aU, aV, Y, aW, aX int32
	var aY, Z, aZ, o, C, a0, aa, D, ab, ac, ad, ae, p, af, E, F int32
	var G, a1, a2, H, ag, a3, I, a4, a5, a6, ah, a7, a8, a9, ba, bb int32
	var ai, bc, bd, be, aj, bf, ak, bg, v, J, w, bh, bi, bj, K, al int32
	var bk, x, bl, am, bm, bn, bo, an, bp, bq, br, bs, bt, bu, bv, ao int32
	var ap, q, aq, ar, bw, bx, g, as, e, at, au, L, av, N, aw, h int32
	var i, ax, ay, az, r int32
	var by int64
	var bz, bA, j, k float64
	_, _ = aG, aL
	O = 0
	aA = m.G0
	d = aA - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = O
	aB = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = by
	if l3 == O {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 81698
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u + 89434
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+88888, d)
	a = m.M
d:
	az = m.G1
	Fn8206(m, az+81692, 137, az+1932)
	a = m.M
	r = 0
e:
	m.G0 = d + 80
	return r
f:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		r = h
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = h
	goto e
h:
	Fn8195(m, L)
	a = m.M
	av = m.G1
	Fn8206(m, av+81692, 138, av+1932)
	a = m.M
	N = 0
	aw = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aw == N {
		r = N
		goto e
	}
	h = N
	i = aw
	goto f
o:
	L = 0
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G27
	if n != aP {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = m.G27
	if X != aQ {
		goto u
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aR = m.G11
	if base.F64_lt(bA, bz) == 0 {
		goto b
	}
	e = aR
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		h = e
		i = c
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		h = e
		i = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = e
	i = c
	goto f
v:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto w
	}
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, V, aN)
	a = m.M
	if aO == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	W = Fn8211(m, A)
	a = m.M
	if W == 0 {
		goto o
	}
	b = W
	goto i
x:
	if f == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
j:
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184])))
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aH, A, aI)
	a = m.M
	if l == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		b = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	b = l
	goto i
m:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = t
	c = t
	goto j
n:
	aC = m.G1
	aD = Fn8252(m, l3, l1+l2<<2, d+64, d+76, l2, y, aC+81698)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if aD < 0 {
		goto x
	}
	if l2 != 0 {
		c = f
		goto j
	}
	if f != 0 {
		c = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s + 81698
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s + 89434
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+88888, d+32)
	a = m.M
	goto d
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = z
	goto n
k:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
	e = g
	goto a
g:
	bx = m.G12
	g = bx
	goto k
p:
	bw = m.G11
	if ar < 0 {
		g = bw
		goto k
	}
	goto g
l:
	if q == 0 {
		goto g
	}
	if o&2 != 0 {
		goto A
	}
	aq = q
B:
	ar = aq
	goto p
c:
	ao = 0
	ap = m.Env.PyObject_RichCompare(m, c, b, ao)
	a = m.M
	if ap == ao {
		L = b
		goto h
	}
	e = ap
	goto a
b:
	bv = m.G12
	e = bv
	goto a
t:
	aY = m.G26
	if n != aY {
		goto C
	}
	if c == b {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G26
	if Z != aZ {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o != C {
		goto E
	}
	p = int32(uint32(o) >> 3)
F:
	if p == 0 {
		goto g
	}
	if p == 1 {
		goto G
	}
	af = p<<2 + 8
	E = p
	F = c + af
	G = b + af
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	H = a1 - a2
	if uint32(E) < 2 {
		q = H
		goto l
	}
	ag = -4
	if H == 0 {
		E = E + -1
		F = F + ag
		G = G + ag
		goto H
	}
	q = H
	goto l
u:
	aS = m.G26
	if X != aS {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(B) {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = m.G11
	if base.F64_lt(j, base.F64_convert_i32_s(aT*(1-B&3))) == 0 {
		goto b
	}
	e = aU
	goto a
I:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto J
	}
	aV = m.G11
	if base.F64_lt(j, float64(0)) == 0 {
		goto b
	}
	e = aV
	goto a
J:
	Y = B & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto K
	}
	if 1 < uint32(Y) {
		goto b
	}
	aW = m.G11
	if base.F64_lt(j, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = aW
	goto a
K:
	aX = m.G11
	if Y == 0 {
		e = aX
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
G:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = bt - bu
	goto l
C:
	a9 = m.G10
	if n != a9 {
		goto L
	}
	if c == b {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = m.G10
	if ba != bb {
		goto c
	}
	ai = m.Env.PyUnicode_Compare(m, c, b)
	a = m.M
	if ai != -1 {
		goto M
	}
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc != 0 {
		L = b
		goto h
	}
M:
	bd = m.G12
	be = m.G11
	if ai < 0 {
		goto N
	}
	aj = bd
O:
	e = aj
	goto a
D:
	a3 = m.G27
	if Z != a3 {
		goto c
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = m.G11
	if base.F64_gt(k, base.F64_convert_i32_s(a4*(1-I&3))) == 0 {
		goto b
	}
	e = a5
	goto a
E:
	a0 = m.G11
	aa = 3
	D = o & aa
	ab = C & aa
	if uint32(ab) < uint32(D) {
		g = a0
		goto k
	}
	if uint32(D) < uint32(ab) {
		goto g
	}
	ac = 3
	ad = int32(uint32(o) >> (uint(ac) % 32))
	ae = (ad - int32(uint32(C)>>(uint(ac)%32))) * (1 - D)
	if ae != 0 {
		ar = ae
		goto p
	}
	p = ad
	goto F
P:
	if uint64(base.I64_reinterpret_f64(k)<<1) < 18437736874454810624 {
		goto Q
	}
	a6 = m.G11
	if base.F64_gt(k, float64(0)) == 0 {
		goto b
	}
	e = a6
	goto a
Q:
	ah = I & 3
	if base.F64_ge(k, float64(0)) == 0 {
		goto R
	}
	a7 = m.G11
	if 1 < uint32(ah) {
		e = a7
		goto a
	}
	if base.F64_lt(k, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
R:
	if ah == 0 {
		goto b
	}
	a8 = m.G11
	if base.F64_gt(k, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = a8
	goto a
L:
	bf = m.G32
	if n != bf {
		goto S
	}
	if c == b {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = m.G32
	if ak != bg {
		goto T
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v < J {
		goto U
	}
	w = J
V:
	if w != 0 {
		goto W
	}
	bh = m.G11
	if v != 0 {
		goto b
	}
	e = bh
	goto a
N:
	aj = be
	goto O
S:
	bo = m.G41
	if n != bo {
		goto c
	}
	if c == b {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = m.G41
	if an != bp {
		goto X
	}
	bq = Fn8254(m, c, b)
	a = m.M
	e = bq
	goto a
T:
	bm = m.G41
	if ak != bm {
		goto c
	}
	bn = Fn8253(m, c, b)
	a = m.M
	e = bn
	goto a
W:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	K = bi - bj
	if w < 2 {
		x = K
		goto q
	}
	if K != 0 {
		x = K
		goto q
	}
	al = 16
	bk = m.Env.Memcmp(m, c+al, b+al, w)
	a = m.M
	x = bk
q:
	bl = m.G11
	if x != 0 {
		goto Y
	}
	am = v - J
Z:
	if am < 0 {
		e = bl
		goto a
	}
	goto b
U:
	w = v
	goto V
Y:
	am = x
	goto Z
X:
	br = m.G32
	if an != br {
		goto c
	}
	bs = Fn8255(m, c, b)
	a = m.M
	e = bs
	goto a
A:
	aq = 0 - q
	goto B
}
func Fn8736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, aL, C, D, K, E, aM, aN, n, v, aO, aP, aQ, w int32
	var L, c, aR, N, aS, O, aT, x, aU, aV, aW, P, Q, aX, d, F int32
	var y, aY, aZ, a0, a1, R, S, T, U, V, a2, W, a3, X, a4, a5 int32
	var r, G, Y, Z, a6, aa, a7, H, a8, s, ab, ac, a9, ba, bb, ad int32
	var f, bc, bd, be, ae, af, ag, e, ah, ai, bf, bg, bh, bi, aj, ak int32
	var al, am, an, bj, ao, bk, ap, bl, bm, g, t, bn, aq, bo, ar, bp int32
	var bq, o, p, as, at, au, av, br, aw, bs, ax, bt, bu, q, z, ay int32
	var az, aA, aB, bv, aC, bw, aD, bx, by, I, A, aE, aF, h, i, j int32
	var k, aG, l, B, aH, aI, aJ, u int32
	var bz int64
	_, _ = aQ, aW
	J = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aL = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == J {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 35832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 89434
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, x+88888, b)
	a = m.M
b:
	aJ = m.G1
	Fn8555(m, aJ+35764, 323, aJ+2168)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
i:
	F = 324
	y = 0
	if d == y {
		A = F
		goto d
	}
	aY = m.G11
	if d == aY {
		goto j
	}
	aZ = m.G12
	if d == aZ {
		goto j
	}
	a0 = m.G5
	if d != a0 {
		goto y
	}
j:
	a1 = m.G11
	T = base.B2i32(d == a1)
z:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if T != 0 {
		goto A
	}
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[187])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto B
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	r = a4
C:
	G = 0
	if r == G {
		h = G
		i = G
		j = F
		k = y
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	a6 = m.G5
	if r == a6 {
		goto m
	}
	aa = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[189])))
	H = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[190])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a7, H, a8)
	a = m.M
	if s == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		f = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
	f = s
n:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[191])))
	be = m.Env.PyObject_GetOptionalAttr(m, c, bd, b+64)
	a = m.M
	if be != 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
F:
	e = f
G:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bf = m.G11
	if e == bf {
		goto p
	}
	bg = m.G12
	if e == bg {
		goto p
	}
	bh = m.G5
	if e != bh {
		goto H
	}
p:
	bi = m.G11
	al = base.B2i32(e == bi)
I:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if al == 0 {
		goto m
	}
A:
	bj = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[188])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ap == 0 {
		goto J
	}
	bl = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	g = bl
K:
	t = 326
	if g == 0 {
		A = t
		goto d
	}
	bn = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[192])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ar == 0 {
		goto L
	}
	bp = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bp
M:
	if o == 0 {
		aE = g
		aF = t
		goto r
	}
	p = Fn8716(m, g, o)
	a = m.M
	if p != 0 {
		goto N
	}
	h = g
	i = 0
	j = t
	k = o
a:
	Fn8517(m, k)
	a = m.M
	Fn8517(m, h)
	a = m.M
	Fn8517(m, i)
	a = m.M
	aG = m.G1
	Fn8555(m, aG+35764, j, aG+2168)
	a = m.M
	l = 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		u = l
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aH {
		u = l
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aI != 0 {
		u = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = l
	goto c
O:
	aX = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = aX
	goto i
P:
	if n == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
f:
	aR = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[187])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if O == 0 {
		goto O
	}
	aT = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aT
	goto i
g:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	c = w
	goto f
h:
	E = 0
	aM = m.G1
	aN = Fn8685(m, l3, l1+l2<<2, b+64, E, b+76, l2, C, aM+35832, E)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN < E {
		goto P
	}
	if l2 != 0 {
		c = n
		goto f
	}
	if n != 0 {
		c = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 35832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 89434
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, v+88888, b+32)
	a = m.M
	goto b
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
r:
	h = aE
	i = 0
	j = aF
	k = y
	goto a
d:
	aE = 0
	aF = A
	goto r
y:
	R = 0
	S = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R <= S {
		T = S
		goto z
	}
	h = R
	i = 0
	j = F
	k = d
	goto a
s:
	A = 325
	goto d
m:
	bv = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[188])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if aD == 0 {
		goto S
	}
	bx = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	I = bx
T:
	if I != 0 {
		l = I
		goto e
	}
	A = 328
	goto d
B:
	a5 = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	r = a5
	goto C
D:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto U
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ac, ba)
	a = m.M
	if bb == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ad = Fn8562(m, H)
	a = m.M
	if ad == 0 {
		goto s
	}
	f = ad
	goto n
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af != 0 {
		e = af
		goto G
	}
	ag = 0
	h = ag
	i = ag
	j = 325
	k = f
	goto a
H:
	aj = 0
	ak = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aj <= ak {
		al = ak
		goto I
	}
	h = e
	i = aj
	j = 325
	k = 0
	goto a
J:
	bm = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	g = bm
	goto K
L:
	bq = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = bq
	goto M
N:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	br = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[187])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ax == 0 {
		goto V
	}
	bt = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	q = bt
W:
	if q != 0 {
		goto X
	}
	h = 0
	i = p
	j = t
	k = y
	goto a
V:
	bu = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	q = bu
	goto W
X:
	z = Fn8716(m, p, q)
	a = m.M
	if z == 0 {
		h = 0
		i = p
		j = t
		k = q
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		l = z
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		l = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = z
	goto e
S:
	by = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	I = by
	goto T
}
func Fn9988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, W, aY, y, X, H, Y, I, Z, J, aZ, a0, K, aa, L int32
	var ab, z, a1, a2, a3, N, a4, a5, ac, O, P, ad, a6, ae, af, Q int32
	var j, k, a7, a8, a9, ba, ag, bb, ah, e, c, bc, ai, bd, be, g int32
	var aj, R, bf, ak, bg, al, bh, bi, l, am, an, ao, ap, bj, A, aq int32
	var bk, ar, bl, as, bm, bn, p, h, bo, at, bp, au, bq, br, B, S int32
	var d, av, bs, aw, bt, ax, bu, bv, q, bw, ay, bx, az, by, bz, C int32
	var aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, T, U, V, aL int32
	var r, s, t, u, v, aM, aN, n, o, aO, aP, i, D, aQ, aR, w int32
	var E, bA, bB, bC, F, aS, aT, G, aU, aV, aW, x int32
	var bD int64
	_, _ = a3, bC
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	W = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bD = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto k
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 18628
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, z+88888, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	aW = m.G1
	Fn9872(m, aW+76327, 325, aW+2403)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 18628
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, E+88888, b+32)
	a = m.M
	goto b
v:
	w = j + 2
	goto a
w:
	w = j + 3
	goto a
e:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[195])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ai == 0 {
		goto x
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	g = bd
y:
	aj = 330
	R = 0
	if g == R {
		aJ = aj
		goto m
	}
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[195])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if al == 0 {
		goto z
	}
	bh = m.T0[al].(func(*base.Module, int32, int32) int32)(m, e, ak)
	a = m.M
	l = bh
A:
	if l != 0 {
		goto B
	}
	aA = g
	aB = 0
	aC = aj
C:
	aD = 0
	r = aD
	s = aA
	t = aD
	u = aB
	v = aC
f:
	Fn9851(m, s)
	a = m.M
	Fn9851(m, t)
	a = m.M
	Fn9851(m, u)
	a = m.M
	Fn9851(m, r)
	a = m.M
	aM = m.G1
	Fn9872(m, aM+76327, v, aM+2403)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		i = R
		goto h
	}
	n = aN
	o = R
i:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		i = o
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		i = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		x = i
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		x = i
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		x = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = i
	goto d
n:
	ac = (2 - l2) & 3
	if ac == 0 {
		Q = l2
		goto D
	}
	O = l2
	P = b + 72 + l2<<2
	ad = ac
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a6 == 0 {
		w = O
		goto a
	}
	ae = O + 1
	af = ad + -1
	if af != 0 {
		O = ae
		P = P + 4
		ad = af
		goto E
	}
	Q = ae
D:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = Q
	k = b + 72 + Q<<2
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		w = j
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto G
	}
	w = j + 1
	goto a
s:
	N = 0
	a4 = m.G1
	a5 = Fn9955(m, l3, X, b+56, N, b+72, l2, y, a4+76573, N)
	a = m.M
	if a5 < N {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto e
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	aZ = m.G1
	a0 = Fn9955(m, l3, X, b+56, J, b+72, l2, y, aZ+76573, J)
	a = m.M
	if a0 < J {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto w
	}
	ag = j + 4
	if ag != 2 {
		j = ag
		k = k + 16
		goto F
	}
	goto e
x:
	be = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	g = be
	goto y
j:
	aL = 0
	r = T
	s = aL
	t = aL
	u = U
	v = V
	goto f
m:
	aK = 0
	T = aK
	U = aK
	V = aJ
	goto j
z:
	bi = m.Env.PyObject_GetAttr(m, e, ak)
	a = m.M
	l = bi
	goto A
L:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto M
	}
	r = 0
	s = q
	t = C
	u = d
	v = h
	goto f
B:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == l {
		goto N
	}
	bj = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[196])))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		n = c
		o = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
	n = c
	o = A
	goto i
N:
	bk = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[197])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if as == 0 {
		goto O
	}
	bm = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	p = bm
P:
	h = 332
	if p == 0 {
		aJ = h
		goto m
	}
	bo = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[198])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if au == 0 {
		goto Q
	}
	bq = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	B = bq
R:
	if B != 0 {
		goto S
	}
	S = 0
	r = S
	s = S
	t = p
	u = S
	v = h
	goto f
O:
	bn = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	p = bn
	goto P
Q:
	br = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	B = br
	goto R
S:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		av = 0
		r = av
		s = B
		t = p
		u = av
		v = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	bs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[197])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ax == 0 {
		goto T
	}
	bu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, aw)
	a = m.M
	q = bu
U:
	if q != 0 {
		goto V
	}
	T = 0
	U = d
	V = h
	goto j
T:
	bv = m.Env.PyObject_GetAttr(m, e, aw)
	a = m.M
	q = bv
	goto U
V:
	bw = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[198])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if az == 0 {
		goto W
	}
	by = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	C = by
X:
	if C != 0 {
		goto L
	}
	aA = q
	aB = d
	aC = h
	goto C
W:
	bz = m.Env.PyObject_GetAttr(m, e, ay)
	a = m.M
	C = bz
	goto X
M:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	aE = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if aE == 0 {
		T = f
		U = d
		V = h
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = c
	o = aE
	goto i
}
