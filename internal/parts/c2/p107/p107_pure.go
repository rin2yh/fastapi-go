//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p106"
	"unsafe"
)

func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, J, aU, x, y, K, z, aV, aW, aX, aY, L, aZ, a0, a1 int32
	var o, a2, a3, a4, p, N, O, A, P, a5, Q, a6, a7, a8, R, a9 int32
	var S, B, ba, T, bb, q, bc, bd, be, r, U, V, W, bf, c, X int32
	var Y, C, bg, Z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, s int32
	var aa, ab, bs, bt, g, D, ac, ad, ae, af, bu, E, bv, i, ag, ah int32
	var bw, bx, by, ai, f, F, bz, bA, j, bB, bC, G, H, aj, ak, al int32
	var am, k, an, ao, bD, ap, l, t, aq, ar, as, at, au, av, n, aw int32
	var ax, ay, az, aA, aB, aC, I, aD, aE, aF, aG, aH, d, e, h, u int32
	var aI, aJ, aK, aL, aM, aN, aO, v, aP, aQ, w, aR, aS int32
	var bE int64
	_, _ = a4, be
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	bE = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 33645
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104795
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, q+104387, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn225(m, W+33632, 1147, W+2828)
	a = m.M
c:
	m.G0 = b + 96
	return 0
n:
	X = 1151
	Y = 0
	if c != 0 {
		goto A
	}
	d = 0
	e = Y
	h = X
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	if e == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aM = m.G1
	Fn225(m, aM+33632, h, aM+2828)
	a = m.M
	if d == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
B:
	bf = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	c = bf
	goto n
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	a9 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	B = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if T == R {
		goto B
	}
	bb = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	c = bb
	goto n
l:
	if l2 != 1 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	a5 = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Q {
		goto D
	}
	a6 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q + 1
D:
	a7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	z = 0
	aV = m.G1
	aW = Fn351(m, l3, l1+l2<<2, b+64, z, b+80, l2, x, aV+33645, z)
	a = m.M
	if aW < z {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aX != 0 {
		goto E
	}
	aY = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < L {
		goto F
	}
	aZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(aZ))) = L + 1
F:
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
E:
	if l2 != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 33645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104795
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, o+104387, b+32)
	a = m.M
	goto e
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto m
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G25
	if C != bg {
		goto H
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	g = Fn435(m, b+92, bt)
	a = m.M
	if g != 0 {
		goto K
	}
	d = 0
	e = Y
	h = X
	goto a
p:
	d = g
	e = 0
	h = 1152
	goto a
q:
	d = aG
	e = 0
	h = aH
	goto a
r:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aG = aD
	aH = aF
	goto q
L:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az < 1073741824 {
		goto M
	}
	aA = m.G1
	Fn225(m, aA+33632, 1151, aA+2828)
	a = m.M
	goto d
H:
	bh = m.G24
	if C != bh {
		goto N
	}
	bi = m.G24
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = bk
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s == 0 {
		goto L
	}
	goto J
N:
	bl = m.G23
	if C == bl {
		bm = m.G23
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = bo
		goto s
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	s = br
	goto s
K:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	af = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	bv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bu, E, bv)
	a = m.M
	if i == ae {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		f = i
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	f = i
u:
	F = 1152
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[7])))
	j = m.Env.PyUnicode_Concat(m, g, bA)
	a = m.M
	if j == 0 {
		d = g
		e = f
		h = F
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = m.G22
	if bB == bC {
		goto P
	}
	k = f
	an = b + 68
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ap = 0
	l = Fn236(m, k, an, ao, ap)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == ap {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if l == 0 {
		aG = g
		aH = F
		goto q
	}
	n = 0
	Fn273(m, l, n, n, n)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		d = g
		e = n
		h = F
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	ay = 1152
	if ax == 0 {
		aD = g
		aE = l
		aF = ay
		goto r
	}
	d = g
	e = n
	h = ay
	goto a
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto R
	}
	bw = m.G17
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ah, bx)
	a = m.M
	if by == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ai = Fn244(m, E)
	a = m.M
	if ai == 0 {
		goto p
	}
	f = ai
	goto u
P:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	k = H
	an = b + 64
	ao = 2
	goto Q
M:
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = 1151
	I = 0
	if aB != 0 {
		d = I
		e = I
		h = aC
		goto a
	}
	aD = I
	aE = c
	aF = aC
	goto r
}
func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, P, aW, A, B, Q, C, aX, aY, R, aZ, S, a0, T, D int32
	var a1, s, a2, a3, a4, t, U, V, E, W, a5, X, a6, Y, F, i int32
	var G, Z, aa, a7, j, ab, a8, a9, c, ac, ad, ae, af, ba, ag, bb int32
	var ah, bc, u, bd, be, bf, v, ai, aj, ak, bg, g, w, al, am, bh int32
	var H, bi, o, an, ao, bj, bk, bl, ap, d, bm, aq, bn, ar, bo, bp int32
	var e, I, as, bq, br, J, K, at, au, av, aw, p, ax, n, ay, az int32
	var f, aA, aB, aC, aD, bs, aE, bt, aF, bu, bv, q, x, aG, aH, aI int32
	var L, aJ, N, O, aK, aL, aM, aN, aO, k, l, aP, aQ, h, y, aR int32
	var aS, z, aT, aU, r int32
	var bw int64
	_, _ = a4, bf
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bw = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto g
	}
	if A == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 35105
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104795
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+104387, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ak = m.G1
	Fn225(m, ak+35092, 1155, ak+2828)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		r = h
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		r = h
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto e
c:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		h = l
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto b
a:
	aO = m.G1
	Fn225(m, aO+35092, 1160, aO+2828)
	a = m.M
	k = g
	l = 0
	goto c
z:
	if 1073741823 < x {
		goto a
	}
	aN = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	if 1073741823 < O {
		goto o
	}
	aK = O + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	aL = m.G1
	Fn225(m, aL+35092, aJ, aL+2828)
	a = m.M
	aM = 0
	if L != 0 {
		k = L
		l = aM
		goto c
	}
	h = aM
	goto b
A:
	L = 0
	aJ = 1159
	N = i
	O = aa
	goto n
f:
	aI = m.G1
	Fn225(m, aI+35092, 1159, aI+2828)
	a = m.M
	h = 0
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto B
	}
	if 1073741823 < w {
		goto q
	}
	al = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	am = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[5])))
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[11])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if o == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		d = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	d = o
r:
	bm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[12])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ar == 0 {
		goto D
	}
	bo = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	e = bo
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto F
	}
	L = g
	aJ = 1160
	N = d
	O = I
	goto n
G:
	bg = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = bg
	goto p
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		aa = G
		goto H
	}
	Z = G + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aa = Z
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	a7 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[8])))
	if j == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
I:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[9])))
	c = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if c == 0 {
		goto f
	}
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[10])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto G
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = bc
	goto p
l:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	a5 = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < X {
		goto K
	}
	a6 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a6))) = X + 1
K:
	Y = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	F = Y
	goto j
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
m:
	C = 0
	aX = m.G1
	aY = Fn351(m, l3, l1+l2<<2, b+56, C, b+72, l2, A, aX+35105, C)
	a = m.M
	if aY < C {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		D = R
		goto L
	}
	aZ = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < S {
		goto M
	}
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a0))) = S + 1
M:
	T = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	D = T
L:
	if l2 != 0 {
		F = D
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1 != 0 {
		F = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 35105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104795
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+104387, b+32)
	a = m.M
	goto g
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto m
B:
	if 1073741823 < w {
		goto f
	}
	aH = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
C:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto O
	}
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ao, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ap = Fn244(m, H)
	a = m.M
	if ap == 0 {
		goto a
	}
	d = ap
	goto r
D:
	bp = m.Env.PyObject_GetAttr(m, d, aq)
	a = m.M
	e = bp
	goto E
F:
	if 1073741823 < I {
		goto u
	}
	as = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G22
	if bq == br {
		goto P
	}
	p = e
	ax = b + 60
	n = 0
	ay = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	az = 0
	f = Fn236(m, p, ax, ay, az)
	a = m.M
	if n == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if f == 0 {
		goto a
	}
	bs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[13])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aF == 0 {
		goto R
	}
	bu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	q = bu
S:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto z
	}
	if 1073741823 < x {
		k = g
		l = q
		goto c
	}
	aG = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		k = g
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	l = q
	goto c
P:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
T:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	p = J
	ax = b + 56
	n = K
	ay = 2
	goto Q
R:
	bv = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	q = bv
	goto S
}
func Fn510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, J, aU, x, y, K, z, aV, aW, aX, aY, L, aZ, a0, a1 int32
	var o, a2, a3, a4, p, N, O, A, P, a5, Q, a6, a7, a8, R, a9 int32
	var S, B, ba, T, bb, q, bc, bd, be, r, U, V, W, bf, c, X int32
	var Y, C, bg, Z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, s int32
	var aa, ab, bs, bt, g, D, ac, ad, ae, af, bu, E, bv, i, ag, ah int32
	var bw, bx, by, ai, f, F, bz, bA, j, bB, bC, G, H, aj, ak, al int32
	var am, k, an, ao, bD, ap, l, t, aq, ar, as, at, au, av, n, aw int32
	var ax, ay, az, aA, aB, aC, I, aD, aE, aF, aG, aH, d, e, h, u int32
	var aI, aJ, aK, aL, aM, aN, aO, v, aP, aQ, w, aR, aS int32
	var bE int64
	_, _ = a4, be
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	bE = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 35105
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104795
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, q+104387, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn225(m, W+35092, 1162, W+2828)
	a = m.M
c:
	m.G0 = b + 96
	return 0
n:
	X = 1166
	Y = 0
	if c != 0 {
		goto A
	}
	d = 0
	e = Y
	h = X
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	if e == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aM = m.G1
	Fn225(m, aM+35092, h, aM+2828)
	a = m.M
	if d == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
B:
	bf = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	c = bf
	goto n
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	a9 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	B = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if T == R {
		goto B
	}
	bb = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	c = bb
	goto n
l:
	if l2 != 1 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	a5 = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Q {
		goto D
	}
	a6 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q + 1
D:
	a7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	z = 0
	aV = m.G1
	aW = Fn351(m, l3, l1+l2<<2, b+64, z, b+80, l2, x, aV+35105, z)
	a = m.M
	if aW < z {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aX != 0 {
		goto E
	}
	aY = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < L {
		goto F
	}
	aZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(aZ))) = L + 1
F:
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
E:
	if l2 != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 35105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104795
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, o+104387, b+32)
	a = m.M
	goto e
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto m
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G25
	if C != bg {
		goto H
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[14])))
	g = Fn435(m, b+92, bt)
	a = m.M
	if g != 0 {
		goto K
	}
	d = 0
	e = Y
	h = X
	goto a
p:
	d = g
	e = 0
	h = 1167
	goto a
q:
	d = aG
	e = 0
	h = aH
	goto a
r:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aG = aD
	aH = aF
	goto q
L:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az < 1073741824 {
		goto M
	}
	aA = m.G1
	Fn225(m, aA+35092, 1166, aA+2828)
	a = m.M
	goto d
H:
	bh = m.G24
	if C != bh {
		goto N
	}
	bi = m.G24
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = bk
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s == 0 {
		goto L
	}
	goto J
N:
	bl = m.G23
	if C == bl {
		bm = m.G23
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = bo
		goto s
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	s = br
	goto s
K:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	af = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	bv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bu, E, bv)
	a = m.M
	if i == ae {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		f = i
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	f = i
u:
	F = 1167
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[7])))
	j = m.Env.PyUnicode_Concat(m, g, bA)
	a = m.M
	if j == 0 {
		d = g
		e = f
		h = F
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = m.G22
	if bB == bC {
		goto P
	}
	k = f
	an = b + 68
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ap = 0
	l = Fn236(m, k, an, ao, ap)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == ap {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if l == 0 {
		aG = g
		aH = F
		goto q
	}
	n = 0
	Fn273(m, l, n, n, n)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		d = g
		e = n
		h = F
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	ay = 1167
	if ax == 0 {
		aD = g
		aE = l
		aF = ay
		goto r
	}
	d = g
	e = n
	h = ay
	goto a
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto R
	}
	bw = m.G17
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ah, bx)
	a = m.M
	if by == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ai = Fn244(m, E)
	a = m.M
	if ai == 0 {
		goto p
	}
	f = ai
	goto u
P:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	k = H
	an = b + 64
	ao = 2
	goto Q
M:
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = 1166
	I = 0
	if aB != 0 {
		d = I
		e = I
		h = aC
		goto a
	}
	aD = I
	aE = c
	aF = aC
	goto r
}
func Fn521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, R, aS, r, S, B, T, C, U, D, aT, aU, E, V, F int32
	var W, s, aV, aW, aX, G, aY, aZ, X, H, I, Y, a0, Z, aa, J int32
	var i, j, a1, a2, a3, a4, ab, c, ac, g, ad, a5, K, a6, n, ae int32
	var af, a7, a8, a9, ag, d, ba, ah, bb, ai, bc, bd, e, t, aj, be int32
	var bf, L, N, ak, al, am, an, k, o, ao, ap, aq, u, ar, as, at int32
	var au, av, aw, bg, bh, bi, ax, bj, bk, ay, az, aA, aB, aC, l, aD int32
	var aE, O, aF, f, aG, bl, v, P, Q, aH, h, w, aI, aJ, x, aK int32
	var aL, p, y, bm, bn, bo, z, aM, aN, A, aO, aP, aQ, q int32
	var bp int64
	_, _ = aX, bo
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	S = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 50833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+104387, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aQ = m.G1
	Fn225(m, aQ+50820, 1267, aQ+2828)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 50833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, y+104387, b+32)
	a = m.M
	goto c
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[17])))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, K, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	d = n
m:
	ba = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[18])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ai == 0 {
		goto C
	}
	bc = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	e = bc
D:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	aj = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G22
	if be == bf {
		goto F
	}
	k = 0
	o = e
	ao = b + 68
	ap = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aq = 0
	u = Fn236(m, o, ao, ap, aq)
	a = m.M
	if k == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if u != 0 {
		goto H
	}
	f = 1277
a:
	aG = m.G1
	Fn225(m, aG+50820, f, aG+2828)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 0
	P = c
	Q = bl
I:
	if 1073741823 < Q {
		h = v
		goto i
	}
	aH = Q + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH != 0 {
		h = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		q = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto e
p:
	X = (2 - l2) & 3
	if X == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	Y = X
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		p = H
		goto b
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		H = Z
		I = I + 4
		Y = aa
		goto K
	}
	J = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 56 + J<<2
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		p = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto M
	}
	p = i + 1
	goto b
v:
	G = 0
	aY = m.G1
	aZ = Fn351(m, l3, S, b+64, G, b+56, l2, r, aY+50833, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = 0
	aT = m.G1
	aU = Fn351(m, l3, S, b+64, D, b+56, l2, r, aT+50833, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto z
	}
	ab = i + 4
	if ab != 2 {
		i = ab
		j = j + 16
		goto L
	}
	goto f
B:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	a7 = m.G17
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, af, a8)
	a = m.M
	if a9 != 0 {
		goto R
	}
	f = 1277
	goto a
q:
	ag = Fn244(m, K)
	a = m.M
	if ag != 0 {
		d = ag
		goto m
	}
	f = 1277
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	bd = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	e = bd
	goto D
E:
	O = 1277
	if 1073741823 < t {
		f = O
		goto a
	}
	aF = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = O
	goto a
F:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
S:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
T:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	k = N
	o = L
	ao = b + 64
	ap = 3
	goto G
H:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	bi = m.Env.PyObject_HasAttrWithError(m, c, bh)
	a = m.M
	switch bi + 1 {
	case 0:
		f = 1278
		goto a
	case 1:
		goto U
	default:
		l = c
	}
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if aD <= 1073741823 {
		goto W
	}
	h = l
	goto i
U:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ay = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if ay == 0 {
		f = 1279
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	l = ay
	goto V
W:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	v = l
	P = l
	Q = aE
	goto I
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, R, aS, r, S, B, T, C, U, D, aT, aU, E, V, F int32
	var W, s, aV, aW, aX, G, aY, aZ, X, H, I, Y, a0, Z, aa, J int32
	var i, j, a1, a2, a3, a4, ab, c, ac, g, ad, a5, K, a6, n, ae int32
	var af, a7, a8, a9, ag, d, ba, ah, bb, ai, bc, bd, e, t, aj, be int32
	var bf, L, N, ak, al, am, an, k, o, ao, ap, aq, u, ar, as, at int32
	var au, av, aw, bg, bh, bi, ax, bj, bk, ay, az, aA, aB, aC, l, aD int32
	var aE, O, aF, f, aG, bl, v, P, Q, aH, h, w, aI, aJ, x, aK int32
	var aL, p, y, bm, bn, bo, z, aM, aN, A, aO, aP, aQ, q int32
	var bp int64
	_, _ = aX, bo
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bp = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto k
	}
	S = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 54818
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+104387, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aQ = m.G1
	Fn225(m, aQ+54805, 1282, aQ+2828)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 54818
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, y+104387, b+32)
	a = m.M
	goto c
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[17])))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, K, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		d = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
	d = n
m:
	ba = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ai == 0 {
		goto C
	}
	bc = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	e = bc
D:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto E
	}
	if 1073741823 < t {
		goto n
	}
	aj = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = m.G22
	if be == bf {
		goto F
	}
	k = 0
	o = e
	ao = b + 68
	ap = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aq = 0
	u = Fn236(m, o, ao, ap, aq)
	a = m.M
	if k == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if u != 0 {
		goto H
	}
	f = 1292
a:
	aG = m.G1
	Fn225(m, aG+54805, f, aG+2828)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 0
	P = c
	Q = bl
I:
	if 1073741823 < Q {
		h = v
		goto i
	}
	aH = Q + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH != 0 {
		h = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		q = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto e
p:
	X = (2 - l2) & 3
	if X == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 56 + l2<<2
	Y = X
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		p = H
		goto b
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		H = Z
		I = I + 4
		Y = aa
		goto K
	}
	J = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 56 + J<<2
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		p = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto M
	}
	p = i + 1
	goto b
v:
	G = 0
	aY = m.G1
	aZ = Fn351(m, l3, S, b+64, G, b+56, l2, r, aY+54818, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = 0
	aT = m.G1
	aU = Fn351(m, l3, S, b+64, D, b+56, l2, r, aT+54818, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto z
	}
	ab = i + 4
	if ab != 2 {
		i = ab
		j = j + 16
		goto L
	}
	goto f
B:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	a7 = m.G17
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, af, a8)
	a = m.M
	if a9 != 0 {
		goto R
	}
	f = 1292
	goto a
q:
	ag = Fn244(m, K)
	a = m.M
	if ag != 0 {
		d = ag
		goto m
	}
	f = 1292
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	bd = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	e = bd
	goto D
E:
	O = 1292
	if 1073741823 < t {
		f = O
		goto a
	}
	aF = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = O
	goto a
F:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
S:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
T:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	k = N
	o = L
	ao = b + 64
	ap = 3
	goto G
H:
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[19])))
	bi = m.Env.PyObject_HasAttrWithError(m, c, bh)
	a = m.M
	switch bi + 1 {
	case 0:
		f = 1293
		goto a
	case 1:
		goto U
	default:
		l = c
	}
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if aD <= 1073741823 {
		goto W
	}
	h = l
	goto i
U:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ay = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	if ay == 0 {
		f = 1294
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	l = ay
	goto V
W:
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	v = l
	P = l
	Q = aE
	goto I
}
func Fn538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aO, b, aP, C, D, J, E, aQ, aR, i, v, aS, aT, aU, w int32
	var K, d, L, N, aV, aW, f, O, P, x, aX, aY, aZ, Q, R, a0 int32
	var a1, a2, a3, S, T, U, V, F, a4, a5, y, a6, a7, q, G, W int32
	var X, Y, a8, a9, n, ba, bb, c, r, Z, aa, ab, bc, bd, ac, ad int32
	var ae, e, be, bf, o, j, af, ag, ah, ai, bg, bh, aj, bi, H, bj int32
	var ak, al, k, s, t, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, g, l, az, aA, aB, aC, aD, z, aE, aF, A, aG, aH, aI int32
	var aJ, p, aK, h, B, aL, aM, aN, u int32
	var bk int64
	_, _ = aU, aZ
	I = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aP = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == I {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 41868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 104795
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, x+104387, b)
	a = m.M
a:
	aN = m.G1
	Fn225(m, aN+41855, 1465, aN+2828)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		u = h
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		u = h
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		u = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = h
	goto f
b:
	aK = m.G1
	Fn225(m, aK+41855, p, aK+2828)
	a = m.M
	h = 0
	goto c
z:
	a0 = m.G12
	if f == a0 {
		goto l
	}
	a1 = m.G11
	if f == a1 {
		goto l
	}
	a2 = m.G5
	if f != a2 {
		goto A
	}
l:
	a3 = m.G12
	T = base.B2i32(f == a3)
B:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if T != 0 {
		goto C
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	y = 1468
	a6 = m.G26
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	q = Fn236(m, a7, b+68, -2147483647, F)
	a = m.M
	if q == F {
		p = y
		goto b
	}
	G = 0
	Fn273(m, q, G, G, G)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		p = y
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		p = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	p = y
	goto b
D:
	if i == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
E:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if f != 0 {
		goto z
	}
	p = 1467
	goto b
j:
	if l2 != 1 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	d = w
	goto g
k:
	E = 0
	aQ = m.G1
	aR = Fn351(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aQ+41868, E)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR < E {
		goto D
	}
	if l2 != 0 {
		d = i
		goto g
	}
	if i != 0 {
		d = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 41868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104795
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+104387, b+32)
	a = m.M
	goto a
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto k
o:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	aJ = m.G1
	Fn225(m, aJ+41855, aG, aJ+2828)
	a = m.M
	h = 0
	goto c
A:
	S = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= S {
		T = S
		goto B
	}
	A = f
	aG = 1467
	goto o
C:
	Y = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	n = Fn220(m, a9, b+64, 1)
	a = m.M
	if n == 0 {
		p = 1469
		goto b
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[23])))
	c = Fn222(m, n, bb)
	a = m.M
	if c == 0 {
		A = n
		aG = 1469
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
H:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G25
	if bc != bd {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
	e = d
r:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G22
	if be != bf {
		goto J
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
L:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bg = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bh = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[25])))
	if aj == 0 {
		goto M
	}
	al = b + 64
	k = aj
	s = o
	t = j
	am = 2
N:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
O:
	ao = m.Env.PyObject_Vectorcall(m, s, al, am, k)
	a = m.M
	if t == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if ao == 0 {
		goto d
	}
	z = ao
P:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		h = z
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		h = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = z
	goto c
d:
	aD = m.G1
	Fn225(m, aD+41855, 1470, aD+2828)
	a = m.M
	z = 0
	goto P
e:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if g == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
I:
	ad = 0
	ae = m.Env.PyObject_Str(m, d)
	a = m.M
	if ae == ad {
		g = ad
		l = c
		goto e
	}
	e = ae
	goto r
Q:
	g = e
	l = c
	goto e
M:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax <= 1073741823 {
		goto R
	}
	g = e
	l = o
	goto e
J:
	bi = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[25])))
	if ak == H {
		goto Q
	}
	al = b + 68
	k = ak
	s = c
	t = H
	am = -2147483647
	goto N
R:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		g = e
		l = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = e
	l = o
	goto e
}
func Fn540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ba, N, O, i, r, y, P, Q, z, bb, bc, R, S, T int32
	var A, B, C, U, V, D, W, E, bd, X, Y, be, bf, F, Z, G int32
	var aa, ab, bg, bh, l, ac, ad, ae, af, ag, ah, ai, aj, s, ak, t int32
	var bi, bj, bk, j, al, bl, H, bm, n, am, an, bn, bo, bp, ao, c int32
	var bq, ap, br, aq, bs, bt, e, I, bu, u, bv, bw, bx, ar, f, as int32
	var at, au, by, bz, bA, av, o, aw, ax, bB, bC, J, K, ay, az, aA int32
	var aB, p, k, aC, aD, aE, q, aF, aG, aH, aI, aJ, aK, aL, L, aM int32
	var aN, aO, g, h, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, d, aZ int32
	var v, a0, a1, a2, a3, w, bD, bE, bF, x, a4, a5, a6, a7, a8 int32
	var bG int64
	_, _ = bk, bF
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ba = m.G1
	N = 1
	if N < l2 {
		goto v
	}
	O = N
w:
	i = m.Env.PyTuple_FromArray(m, l1+4, O+-1)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto j
	}
	if l2 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
x:
	Q = 1
	if l2 < Q {
		goto z
	}
	z = Q
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto B
	}
	R = 2
	S = l1 + l2<<(uint(R)%32)
	T = z << (uint(R) % 32)
	A = b + 64 + T
	B = 0
C:
	C = B << 2
	U = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto D
	}
	D = A + 4
	W = V
	E = b + 52 + T
E:
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if bd == U {
		goto F
	}
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y != 0 {
		D = D + X
		W = Y
		E = E + X
		goto E
	}
D:
	be = m.G1
	bf = Fn352(m, U, b+64, A, b+56, be+72120)
	a = m.M
	switch bf + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto G
	}
k:
	ab = B + 1
	if ab != r {
		B = ab
		goto C
	}
H:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l2 {
		j = l
		goto d
	}
	ac = (1 - l2) & 7
	if ac == 0 {
		ah = l2
		goto I
	}
	ad = l2
	ae = ac
J:
	if l == 0 {
		goto l
	}
	af = ad + 1
	ag = ae + -1
	if ag != 0 {
		ad = af
		ae = ag
		goto J
	}
	ah = af
I:
	if uint32(l2+6) < 7 {
		j = l
		goto d
	}
	ai = ah + -1
K:
	if l == 0 {
		goto l
	}
	aj = ai + 8
	if aj != 0 {
		ai = aj
		goto K
	}
	j = l
d:
	al = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[5])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bl, H, bm)
	a = m.M
	if n == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		c = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	c = n
m:
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[2])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto M
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, j, ap)
	a = m.M
	e = bs
N:
	I = 0
	if e != 0 {
		goto O
	}
	g = 0
	h = I
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aT = 1496
	if h == 0 {
		d = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		d = aT
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	aW = 1496
	if aV != 0 {
		d = aW
		goto a
	}
	aX = aW
	aY = h
P:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aX
a:
	aZ = m.G1
	Fn225(m, aZ+71986, d, aZ+2828)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	m.G0 = b + 80
	return 0
v:
	O = l2
	goto w
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a8 = m.G1
	Fn225(m, a8+71986, 1494, a8+2828)
	a = m.M
	goto h
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104795
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+104387, b+32)
	a = m.M
	goto c
j:
	if l2 < 1 {
		goto Q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	j = s
	goto d
z:
	z = l2
	goto A
B:
	bg = m.G1
	bh = Fn354(m, l3, b+64, b+52, z, r, bg+72120, 1)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto H
G:
	G = *(*int32)(unsafe.Add(a, uint32(S+C)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
F:
	F = *(*int32)(unsafe.Add(a, uint32(S+C)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, t+104387, b)
	a = m.M
	goto b
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto p
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, an, bo)
	a = m.M
	if bp != 0 {
		goto U
	}
	d = 1495
	goto a
p:
	ao = Fn244(m, H)
	a = m.M
	if ao != 0 {
		c = ao
		goto m
	}
	d = 1495
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	bt = m.Env.PyObject_GetAttr(m, j, ap)
	a = m.M
	e = bt
	goto N
O:
	bu = m.G1
	u = m.Env.PyObject_Repr(m, e)
	a = m.M
	if u == 0 {
		g = e
		h = I
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = m.G25
	if bw == bx {
		f = u
		goto V
	}
	ar = Fn375(m, u, bv)
	a = m.M
	if ar == 0 {
		g = e
		h = I
		goto e
	}
	f = ar
V:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	au = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = Fn442(m, b+64, 3, bA+34, av<<25>>31+int32(uint32(av)>>2)&7)
	a = m.M
	if o == 0 {
		g = 0
		h = f
		goto e
	}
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
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G22
	if bB == bC {
		goto W
	}
	p = c
	k = 0
	aC = b + 60
	aD = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aE = 0
	q = Fn236(m, p, aC, aD, aE)
	a = m.M
	if k == aE {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aL = 1495
	if q == 0 {
		d = aL
		goto a
	}
	L = 0
	Fn273(m, q, L, L, L)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		d = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	aO = 1495
	if aN != 0 {
		d = aO
		goto a
	}
	aX = aO
	aY = q
	goto P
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
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = J
	k = K
	aC = b + 56
	aD = 2
	goto X
}
func Fn541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ba, N, O, i, r, y, P, Q, z, bb, bc, R, S, T int32
	var A, B, C, U, V, D, W, E, bd, X, Y, be, bf, F, Z, G int32
	var aa, ab, bg, bh, l, ac, ad, ae, af, ag, ah, ai, aj, s, ak, t int32
	var bi, bj, bk, j, al, bl, H, bm, n, am, an, bn, bo, bp, ao, c int32
	var bq, ap, br, aq, bs, bt, e, I, bu, u, bv, bw, bx, ar, f, as int32
	var at, au, by, bz, bA, av, o, aw, ax, bB, bC, J, K, ay, az, aA int32
	var aB, p, k, aC, aD, aE, q, aF, aG, aH, aI, aJ, aK, aL, L, aM int32
	var aN, aO, g, h, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, d, aZ int32
	var v, a0, a1, a2, a3, w, bD, bE, bF, x, a4, a5, a6, a7, a8 int32
	var bG int64
	_, _ = bk, bF
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ba = m.G1
	N = 1
	if N < l2 {
		goto v
	}
	O = N
w:
	i = m.Env.PyTuple_FromArray(m, l1+4, O+-1)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto j
	}
	if l2 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
x:
	Q = 1
	if l2 < Q {
		goto z
	}
	z = Q
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto B
	}
	R = 2
	S = l1 + l2<<(uint(R)%32)
	T = z << (uint(R) % 32)
	A = b + 64 + T
	B = 0
C:
	C = B << 2
	U = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto D
	}
	D = A + 4
	W = V
	E = b + 52 + T
E:
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if bd == U {
		goto F
	}
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y != 0 {
		D = D + X
		W = Y
		E = E + X
		goto E
	}
D:
	be = m.G1
	bf = Fn352(m, U, b+64, A, b+56, be+72120)
	a = m.M
	switch bf + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto G
	}
k:
	ab = B + 1
	if ab != r {
		B = ab
		goto C
	}
H:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l2 {
		j = l
		goto d
	}
	ac = (1 - l2) & 7
	if ac == 0 {
		ah = l2
		goto I
	}
	ad = l2
	ae = ac
J:
	if l == 0 {
		goto l
	}
	af = ad + 1
	ag = ae + -1
	if ag != 0 {
		ad = af
		ae = ag
		goto J
	}
	ah = af
I:
	if uint32(l2+6) < 7 {
		j = l
		goto d
	}
	ai = ah + -1
K:
	if l == 0 {
		goto l
	}
	aj = ai + 8
	if aj != 0 {
		ai = aj
		goto K
	}
	j = l
d:
	al = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[5])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bl, H, bm)
	a = m.M
	if n == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		c = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	c = n
m:
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[2])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto M
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, j, ap)
	a = m.M
	e = bs
N:
	I = 0
	if e != 0 {
		goto O
	}
	g = 0
	h = I
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aT = 1508
	if h == 0 {
		d = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		d = aT
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	aW = 1508
	if aV != 0 {
		d = aW
		goto a
	}
	aX = aW
	aY = h
P:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aX
a:
	aZ = m.G1
	Fn225(m, aZ+72012, d, aZ+2828)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	m.G0 = b + 80
	return 0
v:
	O = l2
	goto w
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a8 = m.G1
	Fn225(m, a8+72012, 1506, a8+2828)
	a = m.M
	goto h
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104795
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+104387, b+32)
	a = m.M
	goto c
j:
	if l2 < 1 {
		goto Q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	j = s
	goto d
z:
	z = l2
	goto A
B:
	bg = m.G1
	bh = Fn354(m, l3, b+64, b+52, z, r, bg+72120, 1)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto H
G:
	G = *(*int32)(unsafe.Add(a, uint32(S+C)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
F:
	F = *(*int32)(unsafe.Add(a, uint32(S+C)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, t+104387, b)
	a = m.M
	goto b
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto p
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, an, bo)
	a = m.M
	if bp != 0 {
		goto U
	}
	d = 1507
	goto a
p:
	ao = Fn244(m, H)
	a = m.M
	if ao != 0 {
		c = ao
		goto m
	}
	d = 1507
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	bt = m.Env.PyObject_GetAttr(m, j, ap)
	a = m.M
	e = bt
	goto N
O:
	bu = m.G1
	u = m.Env.PyObject_Repr(m, e)
	a = m.M
	if u == 0 {
		g = e
		h = I
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = m.G25
	if bw == bx {
		f = u
		goto V
	}
	ar = Fn375(m, u, bv)
	a = m.M
	if ar == 0 {
		g = e
		h = I
		goto e
	}
	f = ar
V:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	au = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = Fn442(m, b+64, 3, bA+34, av<<25>>31+int32(uint32(av)>>2)&7)
	a = m.M
	if o == 0 {
		g = 0
		h = f
		goto e
	}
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
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G22
	if bB == bC {
		goto W
	}
	p = c
	k = 0
	aC = b + 60
	aD = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aE = 0
	q = Fn236(m, p, aC, aD, aE)
	a = m.M
	if k == aE {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aL = 1507
	if q == 0 {
		d = aL
		goto a
	}
	L = 0
	Fn273(m, q, L, L, L)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		d = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	aO = 1507
	if aN != 0 {
		d = aO
		goto a
	}
	aX = aO
	aY = q
	goto P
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
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = J
	k = K
	aC = b + 56
	aD = 2
	goto X
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, K, aS, q, L, z, N, A, O, aT, aU, B, P, C, Q int32
	var r, aV, aW, aX, aY, aZ, R, D, E, S, a0, T, U, F, f, g int32
	var a1, a2, a3, a4, V, W, a5, a6, a7, G, a8, k, X, Y, a9, ba int32
	var bb, Z, d, bc, aa, bd, ab, be, bf, c, ac, ad, ae, bg, H, bh int32
	var l, af, ag, bi, bj, bk, ah, e, bl, ai, bm, aj, bn, bo, h, ak int32
	var al, bp, bq, I, J, am, an, ao, ap, n, i, aq, ar, s, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, t, aD, aE, aF, aG, aH, j int32
	var u, aI, aJ, v, aK, aL, o, w, br, bs, bt, x, aM, aN, y, aO int32
	var aP, aQ, p int32
	var bu int64
	_, _ = aX, bt
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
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
	L = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 50276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aQ = m.G1
	Fn557(m, aQ+50264, 43, aQ+1090)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 50276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+104387, b+32)
	a = m.M
	goto c
B:
	o = f + 2
	goto b
C:
	o = f + 3
	goto b
f:
	W = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[32])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if k == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	d = k
m:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[34])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto E
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = be
F:
	if c == 0 {
		t = d
		goto n
	}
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
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bg, H, bh)
	a = m.M
	if l == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		e = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	e = l
p:
	bl = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aj == 0 {
		goto H
	}
	bn = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	h = bn
I:
	if h == 0 {
		t = e
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G22
	if bp == bq {
		goto J
	}
	n = c
	i = 0
	aq = b + 64 | 4
	ar = -2147483645
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	s = Fn587(m, n, aq, ar)
	a = m.M
	if i == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if s == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		j = aA
		goto u
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	j = aC
u:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = j
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		p = j
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = j
	goto e
v:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		o = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto M
	}
	F = T
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 == 0 {
		o = f
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a2 != 0 {
		goto O
	}
	o = f + 1
	goto b
y:
	aY = m.G1
	aZ = Fn638(m, l3, L, b+64, b+56, l2, q, aY+50276)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto v
k:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn638(m, l3, L, b+64, b+56, l2, q, aT+50276)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a4 == 0 {
		goto C
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto N
	}
	goto f
a:
	aH = m.G1
	Fn557(m, aH+50264, 49, aH+1090)
	a = m.M
	j = 0
	goto u
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto T
	}
	a9 = m.G17
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	Z = Fn569(m, G)
	a = m.M
	if Z == 0 {
		goto a
	}
	d = Z
	goto m
E:
	bf = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = bf
	goto F
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
n:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if c == 0 {
		goto a
	}
	goto j
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto U
	}
	bi = m.G17
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ag, bj)
	a = m.M
	if bk == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ah = Fn569(m, H)
	a = m.M
	if ah == 0 {
		goto j
	}
	e = ah
	goto p
H:
	bo = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	h = bo
	goto I
J:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
W:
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
	n = I
	i = J
	aq = b + 64
	ar = 4
	goto K
}
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, K, aS, q, L, z, N, A, O, aT, aU, B, P, C, Q int32
	var r, aV, aW, aX, aY, aZ, R, D, E, S, a0, T, U, F, f, g int32
	var a1, a2, a3, a4, V, W, a5, a6, a7, G, a8, k, X, Y, a9, ba int32
	var bb, Z, d, bc, aa, bd, ab, be, bf, c, ac, ad, ae, bg, H, bh int32
	var l, af, ag, bi, bj, bk, ah, e, bl, ai, bm, aj, bn, bo, h, ak int32
	var al, bp, bq, I, J, am, an, ao, ap, n, i, aq, ar, s, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, t, aD, aE, aF, aG, aH, j int32
	var u, aI, aJ, v, aK, aL, o, w, br, bs, bt, x, aM, aN, y, aO int32
	var aP, aQ, p int32
	var bu int64
	_, _ = aX, bt
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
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
	L = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 52216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aQ = m.G1
	Fn557(m, aQ+52204, 55, aQ+1090)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 52216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+104387, b+32)
	a = m.M
	goto c
B:
	o = f + 2
	goto b
C:
	o = f + 3
	goto b
f:
	W = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[32])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[36])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if k == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	d = k
m:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[37])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto E
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = be
F:
	if c == 0 {
		t = d
		goto n
	}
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
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bg, H, bh)
	a = m.M
	if l == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		e = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	e = l
p:
	bl = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[38])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aj == 0 {
		goto H
	}
	bn = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	h = bn
I:
	if h == 0 {
		t = e
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G22
	if bp == bq {
		goto J
	}
	n = c
	i = 0
	aq = b + 64 | 4
	ar = -2147483645
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	s = Fn587(m, n, aq, ar)
	a = m.M
	if i == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if s == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		j = aA
		goto u
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	j = aC
u:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = j
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		p = j
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = j
	goto e
v:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		o = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto M
	}
	F = T
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 == 0 {
		o = f
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a2 != 0 {
		goto O
	}
	o = f + 1
	goto b
y:
	aY = m.G1
	aZ = Fn638(m, l3, L, b+64, b+56, l2, q, aY+52216)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto v
k:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn638(m, l3, L, b+64, b+56, l2, q, aT+52216)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a4 == 0 {
		goto C
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto N
	}
	goto f
a:
	aH = m.G1
	Fn557(m, aH+52204, 60, aH+1090)
	a = m.M
	j = 0
	goto u
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto T
	}
	a9 = m.G17
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	Z = Fn569(m, G)
	a = m.M
	if Z == 0 {
		goto a
	}
	d = Z
	goto m
E:
	bf = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = bf
	goto F
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
n:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if c == 0 {
		goto a
	}
	goto j
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto U
	}
	bi = m.G17
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ag, bj)
	a = m.M
	if bk == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ah = Fn569(m, H)
	a = m.M
	if ah == 0 {
		goto j
	}
	e = ah
	goto p
H:
	bo = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	h = bo
	goto I
J:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
W:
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
	n = I
	i = J
	aq = b + 64
	ar = 4
	goto K
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, J, aP, s, K, z, L, A, N, aQ, aR, B, O, C, P int32
	var t, aS, aT, aU, aV, aW, Q, D, E, R, aX, S, T, F, l, n int32
	var aY, aZ, a0, a1, U, a2, c, e, a3, V, a4, W, a5, f, X, a6 int32
	var a7, Y, Z, aa, ab, ac, ad, a8, a9, ba, G, ae, H, bb, af, bc int32
	var g, ag, bd, be, ah, ai, aj, ak, al, bf, u, bg, bh, am, bi, h int32
	var an, bj, bk, ao, ap, aq, ar, as, at, o, p, au, av, bl, bm, aw int32
	var ax, ay, az, aA, aB, aC, d, aD, I, aE, i, j, aF, aG, k, v int32
	var aH, aI, q, w, bn, bo, bp, x, aJ, aK, y, aL, aM, aN, r int32
	var bq int64
	_, _ = aU, bp
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	bq = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	K = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49312
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn886(m, aN+49296, 1255, aN+2447)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 49312
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+104387, b+32)
	a = m.M
	goto c
x:
	q = l + 2
	goto b
y:
	q = l + 3
	goto b
f:
	a2 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if e != a3 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	a4 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	W = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	f = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[42])))
	if f == 0 {
		ad = c
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
C:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[43])))
	Y = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), f)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if Y != 0 {
		i = Y
		j = c
		goto g
	}
	ad = 0
B:
	o = 1257
	p = ad
D:
	if p == 0 {
		d = o
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		d = o
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av == 0 {
		aB = o
		aC = p
		goto n
	}
	d = o
a:
	aD = m.G1
	Fn886(m, aD+49296, d, aD+2447)
	a = m.M
	I = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == I {
		k = I
		goto i
	}
	i = I
	j = aE
g:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		k = i
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		k = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		r = k
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		r = k
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		r = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = k
	goto e
o:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto E
	}
	D = l2
	E = b + 56 + l2<<2
	R = Q
F:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if aX == 0 {
		q = D
		goto b
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto F
	}
	F = S
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = F
	n = b + 56 + F<<2
G:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if aY == 0 {
		q = l
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aZ != 0 {
		goto H
	}
	q = l + 1
	goto b
u:
	aV = m.G1
	aW = Fn978(m, l3, K, b+64, b+56, l2, s, aV+49312)
	a = m.M
	if aW < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aQ = m.G1
	aR = Fn978(m, l3, K, b+64, b+56, l2, s, aQ+49312)
	a = m.M
	if aR < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a0 == 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a1 == 0 {
		goto y
	}
	U = l + 4
	if U != 2 {
		l = U
		n = n + 16
		goto G
	}
	goto f
n:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = aB
	goto a
M:
	if H <= 1073741823 {
		goto N
	}
	d = 1259
	goto a
O:
	if 1073741823 < u {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if aw != 0 {
		i = aw
		j = c
		goto g
	}
	d = 1262
	goto a
z:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[45])))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if e != ba {
		goto Q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		H = G
		goto R
	}
	ae = G + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	H = ae
R:
	bb = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	af = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	g = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	if g == 0 {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
S:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[43])))
	ah = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483645), g)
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
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if ah != 0 {
		i = ah
		j = c
		goto g
	}
	d = 1259
	goto a
Q:
	bf = m.G49
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if e != bg {
		goto O
	}
	if 1073741823 < u {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
T:
	bh = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	am = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	h = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[42])))
	if h == 0 {
		at = c
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
V:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[43])))
	ao = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483645), h)
	a = m.M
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
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if ao != 0 {
		i = ao
		j = c
		goto g
	}
	at = 0
U:
	o = 1261
	p = at
	goto D
N:
	az = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = 1259
	if az != 0 {
		d = aA
		goto a
	}
	aB = aA
	aC = c
	goto n
}
func Fn1180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bc, b, bd, O, P, aa, be, bf, k, E, bg, bh, bi, F, ab int32
	var d, ac, ad, bj, bk, l, ae, af, ag, G, bl, bm, bn, ah, ai, aj int32
	var ak, al, bo, bp, bq, br, bs, am, bt, bu, e, an, ao, bv, bw, ap int32
	var aq, ar, bx, Q, H, as, c, by, bz, q, bA, u, R, at, S, au int32
	var av, aw, ax, v, ay, T, U, V, bB, bC, W, az, aA, bD, aB, aC int32
	var bE, bF, w, aD, I, aE, aF, bG, bH, aG, bI, bJ, x, X, aH, aI int32
	var aJ, bK, aK, bL, aL, bM, bN, n, o, aM, aN, bO, aO, bP, aP, bQ int32
	var bR, p, bS, aQ, aR, aS, aT, aU, aV, aW, aX, aY, J, y, K, L int32
	var aZ, a0, z, A, B, a1, a2, a3, a4, a5, i, f, g, a6, Y, r int32
	var s, t, a7, a8, j, h, N, a9, ba, bb, C, D int32
	var bT int64
	_, _, _ = bi, bn, bs
	Z = 0
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	bd = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	if l3 == Z {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 4507
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 104795
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, G+104387, b+16)
	a = m.M
b:
	bb = m.G1
	Fn886(m, bb+4489, 1777, bb+2447)
	a = m.M
	C = 0
	D = b
d:
	m.G0 = D + 80
	return C
c:
	N = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if N == 0 {
		C = j
		D = h
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		C = j
		D = h
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		C = j
		D = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = j
	D = h
	goto d
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if ak == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al != 0 {
		goto A
	}
z:
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = m.G1
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, bp+52717, b)
	a = m.M
	aX = 1778
	aY = 0
B:
	J = aX
	y = l
	K = 0
	L = aY
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	if L == 0 {
		i = J
		f = b
		g = K
		goto a
	}
	z = J
	A = K
	B = L
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		i = z
		f = b
		g = A
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		i = z
		f = b
		g = A
		goto a
	}
	a3 = z
	a4 = A
	a5 = B
C:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	i = a3
	f = b
	g = a4
a:
	a6 = m.G1
	Fn886(m, a6+4489, i, a6+2447)
	a = m.M
	Y = 0
	if g == Y {
		j = Y
		h = f
		goto c
	}
	r = Y
	s = f
	t = g
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		j = r
		h = s
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		j = r
		h = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = r
	h = s
	goto c
D:
	if k == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
g:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
E:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	l = m.Env.PyObject_VectorcallMethod(m, bk, b+72, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if l != 0 {
		goto y
	}
	ag = m.G1
	Fn886(m, ag+4489, 1778, ag+2447)
	a = m.M
	j = 0
	h = b
	goto c
j:
	if l2 != 1 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	d = F
	goto g
k:
	be = m.G1
	bf = Fn978(m, l3, l1+l2<<2, b+72, b+68, l2, O, be+4507)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bf < 0 {
		goto D
	}
	if l2 != 0 {
		d = k
		goto g
	}
	if k != 0 {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 4507
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 104795
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, E+104387, b+48)
	a = m.M
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto k
A:
	am = 0
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[50])))
	e = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l, bu)
	a = m.M
	if e == 0 {
		aX = 1778
		aY = am
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G24
	if bv != bw {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap <= 1073741823 {
		goto I
	}
	c = e
h:
	by = m.G5
	bz = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[51])))
	if c == by {
		goto q
	}
	bA = m.G5
	if q == bA {
		goto q
	}
	if c == q {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if u != R {
		goto J
	}
	v = int32(uint32(u) >> 3)
K:
	if v == 0 {
		goto e
	}
	if v == 1 {
		goto L
	}
	ay = v<<2 + 8
	T = c + ay
	U = v
	V = q + ay
M:
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bB - bC
	if uint32(U) < 2 {
		w = W
		goto r
	}
	az = -4
	if W == 0 {
		T = T + az
		U = U + -1
		V = V + az
		goto M
	}
	w = W
r:
	if w == 0 {
		goto e
	}
	if u&2 != 0 {
		goto N
	}
	aD = w
O:
	I = aD
i:
	aE = int32(uint32(I) >> 31)
P:
	if aE == 0 {
		goto e
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	aG = 1780
	bI = m.G26
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	x = Fn895(m, bJ, b+76, -2147483647)
	a = m.M
	if x == aF {
		i = aG
		f = b
		g = c
		goto a
	}
	X = 0
	Fn934(m, x, X, X, X)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		i = aG
		f = b
		g = c
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	aJ = 1780
	if aI != 0 {
		i = aJ
		f = b
		g = c
		goto a
	}
	a3 = aJ
	a4 = c
	a5 = x
	goto C
s:
	if 1073741823 < Q {
		c = H
		goto h
	}
	as = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		c = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = H
	goto h
H:
	ar = m.Env.PyNumber_Long(m, e)
	a = m.M
	if ar != 0 {
		goto Q
	}
	z = 1778
	A = 0
	B = e
	goto n
I:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	Q = aq
	H = e
	goto s
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bx
	H = ar
	goto s
e:
	bK = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[53])))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aL == 0 {
		goto R
	}
	bM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	n = bM
S:
	if n != 0 {
		goto T
	}
	i = 1781
	f = b
	g = c
	goto a
L:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = bE - bF
	goto r
q:
	aA = 0
	bD = m.Env.PyObject_RichCompare(m, c, q, aA)
	a = m.M
	aB = Fn988(m, bD)
	a = m.M
	if -1 < aB {
		aE = aB
		goto P
	}
	aC = m.G1
	Fn886(m, aC+4489, 1779, aC+2447)
	a = m.M
	r = aA
	s = b
	t = c
	goto f
J:
	at = 3
	S = u & at
	au = R & at
	if !(uint32(S) <= uint32(au)) {
		I = -1
		goto i
	}
	if !(uint32(au) <= uint32(S)) {
		I = 1
		goto i
	}
	av = 3
	aw = int32(uint32(u) >> (uint(av) % 32))
	ax = (aw - int32(uint32(R)>>(uint(av)%32))) * (1 - S)
	if ax != 0 {
		I = ax
		goto i
	}
	v = aw
	goto K
N:
	aD = 0 - w
	goto O
R:
	bN = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	n = bN
	goto S
T:
	o = Fn896(m, n, -1, 1)
	a = m.M
	if o == 0 {
		J = 1781
		y = n
		K = c
		L = am
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[54])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aP == 0 {
		goto U
	}
	bQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, aO)
	a = m.M
	p = bQ
V:
	if p != 0 {
		goto W
	}
	z = 1781
	A = c
	B = o
	goto n
U:
	bR = m.Env.PyObject_GetAttr(m, d, aO)
	a = m.M
	p = bR
	goto V
W:
	bS = m.Env.PyObject_SetItem(m, p, c, o)
	a = m.M
	if !(0 <= bS) {
		J = 1781
		y = p
		K = c
		L = o
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		r = aU
		s = b
		t = c
		goto f
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	r = aW
	s = b
	t = c
	goto f
}
func Fn1935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aS, b, aT, C, D, K, aU, aV, h, u, aW, aX, aY, v, L int32
	var d, N, aZ, E, a0, o, O, w, a1, a2, a3, P, Q, R, a4, a5 int32
	var a6, S, T, e, a7, a8, x, i, U, V, W, X, a9, ba, Y, bb int32
	var F, bc, Z, j, p, q, aa, ab, ac, l, ad, ae, af, ag, ah, ai int32
	var bd, be, aj, ak, al, am, bf, G, bg, r, an, ao, bh, bi, bj, ap int32
	var aq, ar, y, as, at, au, g, bk, bl, H, I, av, aw, ax, ay, s int32
	var az, n, aA, f, aB, aC, aD, aE, bm, bn, bo, bp, aF, aG, aH, aI int32
	var bq, br, aJ, aK, z, A, aL, aM, aN, aO, c, aP, k, B, aQ, aR int32
	var t int32
	var bs int64
	_, _ = aY, a3
	J = 0
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aT = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == J {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 48742
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104795
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, w+104387, b)
	a = m.M
b:
	T = m.G1
	Fn1782(m, T+48711, 762, T+798)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		t = k
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		t = k
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		t = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto c
a:
	aP = m.G1
	Fn1782(m, aP+48711, c, aP+798)
	a = m.M
	k = 0
	goto d
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G22
	if a7 != a8 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
D:
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
E:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ba = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[58])))
	if Y == 0 {
		goto F
	}
	j = Y
	p = x
	q = i
	aa = b + 64
	ab = 2
G:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
H:
	l = m.Env.PyObject_Vectorcall(m, p, aa, ab, j)
	a = m.M
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if l != 0 {
		goto I
	}
	c = 772
	goto a
J:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto o
	}
	a4 = m.G17
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, R, a5)
	a = m.M
	if a6 != 0 {
		goto K
	}
	c = 772
	goto a
L:
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	N = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[56])))
	E = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[57])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if o == 0 {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
	e = o
	goto e
j:
	if l2 != 1 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = v
	goto g
k:
	aU = m.G1
	aV = Fn1884(m, l3, l1+l2<<2, b+64, b+60, l2, C, aU+48742)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV < 0 {
		goto L
	}
	if l2 != 0 {
		d = h
		goto g
	}
	if h != 0 {
		d = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 48742
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+104387, b+32)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto k
o:
	S = Fn1785(m, E)
	a = m.M
	if S != 0 {
		e = S
		goto e
	}
	c = 772
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
p:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	c = aN
	goto a
q:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		c = z
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		c = z
		goto a
	}
	aN = z
	aO = A
	goto p
r:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
	k = d
	goto d
h:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bl = m.G22
	if bk == bl {
		goto O
	}
	s = g
	az = b + 68
	n = 0
	aA = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	f = Fn1776(m, s, az, aA)
	a = m.M
	if n == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if f != 0 {
		goto Q
	}
	c = 773
	goto a
t:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as <= 1073741823 {
		goto R
	}
	c = 772
	goto a
F:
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
	y = x
	goto t
C:
	bb = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[58])))
	if Z == F {
		y = e
		goto t
	}
	j = Z
	p = e
	q = F
	aa = b + 68
	ab = -2147483647
	goto G
I:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[59])))
	aj = m.Env.PyObject_IsInstance(m, l, be)
	a = m.M
	if aj == -1 {
		z = 771
		A = l
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto v
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if aj != 0 {
		goto r
	}
	am = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[56])))
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[60])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if r == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		g = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	g = r
	goto h
S:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto w
	}
	bh = m.G17
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ao, bi)
	a = m.M
	if bj != 0 {
		goto T
	}
	c = 773
	goto a
w:
	ap = Fn1785(m, G)
	a = m.M
	if ap != 0 {
		g = ap
		goto h
	}
	c = 773
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
R:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	au = 772
	if at != 0 {
		c = au
		goto a
	}
	aN = au
	aO = y
	goto p
O:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
V:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	s = H
	az = b + 64
	n = I
	aA = 2
	goto P
Q:
	bm = m.G12
	if f == bm {
		goto y
	}
	bn = m.G11
	if f == bn {
		goto y
	}
	bo = m.G5
	if f != bo {
		goto W
	}
y:
	bp = m.G12
	aG = base.B2i32(f == bp)
X:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if aG == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[59])))
	aJ = Fn1776(m, br, b+68, -2147483647)
	a = m.M
	if aJ != 0 {
		k = aJ
		goto d
	}
	c = 774
	goto a
W:
	aF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aF {
		aG = aF
		goto X
	}
	z = 773
	A = f
	goto q
}
func Fn1940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, h, f, a7, a8, T, a9, ba, bb, s, U, bc, bd, be, V, W int32
	var E, F, bf, X, Y, b, y, z, G, bg, bh, H, Z, A, aa, ab int32
	var ac, bi, I, bj, t, ad, ae, bk, bl, bm, af, j, bn, bo, J, K int32
	var ag, ah, ai, aj, u, ak, al, p, bp, i, am, an, ao, ap, aq, q int32
	var bq, br, bs, bt, ar, as, at, au, av, aw, ax, ay, az, bu, aA, L int32
	var bv, aB, bw, bx, k, o, aC, by, N, bz, v, aD, aE, bA, bB, bC int32
	var aF, l, bD, aG, bE, aH, bF, bG, r, aI, aJ, aK, aL, aM, aN, bH int32
	var w, aO, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, B, aP, bR, aQ, aR int32
	var O, bS, P, x, aS, aT, bT, Q, aU, bU, bV, aV, C, aW, aX, aY int32
	var c, d, g, e, aZ, a0, a1, a2, a3, a4, n, R, bW, a5, D, S int32
	_, _ = be, bK
	a6 = m.G0
	h = a6 - 32
	m.G0 = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a7 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		S = 0
	}
k:
	m.G0 = h + 32
	return S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1795(m, l0)
	a = m.M
	S = D
	goto k
b:
	R = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW == R {
		D = R
		goto d
	}
	a5 = m.G1
	Fn1906(m)
	a = m.M
	Fn1782(m, a5+29050, n, a5+798)
	a = m.M
	D = R
	goto d
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if c == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if e == 0 {
		n = d
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		n = d
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		n = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = d
	goto b
g:
	z = y
	G = y << 2
C:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg <= z {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bh+G)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
E:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	if A == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	ac = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[56])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[61])))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bi, I, bj)
	a = m.M
	if t == 0 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		j = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ad + 1
	j = t
m:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bo = m.G22
	if bn == bo {
		goto G
	}
	u = j
	ak = -2147483647
	al = h + 28
	p = 0
H:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = p
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bp
	i = Fn1776(m, u, al, ak)
	a = m.M
	if p == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aq = 886
	q = 0
	if i != 0 {
		goto I
	}
	c = 0
	d = aq
	g = b
	e = q
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	if l2 == F {
		goto J
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = E
	y = bf
	goto g
A:
	a8 = m.G5
	if l2 == a8 {
		goto K
	}
	T = 884
	if l2 == 0 {
		n = T
		goto b
	}
	a9 = m.G1
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+29677)
	a = m.M
	n = T
	goto b
K:
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = U + 99464
		bc = m.G35
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		be = m.Env.PyErr_Format(m, bd, U+5851, h)
		a = m.M
		n = 885
		goto b
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		b = s
		y = V
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	b = s
	y = V
	goto g
J:
	X = 884
	Y = 0
	if E == Y {
		n = X
		goto b
	}
	c = F
	d = X
	g = E
	e = Y
	goto a
o:
	aY = 0
	c = aY
	d = 886
	g = b
	e = aY
	goto a
p:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ax == 0 {
		goto e
	}
	bu = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[62])))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aB == 0 {
		goto L
	}
	bw = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, L, aA)
	a = m.M
	k = bw
M:
	o = 890
	if k != 0 {
		goto N
	}
	c = 0
	d = o
	g = b
	e = q
	goto a
D:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		D = au
		goto d
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	D = aw
	goto d
F:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto O
	}
	bk = m.G17
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ae, bl)
	a = m.M
	if bm == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	af = Fn1785(m, I)
	a = m.M
	if af == 0 {
		goto o
	}
	j = af
	goto m
G:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
P:
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	u = J
	ak = 2
	al = h + 24
	p = K
	goto H
I:
	bq = m.G12
	if i == bq {
		goto t
	}
	br = m.G11
	if i == br {
		goto t
	}
	bs = m.G5
	if i != bs {
		goto R
	}
t:
	bt = m.G12
	ax = base.B2i32(i == bt)
	goto p
R:
	ar = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ar {
		ax = ar
		goto p
	}
	c = i
	d = aq
	g = b
	e = 0
	goto a
e:
	z = z + 1
	G = G + 4
	goto C
L:
	bx = m.Env.PyObject_GetAttr(m, L, aA)
	a = m.M
	k = bx
	goto M
N:
	aC = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[56])))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[63])))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, by, N, bz)
	a = m.M
	if v == 0 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		l = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	l = v
u:
	bD = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[64])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aH == 0 {
		goto T
	}
	bF = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l, aG)
	a = m.M
	r = bF
U:
	if r != 0 {
		goto V
	}
	c = k
	d = o
	g = b
	e = l
	goto a
S:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto W
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aE, bB)
	a = m.M
	if bC == 0 {
		c = k
		d = o
		g = b
		e = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aF = Fn1785(m, N)
	a = m.M
	if aF == 0 {
		c = k
		d = o
		g = b
		e = q
		goto a
	}
	l = aF
	goto u
T:
	bG = m.Env.PyObject_GetAttr(m, l, aG)
	a = m.M
	r = bG
	goto U
V:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if k == r {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if w != 0 {
		goto X
	}
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aO + 13434
	bI = m.G14
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aO+50000, h+16)
	a = m.M
	c = 0
	d = o
	g = b
	e = q
	goto a
c:
	bT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[65])))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		aV = Q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[65])))
	aV = bV
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = aV
	goto k
X:
	bL = m.G5
	if w == bL {
		bM = m.G1
		bN = m.G13
		bO = *(*int32)(unsafe.Add(a, uint32(bN)))
		m.Env.PyErr_SetString(m, bO, bM+52554)
		a = m.M
		c = 0
		d = o
		g = b
		e = q
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bP == 0 {
		goto Z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	B = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if aP < 1073741824 {
		goto aa
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bR != B {
		goto e
	}
	goto c
y:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 1073741823 < P {
		goto z
	}
	aT = P + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	if aS == x {
		goto c
	}
	goto e
Z:
	aR = 0
	O = Fn1882(m, w, aR)
	a = m.M
	if O != 0 {
		goto ab
	}
	c = 0
	d = o
	g = b
	e = aR
	goto a
aa:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	P = aQ
	x = B
	goto y
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bS
	x = O
	goto y
z:
	if aS != x {
		goto e
	}
	goto c
	goto c
}
func Fn2129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aK, b, aL, B, C, L, aM, aN, i, r, aO, aP, aQ, s, N int32
	var D, O, aR, E, aS, l, P, t, aT, aU, aV, Q, R, S, aW, aX int32
	var aY, T, e, aZ, U, a0, V, a1, a2, d, u, W, a3, a4, n, a5 int32
	var a6, F, G, X, Y, Z, aa, k, o, ab, ac, c, ad, ae, af, ag int32
	var ah, ai, aj, ak, a7, a8, f, al, am, a9, ba, bb, bc, an, ao, ap int32
	var aq, ar, as, at, au, av, H, bd, aw, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, v, j, bp, bq, w, ax, ay, az, aA, g, aB, aC int32
	var x, y, aD, aE, p, aF, br, z, I, J, aG, h, A, aH, aI, aJ int32
	var q int32
	var bs int64
	_, _ = aQ, aV
	K = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aL = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == K {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 19342
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, t+104387, b)
	a = m.M
a:
	aJ = m.G1
	Fn2077(m, aJ+19306, 51, aJ+2055)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A == 0 {
		q = h
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		q = h
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = h
	goto e
l:
	if 1073741823 < I {
		h = z
		goto c
	}
	aG = I + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		h = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	h = z
	goto c
d:
	aF = m.G1
	Fn2077(m, aF+19306, p, aF+2055)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 0
	I = br
	J = c
	goto l
m:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		p = x
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		p = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = x
	goto d
n:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if at != 0 {
		goto C
	}
	g = c
f:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		h = g
		goto c
	}
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	z = g
	I = aC
	J = g
	goto l
p:
	h = 0
	goto c
D:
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
	as = m.G1
	Fn2077(m, as+19306, 53, as+2055)
	a = m.M
	goto p
b:
	ap = m.G1
	Fn2077(m, ap+19306, 53, ap+2055)
	a = m.M
	goto p
g:
	aZ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[69])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if V == 0 {
		goto E
	}
	a1 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	d = a1
F:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto G
	}
	if 1073741823 < u {
		goto r
	}
	W = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[70])))
	n = m.Env.PyUnicode_Join(m, a4, D)
	a = m.M
	if n == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G22
	if a5 == a6 {
		goto H
	}
	k = 0
	o = d
	ab = b + 60
	ac = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn2080(m, o, ab, ac)
	a = m.M
	if k == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if c == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
J:
	ak = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, a8, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if f != 0 {
		goto K
	}
	p = 54
	goto d
L:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto M
	}
	aW = m.G17
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, S, aX)
	a = m.M
	if aY == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	T = Fn2079(m, E)
	a = m.M
	if T == 0 {
		goto b
	}
	e = T
	goto g
N:
	if i == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	O = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[67])))
	E = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[68])))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aR, E, aS)
	a = m.M
	if l == 0 {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	e = l
	goto g
j:
	if l2 != 1 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	D = s
	goto i
k:
	aM = m.G1
	aN = Fn2118(m, l3, l1+l2<<2, b+56, b+52, l2, B, aM+19342)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < 0 {
		goto N
	}
	if l2 != 0 {
		D = i
		goto i
	}
	if i != 0 {
		D = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 19342
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104795
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, r+104387, b+32)
	a = m.M
	goto a
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	goto k
E:
	a2 = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	d = a2
	goto F
G:
	if 1073741823 < u {
		goto b
	}
	ao = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
H:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
R:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	k = G
	o = F
	ab = b + 56
	ac = 2
	goto I
K:
	a9 = m.G12
	if f == a9 {
		goto w
	}
	ba = m.G11
	if f == ba {
		goto w
	}
	bb = m.G5
	if f != bb {
		goto S
	}
w:
	bc = m.G12
	at = base.B2i32(f == bc)
	goto n
S:
	an = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= an {
		at = an
		goto n
	}
	x = 54
	y = f
	goto m
C:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G25
	if H != bd {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		j = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	j = c
x:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[73])))
	w = m.Env.PyUnicode_Concat(m, bq, j)
	a = m.M
	if w != 0 {
		goto U
	}
	x = 58
	y = j
	goto m
T:
	be = m.G24
	if H != be {
		goto V
	}
	bf = m.G24
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = bh
y:
	if v != 0 {
		j = v
		goto x
	}
	p = 58
	goto d
V:
	bi = m.G23
	if H == bi {
		bj = m.G23
		bk = *(*int32)(unsafe.Add(a, uint32(bj)+44))
		bl = m.T0[bk].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		v = bl
		goto y
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[74])))
	bo = m.Env.PyObject_Format(m, c, bn)
	a = m.M
	v = bo
	goto y
U:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		g = w
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		g = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = w
	goto f
}
func Fn2798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, R, aU, t, S, B, T, C, U, aV, aW, D, V, E, W int32
	var u, aX, aY, aZ, a0, a1, X, F, G, Y, a2, Z, aa, H, o, p int32
	var a3, a4, a5, a6, ab, I, i, ac, a7, ad, a8, ae, a9, ba, c, af int32
	var ag, ah, bb, bc, j, ai, J, aj, ak, al, am, an, bd, be, bf, bg int32
	var f, g, bh, bi, K, L, ao, ap, aq, ar, h, as, at, k, N, bj int32
	var bk, l, au, q, av, aw, ax, ay, bl, O, az, bm, aA, bn, aB, aC int32
	var aD, aE, bo, aF, bp, aG, bq, aH, br, d, e, aI, bs, v, P, Q int32
	var aJ, n, w, aK, aL, x, aM, aN, r, y, bt, bu, bv, z, aO, aP int32
	var A, aQ, aR, aS, s int32
	var bw int64
	_, _ = aZ, bv
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto k
	}
	S = l1 + l2<<2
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 49277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+104387, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aS = m.G1
	Fn2460(m, aS+49226, 1025, aS+2690)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 49277
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+104387, b+32)
	a = m.M
	goto c
w:
	r = o + 2
	goto b
x:
	r = o + 3
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
y:
	a7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[77])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ae == 0 {
		goto z
	}
	a9 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, I, ad)
	a = m.M
	c = a9
A:
	af = 1026
	if c == 0 {
		d = i
		e = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
B:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto h
	}
	J = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		ak = J
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj
C:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if j == 0 {
		d = i
		e = af
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	bd = m.G5
	if j != bd {
		goto D
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[79])))
	bg = m.G5
	f = 1028
	g = Fn2441(m, bf)
	a = m.M
	if g == 0 {
		d = bg
		e = f
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G22
	if bh == bi {
		goto E
	}
	h = g
	as = -2147483647
	at = b + 68
	k = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	N = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[82])))
	if l == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
H:
	q = m.Env.PyObject_Vectorcall(m, h, at, as, l)
	a = m.M
	Fn2410(m, k)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bl = m.G5
	if q == 0 {
		d = bl
		e = f
		goto a
	}
	O = 0
	Fn2495(m, q, O, O, O)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = m.G5
	if 1073741823 < az {
		d = bm
		e = f
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	bn = m.G5
	if aA == 0 {
		aH = q
		goto p
	}
	d = bn
	e = f
a:
	aI = m.G1
	Fn2460(m, aI+49226, e, aI+2690)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 0
	P = bs
	Q = d
I:
	if 1073741823 < P {
		n = v
		goto i
	}
	aJ = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	if aJ != 0 {
		n = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	n = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = n
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		s = n
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = n
	goto e
q:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto J
	}
	F = l2
	G = b + 56 + l2<<2
	Y = X
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a2 == 0 {
		r = F
		goto b
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto K
	}
	H = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = H
	p = b + 56 + H<<2
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a3 == 0 {
		r = o
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a4 != 0 {
		goto M
	}
	r = o + 1
	goto b
t:
	a0 = m.G1
	a1 = Fn2662(m, l3, S, b+64, b+56, l2, t, a0+49277)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto q
k:
	if l2 != 2 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aV = m.G1
	aW = Fn2662(m, l3, S, b+64, b+56, l2, t, aV+49277)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a6 == 0 {
		goto x
	}
	ab = o + 4
	if ab != 2 {
		o = ab
		p = p + 16
		goto L
	}
	goto f
z:
	ba = m.Env.PyObject_GetAttr(m, I, ad)
	a = m.M
	c = ba
	goto A
p:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	br = m.G5
	d = br
	e = f
	goto a
G:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bo = m.G5
	if k == 0 {
		d = bo
		e = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	bp = m.G5
	if 1073741823 < aF {
		d = bp
		e = f
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	bq = m.G5
	if aG != 0 {
		d = bq
		e = f
		goto a
	}
	aH = k
	goto p
D:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		n = j
		goto i
	}
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	v = j
	P = aC
	Q = j
	goto I
E:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
R:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	h = K
	as = 2
	at = b + 64
	k = L
	goto F
}
func Fn2845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, J, aN, q, K, z, L, A, N, aO, aP, B, O, C, P int32
	var r, aQ, aR, aS, aT, aU, Q, D, E, R, aV, S, T, F, g, h int32
	var aW, aX, aY, aZ, U, a0, c, V, a1, a2, j, W, X, Y, a3, G int32
	var a4, k, Z, aa, a5, a6, a7, ab, e, a8, ac, a9, ad, ba, bb, d int32
	var s, ae, af, bc, bd, l, ag, ah, be, bf, H, I, ai, aj, ak, al int32
	var n, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var t, aA, aB, aC, f, u, aD, aE, v, aF, aG, o, w, bg, bh, bi int32
	var x, aH, aI, y, aJ, aK, aL, p int32
	var bj int64
	_, _ = aS, bi
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 68858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aL = m.G1
	Fn2460(m, aL+68807, 1921, aL+2690)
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
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 68858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+104387, b+32)
	a = m.M
	goto c
y:
	o = g + 2
	goto b
z:
	o = g + 3
	goto b
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		goto B
	}
	Y = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[86])))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[87])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, G, a4)
	a = m.M
	if k == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		e = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	e = k
n:
	a8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[88])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ad == 0 {
		goto D
	}
	ba = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	d = ba
E:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto F
	}
	if 1073741823 < s {
		goto o
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if l == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G22
	if be == bf {
		goto I
	}
	n = d
	am = b + 60
	i = 0
	an = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ao = Fn2447(m, n, am, an)
	a = m.M
	if i == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if ao == 0 {
		goto a
	}
	t = ao
K:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		f = t
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		f = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = f
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		p = f
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
M:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV == 0 {
		o = D
		goto b
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto M
	}
	F = S
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = F
	h = b + 72 + F<<2
N:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW == 0 {
		o = g
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aX != 0 {
		goto O
	}
	o = g + 1
	goto b
v:
	aT = m.G1
	aU = Fn2662(m, l3, K, b+56, b+72, l2, q, aT+68858)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aO = m.G1
	aP = Fn2662(m, l3, K, b+56, b+72, l2, q, aO+68858)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
O:
	aY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aZ == 0 {
		goto z
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto N
	}
	goto f
B:
	aC = m.G1
	Fn2460(m, aC+68807, 1923, aC+2690)
	a = m.M
	f = 0
	goto i
a:
	az = m.G1
	Fn2460(m, az+68807, 1925, az+2690)
	a = m.M
	t = 0
	goto K
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto T
	}
	a5 = m.G17
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, aa, a6)
	a = m.M
	if a7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn2463(m, G)
	a = m.M
	if ab == 0 {
		goto a
	}
	e = ab
	goto n
D:
	bb = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	d = bb
	goto E
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto a
H:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	ay = d
	goto t
F:
	if 1073741823 < s {
		goto a
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av == 0 {
		ay = e
		goto t
	}
	goto a
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
V:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	n = H
	am = b + 56
	i = I
	an = 2
	goto J
}
func Fn5025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, O, q, P, y, Q, z, R, A, S, aQ, aR, B, T int32
	var C, U, D, V, r, aS, aT, aU, aV, aW, W, X, E, F, aX, G int32
	var H, h, i, aY, aZ, a0, a1, Y, a2, Z, n, j, e, a3, aa, a4 int32
	var a5, ab, ac, f, a6, a7, a8, ad, ae, af, s, I, a9, ba, bb, ag int32
	var ah, bc, bd, c, ai, aj, k, J, ak, K, al, be, g, am, bf, bg int32
	var t, an, ao, ap, aq, ar, as, at, au, av, aw, ax, L, ay, az, aA int32
	var d, aB, l, aC, aD, aE, aF, aG, aH, o, u, bh, bi, bj, v, aI int32
	var aJ, w, aK, aL, x, aM, aN, aO, p int32
	var bk, bl int64
	_, _ = aU, bj
	N = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == N {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto j
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, r+104387, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aO = m.G1
	Fn4974(m, aO+75515, 113, aO+960)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+104387, b+32)
	a = m.M
	goto c
y:
	o = i + 2
	goto b
z:
	o = i + 3
	goto b
A:
	o = l2 + F
	goto b
f:
	a2 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[92])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if aa == 0 {
		goto B
	}
	a4 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, e, Z, j)
	a = m.M
	ab = a4
C:
	ac = 0
	if ac <= ab {
		goto D
	}
	d = 114
a:
	aB = m.G1
	Fn4974(m, aB+75515, d, aB+960)
	a = m.M
	l = ac
m:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if j == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if n == 0 {
		p = l
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		p = l
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		p = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = l
	goto e
o:
	W = 3
	X = l2 & W
	if X == W {
		H = l2
		goto E
	}
	E = b + 80 + l2<<2
	F = 0
F:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if aX == 0 {
		goto A
	}
	G = F + 1
	if X^G != 3 {
		E = E + 4
		F = G
		goto F
	}
	H = l2 + G
E:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + H<<2
	i = H
G:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY == 0 {
		o = i
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aZ != 0 {
		goto H
	}
	o = i + 1
	goto b
v:
	aV = m.G1
	aW = Fn5019(m, l3, P, b+64, b+80, l2, q, aV+77019)
	a = m.M
	if aW < 0 {
		goto c
	}
	goto o
j:
	if l2 != 3 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aQ = m.G1
	aR = Fn5019(m, l3, P, b+64, b+80, l2, q, aQ+77019)
	a = m.M
	if aR < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto k
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto l
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a1 == 0 {
		goto z
	}
	Y = i + 4
	if Y != 3 {
		h = h + 16
		i = Y
		goto G
	}
	goto f
B:
	a5 = m.Env.PyObject_SetAttr(m, e, Z, j)
	a = m.M
	ab = a5
	goto C
D:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		a6 = m.G1
		a7 = m.G6
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
		m.Env.PyErr_SetString(m, a8, a6+40175)
		a = m.M
		d = 115
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ae = b + 68
	af = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[93])))
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[94])))
	if I != a9 {
		goto P
	}
	ag = 24
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(s+ag)))
	if ah == 0 {
		goto p
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, ae, -2147483646, 0)
	a = m.M
	c = bc
R:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	k = 115
	if c == 0 {
		d = k
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		K = J
		goto S
	}
	ak = J + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	K = ak
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	al = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	g = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[96])))
	if g == 0 {
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
U:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[97])))
	t = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483647), g)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if t == 0 {
		d = k
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		l = av
		goto m
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	l = ax
	goto m
p:
	bd = m.Env.PyObject_VectorcallDict(m, s, ae, int32(-2147483646), int32(0))
	a = m.M
	c = bd
	goto R
P:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if ba&8 == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ag = bb
	goto Q
T:
	if 1073741823 < K {
		d = k
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		az = L
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		d = k
		goto a
	}
	az = ay
V:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto a
}
func Fn5133(m *base.Module, l0 int32) {
	a := m.M
	var a1, a2, a3, a4, a5, a6, a7, b, K, L, c, N, O, d, P, Q int32
	var e, R, S, f, T, U, g, V, W, h, X, Y, i, Z, aa, j int32
	var ab, ac, k, ad, ae, l, af, ag, n, ah, ai, o, aj, ak, p, al int32
	var am, q, an, ao, r, ap, aq, s, ar, as, t, at, au, u, av, aw int32
	var v, ax, ay, w, az, aA, x, aB, aC, y, aD, aE, z, aF, aG, A int32
	var aH, aI, B, aJ, aK, C, aL, aM, D, aN, aO, E, aP, aQ, F, aR int32
	var aS, G, aT, aU, H, aV, aW, I, aX, aY, J, aZ, a0, a8, a9 int32
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+196))
	if a2 == 0 {
		goto a
	}
	a3 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a3 != 0 {
		goto a
	}
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if a6 != a4+2683 {
		goto a
	}
	a7 = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if a7 != 0 {
		goto J
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+160))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
J:
	return
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a3, b, a4, O, P, Z, Q, a5, a6, p, B, a7, a8, a9, C int32
	var aa, f, g, D, ba, bb, bc, ab, ac, bd, ad, be, ae, bf, bg, q int32
	var E, af, bh, bi, bj, ag, ah, bk, ai, bl, aj, bm, bn, r, ak, bo int32
	var bp, bq, al, am, F, j, an, br, R, bs, x, ao, ap, bt, bu, bv int32
	var aq, d, ar, bw, bx, as, at, au, G, by, av, bz, H, S, I, J int32
	var aw, K, c, y, i, e, bA, bB, ax, bC, T, ay, U, az, aA, V int32
	var W, aB, aC, bD, bE, bF, aD, aE, aF, aG, aH, bG, bH, bI, aI, aJ int32
	var L, h, aK, aL, bJ, bK, bL, aM, bM, bN, s, bO, aN, aO, aP, u int32
	var v, w, aQ, X, k, l, n, o, aR, aS, aT, aU, aV, aW, aX, aY int32
	var z, aZ, t, N, a0, a1, a2, A int32
	var bP int64
	_, _ = a9, bc
	Y = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	a4 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == Y {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto a
	}
	if O == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 7936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 104795
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, D+104387, b)
	a = m.M
a:
	a2 = m.G1
	Fn5078(m, a2+7910, 978, a2+1639)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		A = t
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		A = t
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		A = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = t
	goto d
b:
	aZ = m.G1
	Fn5078(m, aZ+7910, z, aZ+1639)
	a = m.M
	t = 0
	goto e
D:
	bd = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[99])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ae == 0 {
		goto E
	}
	bf = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	q = bf
F:
	E = 988
	if q == 0 {
		aQ = E
		goto r
	}
	af = 0
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[99])))
	bj = m.Env.PyDict_SetItem(m, g, bi, q)
	a = m.M
	if af <= bj {
		goto G
	}
	k = af
	l = 0
	n = E
	o = q
f:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if o == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		z = n
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		z = n
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		z = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = n
	goto b
H:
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
j:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto D
	}
	z = 988
	goto b
p:
	if l2 != 1 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	f = C
	goto j
q:
	Q = 0
	a5 = m.G1
	a6 = Fn5203(m, l3, l1+l2<<2, b+64, Q, b+76, l2, O, a5+7936, Q)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a6 < Q {
		goto H
	}
	if l2 != 0 {
		f = p
		goto j
	}
	if p != 0 {
		f = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 7936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 104795
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+104387, b+32)
	a = m.M
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
E:
	bg = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	q = bg
	goto F
r:
	X = 0
	k = X
	l = X
	n = aQ
	o = X
	goto f
G:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bk = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[100])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aj == 0 {
		goto K
	}
	bm = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	r = bm
L:
	if r != 0 {
		goto M
	}
	aQ = 989
	goto r
K:
	bn = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	r = bn
	goto L
M:
	ak = 0
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[100])))
	bq = m.Env.PyDict_SetItem(m, g, bp, r)
	a = m.M
	if !(ak <= bq) {
		k = ak
		l = 0
		n = E
		o = r
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	F = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == F {
		goto k
	}
	an = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[101])))
	R = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
	bs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, br, R, bs)
	a = m.M
	if x == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		d = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	d = x
v:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G37
	if ar == bw {
		goto O
	}
	bx = m.G32
	if ar != bx {
		goto P
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto Q
	}
	K = 0
	c = d
	y = 0
l:
	i = K
	e = 0
m:
	if y != 0 {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G37
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA != bB {
		goto S
	}
	if ax <= i {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bC+i<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if ay < 1073741824 {
		aA = ay
		V = T
		goto w
	}
	W = T
x:
	L = i + 1
	h = W
T:
	if e == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if bK&16 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aM == 0 {
		goto y
	}
	bM = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	s = bM
U:
	if s != 0 {
		goto V
	}
	u = 0
	v = h
	w = c
c:
	Fn5034(m, v)
	a = m.M
	k = u
	l = w
	n = 990
	o = j
	goto f
k:
	aP = 0
	u = aP
	v = F
	w = aP
	goto c
N:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto W
	}
	bt = m.G17
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ap, bu)
	a = m.M
	if bv == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aq = Fn5081(m, R)
	a = m.M
	if aq == 0 {
		goto k
	}
	d = aq
	goto v
z:
	if 1073741823 < S {
		K = H
		c = I
		y = J
		goto l
	}
	aw = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		K = H
		c = I
		y = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = H
	c = I
	y = J
	goto l
P:
	G = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if G != 0 {
		goto X
	}
	u = d
	v = F
	w = 0
	goto c
Q:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = 0
	H = au
	S = at
	I = d
	J = au
	goto z
X:
	by = *(*int32)(unsafe.Add(a, uint32(G)+4))
	av = *(*int32)(unsafe.Add(a, uint32(by)+112))
	if av == 0 {
		u = d
		v = F
		w = G
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	H = -1
	S = bz
	I = G
	J = av
	goto z
g:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if e == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aH = 0
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[103])))
	bI = m.Env.PyDict_SetItem(m, g, bH, j)
	a = m.M
	if aH <= bI {
		goto Y
	}
	k = aH
	l = 0
	n = E
	o = j
	goto f
R:
	aB = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aB != 0 {
		L = i
		h = aB
		goto T
	}
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto g
	}
	bD = m.G27
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = Fn5101(m, aC, bE)
	a = m.M
	if bF != 0 {
		goto Z
	}
	u = 0
	v = e
	w = c
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
	W = V
	goto x
S:
	if ax <= i {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		W = U
		goto x
	}
	aA = az
	V = U
	goto w
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		t = g
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		t = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = g
	goto e
y:
	bN = m.Env.PyObject_GetAttr(m, f, h)
	a = m.M
	s = bN
	goto U
V:
	bO = m.Env.PyDict_SetItem(m, j, h, s)
	a = m.M
	if bO != 0 {
		u = s
		v = h
		w = c
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		i = L
		e = h
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		i = L
		e = h
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = L
	e = h
	goto m
}
func Fn5833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aQ, b, Q, p, R, z, S, A, T, B, U, aR, aS, C, V int32
	var D, W, E, X, q, aT, aU, aV, aW, aX, Y, Z, F, G, aY, H int32
	var I, f, g, aZ, a0, a1, a2, aa, ab, d, a3, J, a4, i, ac, ad int32
	var a5, a6, a7, ae, c, K, a8, af, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, r, ag, e, bk, bl, j, k, ah, ai, aj, ak, al, am int32
	var bm, bn, L, N, an, ao, ap, aq, l, h, ar, as, n, at, au, av int32
	var aw, ax, ay, O, az, aA, aB, aC, s, aD, aE, t, aF, aG, u, aH int32
	var aI, o, v, bo, bp, bq, w, aJ, aK, x, aL, aM, y, aN, aO, aP int32
	var br, bs int64
	_, _ = aV, bq
	P = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == P {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 64480
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, q+104387, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aP = m.G1
	Fn5516(m, aP+64440, 2665, aP+2659)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 64480
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21106
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+104387, b+32)
	a = m.M
	goto c
B:
	o = g + 2
	goto b
C:
	o = g + 3
	goto b
D:
	o = l2 + G
	goto b
f:
	ab = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[106])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if i == 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		c = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	c = i
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G25
	if K != a8 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	e = d
p:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[108])))
	j = m.Env.PyUnicode_Concat(m, bl, e)
	a = m.M
	if j != 0 {
		goto G
	}
	k = e
H:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if k == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak == 0 {
		aB = k
		goto r
	}
a:
	aC = m.G1
	Fn5516(m, aC+64440, 2666, aC+2659)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
s:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		I = l2
		goto I
	}
	F = b + 80 + l2<<2
	G = 0
J:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY == 0 {
		goto D
	}
	H = G + 1
	if Z^H != 3 {
		F = F + 4
		G = H
		goto J
	}
	I = l2 + H
I:
	if uint32(l2) < 3 {
		goto f
	}
	f = b + 80 + I<<2
	g = I
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ == 0 {
		o = g
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a0 != 0 {
		goto L
	}
	o = g + 1
	goto b
y:
	aW = m.G1
	aX = Fn5653(m, l3, R, b+64, b+80, l2, p, aW+64480)
	a = m.M
	if aX < 0 {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	aR = m.G1
	aS = Fn5653(m, l3, R, b+64, b+80, l2, p, aR+64480)
	a = m.M
	if aS < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a1 == 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if a2 == 0 {
		goto C
	}
	aa = g + 4
	if aa != 3 {
		f = f + 16
		g = aa
		goto K
	}
	goto f
E:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto S
	}
	a5 = m.G17
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ae = Fn5519(m, J)
	a = m.M
	if ae == 0 {
		goto a
	}
	c = ae
	goto o
r:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto a
G:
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
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G22
	if bm == bn {
		goto T
	}
	l = c
	h = 0
	ar = b + 68
	as = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = Fn5509(m, l, ar, as)
	a = m.M
	if h == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if n == 0 {
		goto a
	}
	O = 0
	Fn5551(m, n, O, O, O)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto a
	}
	aB = n
	goto r
F:
	a9 = m.G24
	if K != a9 {
		goto V
	}
	ba = m.G24
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+44))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = bc
w:
	ag = 0
	if r == ag {
		k = ag
		goto H
	}
	e = r
	goto p
V:
	bd = m.G23
	if K == bd {
		be = m.G23
		bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
		bg = m.T0[bf].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = bg
		goto w
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	bj = m.Env.PyObject_Format(m, d, bi)
	a = m.M
	r = bj
	goto w
T:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
X:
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
	l = L
	h = N
	ar = b + 64
	as = 2
	goto U
}
func Fn5835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aP, b, R, n, S, B, T, C, U, D, V, aQ, aR, E, W int32
	var F, X, G, Y, o, aS, aT, aU, aV, aW, Z, aa, H, I, aX, J int32
	var K, i, j, aY, aZ, a0, a1, ab, a2, ac, f, d, L, a3, ad, a4 int32
	var a5, g, ae, N, af, ag, ah, ai, aj, ak, O, a6, al, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, p, am, an, c, P, bi, ao, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, q, e, ap, bu, bv, aq int32
	var bw, bx, ar, as, at, au, av, aw, r, s, t, ax, ay, az, aA, aB int32
	var h, u, aC, aD, v, aE, aF, w, aG, aH, k, x, by, bz, bA, y int32
	var aI, aJ, z, aK, aL, A, aM, aN, aO, l int32
	var bB, bC int64
	_, _ = aU, bA
	Q = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	R = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	if l3 == Q {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto m
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, o+104387, b)
	a = m.M
c:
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
	Fn5516(m, aO+53132, 2674, aO+2659)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 53172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, x+104387, b+32)
	a = m.M
	goto b
z:
	k = j + 2
	goto a
A:
	k = j + 3
	goto a
B:
	k = l2 + I
	goto a
e:
	a2 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[112])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ad == 0 {
		goto C
	}
	a4 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	g = a4
D:
	ae = 2691
	if g != 0 {
		goto E
	}
	am = ae
	an = 0
F:
	r = 0
	s = am
	t = an
h:
	Fn5484(m, r)
	a = m.M
	Fn5484(m, t)
	a = m.M
	ax = m.G1
	Fn5516(m, ax+53132, s, ax+2659)
	a = m.M
	h = 0
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		l = h
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		l = h
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = h
	goto d
p:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		K = l2
		goto G
	}
	H = b + 64 + l2<<2
	I = 0
H:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if aX == 0 {
		goto B
	}
	J = I + 1
	if aa^J != 3 {
		H = H + 4
		I = J
		goto H
	}
	K = l2 + J
G:
	if uint32(l2) < 3 {
		goto e
	}
	i = b + 64 + K<<2
	j = K
I:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if aY == 0 {
		k = j
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aZ != 0 {
		goto J
	}
	k = j + 1
	goto a
w:
	aV = m.G1
	aW = Fn5653(m, l3, S, b+80, b+64, l2, n, aV+53172)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto p
m:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	aQ = m.G1
	aR = Fn5653(m, l3, S, b+80, b+64, l2, n, aQ+53172)
	a = m.M
	if aR < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto n
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto o
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a0 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a1 == 0 {
		goto A
	}
	ab = j + 4
	if ab != 3 {
		i = i + 16
		j = ab
		goto I
	}
	goto e
C:
	a5 = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	g = a5
	goto D
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	h = aw
	goto i
l:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G25
	if P != bi {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		e = d
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	e = d
s:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = 25
	at = 31
	au = 2
	av = 7
	aw = Fn5688(m, b+80, 4, bw+bx+3, ar<<(uint(as)%32)>>(uint(at)%32)+int32(uint32(ar)>>(uint(au)%32))&av|(aq<<(uint(as)%32)>>(uint(at)%32)+int32(uint32(aq)>>(uint(au)%32))&av))
	a = m.M
	if aw != 0 {
		goto Q
	}
	r = c
	s = 2693
	t = e
	goto h
E:
	N = 0
	af = m.Env.PySequence_Contains(m, g, d)
	a = m.M
	if !(N <= af) {
		r = g
		s = ae
		t = N
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if af != 1 {
		goto S
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		h = ai
		goto i
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	h = ak
	goto i
S:
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = m.G25
	if O != a6 {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		c = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	c = f
	goto l
T:
	a7 = m.G24
	if O != a7 {
		goto U
	}
	a8 = m.G24
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	p = ba
u:
	if p != 0 {
		c = p
		goto l
	}
	am = 2693
	an = 0
	goto F
U:
	bb = m.G23
	if O == bb {
		bc = m.G23
		bd = *(*int32)(unsafe.Add(a, uint32(bc)+44))
		be = m.T0[bd].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		p = be
		goto u
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[109])))
	bh = m.Env.PyObject_Format(m, f, bg)
	a = m.M
	p = bh
	goto u
R:
	bj = m.G24
	if P != bj {
		goto V
	}
	bk = m.G24
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+44))
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	q = bm
v:
	if q != 0 {
		e = q
		goto s
	}
	r = c
	s = 2693
	t = N
	goto h
V:
	bn = m.G23
	if P == bn {
		bo = m.G23
		bp = *(*int32)(unsafe.Add(a, uint32(bo)+44))
		bq = m.T0[bp].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		q = bq
		goto v
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[109])))
	bt = m.Env.PyObject_Format(m, d, bs)
	a = m.M
	q = bt
	goto v
}
func Fn6973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aS, b, z, k, R, A, S, B, T, C, U, D, V, E, W int32
	var aT, aU, F, X, G, Y, H, Z, I, aa, J, ab, l, aV, aW, aX int32
	var aY, aZ, ac, K, ad, L, a0, ae, af, N, d, e, a1, a2, a3, a4 int32
	var ag, ah, n, ai, a5, a6, a7, aj, a8, c, a9, ba, bb, bc, O, P int32
	var ak, al, am, an, ao, g, f, ap, aq, ar, as, at, au, av, h, o int32
	var aw, ax, p, ay, az, q, aA, aB, r, aC, aD, s, aE, aF, i, t int32
	var bd, be, bf, u, aG, aH, v, aI, aJ, w, aK, aL, x, aM, aN, y int32
	var aO, aP, aQ, j int32
	var aR, bg, bh, bi int64
	_, _, _ = aX, a7, bf
	Q = 0
	aS = m.G0
	b = aS - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aR
	z = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	if l3 == Q {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto o
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 95592
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, l+104387, b+16)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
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
	Fn6807(m, aQ+95341, 304, aQ+839)
	a = m.M
	j = 0
d:
	m.G0 = b + 144
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 95592
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 21106
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, t+104387, b+48)
	a = m.M
	goto b
z:
	i = e + 2
	goto a
A:
	i = e + 3
	goto a
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if n != 0 {
		goto B
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 32053
	a5 = m.G14
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, ai+50000, b)
	a = m.M
C:
	av = m.G1
	Fn6807(m, av+95341, 304, av+839)
	a = m.M
	h = 0
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if q == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if r == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		j = h
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		j = h
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = h
	goto d
t:
	ac = (1 - l2) & 3
	if ac == 0 {
		N = l2
		goto E
	}
	K = b + 112 + l2<<2
	ad = ac
	L = l2
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a0 == 0 {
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
	if uint32(l2+-2) < 3 {
		goto e
	}
	d = b + 112 + N<<2
	e = N
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 == 0 {
		i = e
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a2 != 0 {
		goto H
	}
	i = e + 1
	goto a
w:
	aY = m.G1
	aZ = Fn6927(m, l3, R, b+80, b+112, l2, k, aY+95592)
	a = m.M
	if aZ < 0 {
		goto b
	}
	goto t
o:
	if l2 != 5 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aT = m.G1
	aU = Fn6927(m, l3, R, b+80, b+112, l2, k, aT+95592)
	a = m.M
	if aU < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto t
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	goto r
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	goto s
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a4 == 0 {
		goto A
	}
	ag = e + 4
	if ag != 5 {
		d = d + 16
		e = ag
		goto G
	}
	goto e
B:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		c = n
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c = a8
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G22
	if bb == bc {
		goto T
	}
	ao = b + 84
	g = c
	f = 0
	ap = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aq = Fn6806(m, g, ao, ap)
	a = m.M
	if f == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if aq != 0 {
		h = aq
		goto D
	}
	goto C
T:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
V:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
W:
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
	ao = b + 80
	g = O
	f = P
	ap = 3
	goto U
}
func Fn7962(m *base.Module) int32 {
	a := m.M
	var ab, b, z, c, r, ac, ad, ae, af, ag, A, s, ah, ai, aj, ak int32
	var al, B, k, am, an, ao, ap, aq, ar, C, e, as, at, au, av, aw int32
	var ax, ay, az, aA, D, g, aB, aC, aD, aE, aF, aG, aH, E, t, aI int32
	var aJ, aK, aL, aM, F, u, aN, aO, aP, aQ, aR, G, h, aS, aT, aU int32
	var aV, aW, aX, aY, H, l, aZ, a0, a1, a2, a3, a4, I, n, a5, a6 int32
	var a7, a8, a9, ba, J, i, bb, bc, bd, be, bf, bg, bh, K, v, bi int32
	var bj, bk, bl, bm, L, o, bn, N, bo, bp, bq, br, O, p, bs, P int32
	var bt, bu, bv, bw, Q, f, bx, by, bz, R, bA, bB, bC, bD, S, d int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, T, q, bQ, bR int32
	var bS, bT, bU, bV, U, j, bW, bX, bY, bZ, b0, b1, b2, V, W, X int32
	var x, Y, y, Z, aa, w int32
	ab = m.G0
	b = ab - 112
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	r = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[122])))
	A = Fn7979(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123]))) = A
	if A == 0 {
		goto a
	}
	s = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[120])))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	al = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	B = Fn7979(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126]))) = B
	if B == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	C = Fn7979(m, b+68, b+80, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131]))) = C
	if C == 0 {
		goto a
	}
	e = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	D = Fn7979(m, b+64, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))) = D
	if D == 0 {
		goto a
	}
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	E = Fn7979(m, b+60, b+80, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))) = E
	if E == 0 {
		goto a
	}
	t = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[148])))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[149])))
	F = Fn7979(m, b+56, b+80, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150]))) = F
	if F == 0 {
		goto a
	}
	u = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[152])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[153])))
	G = Fn7979(m, b+52, b+80, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154]))) = G
	if G == 0 {
		goto a
	}
	h = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	H = Fn7979(m, b+48, b+80, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	I = Fn7979(m, b+44, b+80, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[165])))
	J = Fn7979(m, b+40, b+80, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	K = Fn7979(m, b+36, b+80, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171]))) = K
	if K == 0 {
		goto a
	}
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	L = Fn7979(m, b+32, b+80, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174]))) = L
	if L == 0 {
		goto a
	}
	o = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	br = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	O = Fn7979(m, b+28, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178]))) = O
	if O == 0 {
		goto a
	}
	p = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	P = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	Q = Fn7979(m, b+24, b+80, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182]))) = Q
	if Q == 0 {
		goto a
	}
	f = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	S = Fn7979(m, b+20, b+80, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP
	T = Fn7979(m, b+16, b+80, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196]))) = T
	if T == 0 {
		goto a
	}
	q = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	U = Fn7979(m, b+12, b+80, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	V = Fn7979(m, b+8, b+80, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		w = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	x = 0
	if X == x {
		aa = x
		goto c
	}
	w = x
b:
	m.G0 = b + 112
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		w = z
		goto b
	}
	y = -1
	Z = Y + y
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		w = y
		goto b
	}
	aa = y
	goto c
}
func Fn8103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aQ, b, aR, I, J, O, aS, aT, j, y, aU, aV, aW, z, P int32
	var e, Q, aX, aY, R, aZ, a0, A, a1, a2, a3, S, T, a4, k, U int32
	var a5, a6, d, V, W, X, Y, a7, a8, c, Z, aa, a9, ba, bb, bc int32
	var ab, ac, ad, B, ae, bd, af, ag, n, be, bf, ah, ai, aj, ak, al int32
	var am, l, an, bg, s, bh, bi, bj, bk, bl, f, ao, ap, bm, bn, aq int32
	var bo, bp, bq, t, C, ar, as, at, u, au, br, bs, bt, av, o, aw int32
	var ax, bu, bv, p, ay, az, D, aA, aB, v, aC, aD, aE, bw, E, K int32
	var aF, aG, aH, aI, L, F, G, bx, q, r, w, aJ, g, h, aK, aL int32
	var i, H, aM, aN, aO, x int32
	var by, aP int64
	_, _, _, _ = aW, a3, be, bt
	N = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aR = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == N {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 3491
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 104795
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, A+104387, b)
	a = m.M
a:
	aO = m.G1
	Fn7978(m, aO+3464, 90, aO+1015)
	a = m.M
	x = 0
b:
	m.G0 = b + 64
	return x
m:
	if k != 0 {
		goto y
	}
	U = m.G1
	Fn7978(m, U+3464, 91, U+1015)
	a = m.M
	i = 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		x = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		x = i
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		x = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = i
	goto b
z:
	a4 = m.Env.PyObject_GetItem(m, e, R)
	a = m.M
	k = a4
	goto m
A:
	if j == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G10
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[210])))
	if Q == aX {
		goto B
	}
	aZ = m.G38
	if Q != aZ {
		goto z
	}
B:
	a0 = Fn8099(m, e, R)
	a = m.M
	k = a0
	goto m
k:
	if l2 != 1 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	e = z
	goto f
l:
	aS = m.G1
	aT = Fn8079(m, l3, l1+l2<<2, b+56, b+52, l2, I, aS+3491)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 3491
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, y+104387, b+32)
	a = m.M
	goto a
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto l
y:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[211])))
	d = m.Env.PyNumber_Add(m, a6, k)
	a = m.M
	if d != 0 {
		goto E
	}
	E = k
	K = 0
	aF = 91
F:
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	aI = m.G1
	Fn7978(m, aI+3464, aF, aI+1015)
	a = m.M
	L = 0
	if d == L {
		g = L
		h = K
		goto d
	}
	F = L
	G = K
g:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	q = F
	r = G
	w = bx
h:
	if 1073741823 < w {
		g = q
		h = r
		goto d
	}
	aJ = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		g = q
		h = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = q
	h = r
d:
	if h == 0 {
		i = g
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		i = g
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	goto c
E:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
G:
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a8, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if c != 0 {
		goto H
	}
	u = 92
e:
	au = m.G1
	Fn7978(m, au+3464, u, au+1015)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	r = c
	w = br
	goto h
i:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aE = m.G1
	Fn7978(m, aE+3464, 94, aE+1015)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	r = c
	w = bw
	goto h
I:
	bs = m.G5
	bt = Fn7997(m, f, bs, b+56)
	a = m.M
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(av)
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == av {
		v = f
		goto i
	}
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
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[213])))
	p = m.Env.PyUnicode_Join(m, bv, o)
	a = m.M
	if p != 0 {
		goto J
	}
	E = o
	K = c
	aF = 94
	goto F
H:
	a9 = m.G12
	if c == a9 {
		goto s
	}
	ba = m.G11
	if c == ba {
		goto s
	}
	bb = m.G5
	if c != bb {
		goto K
	}
s:
	bc = m.G12
	ac = base.B2i32(c == bc)
L:
	if ac == 0 {
		goto M
	}
	ad = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[214])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[215])))
	if ae < 1 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bd != 20 {
		goto t
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[215]))) = ag
	n = *(*int32)(unsafe.Add(a, uint32(af+866500+ag<<2)+1036))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(n))) = aP
	be = m.Env.PyObject_Init(m, n, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	l = n
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
O:
	bg = m.G2
	s = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[216])))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[217])))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[218])))
	f = Fn8098(m, bh, bg+4353, bi, l, bj, bk, bl)
	a = m.M
	if f == 0 {
		t = l
		goto j
	}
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
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(bn)
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	if bm == aq {
		goto I
	}
	bo = m.G1
	bp = m.G26
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, bq, bo+43162)
	a = m.M
	v = f
	goto i
K:
	ab = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto L
	}
	u = 93
	goto e
j:
	C = 94
	ar = m.G1
	Fn7978(m, ar+25880, C, ar+1015)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		u = C
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		u = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = C
	goto e
M:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al <= 1073741823 {
		goto P
	}
	g = d
	h = c
	goto d
t:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+152))
	ah = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if ah != 0 {
		l = ah
		goto N
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		t = ai
		goto j
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	t = ak
	goto j
P:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	q = d
	r = c
	w = am
	goto h
J:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	D = m.Env.PyNumber_Add(m, d, p)
	a = m.M
	if D == 0 {
		v = p
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		F = D
		G = c
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		F = D
		G = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	F = D
	G = c
	goto g
}
func Fn8251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, G, aN, o, H, x, I, y, aO, aP, z, aQ, aR, aS, aT int32
	var p, aU, aV, aW, A, aX, aY, aZ, q, a0, a1, a2, J, K, a3, a4 int32
	var a5, a6, a7, r, L, N, s, O, P, Q, e, a8, a9, ba, bb, R int32
	var S, T, t, B, bc, bd, be, U, V, bf, bg, c, W, X, Y, Z int32
	var bh, C, bi, j, aa, ab, bj, bk, bl, ac, d, bm, bn, D, E, ad int32
	var ae, af, ag, ah, g, k, ai, h, aj, ak, al, am, bo, f, an, bp int32
	var bq, u, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, l int32
	var aB, F, aC, aD, aE, aF, aG, aH, i, v, aI, aJ, w, aK, aL, n int32
	var br int64
	_, _, _, _ = aT, aW, a2, a7
	aM = m.G0
	b = aM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	G = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	br = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 104795
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, p+104387, b+16)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	Q = m.G1
	Fn8134(m, Q+74361, 512, Q+986)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
A:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	a8 = m.G1
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+40175)
	a = m.M
b:
	aH = m.G1
	Fn8134(m, aH+74361, 513, aH+986)
	a = m.M
	i = 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		n = i
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		n = i
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = i
	goto d
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J != 0 {
		goto A
	}
	K = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, K+91793, b+48)
	a = m.M
	goto a
x:
	A = 0
	aX = m.G1
	aY = Fn8217(m, l3, H, b+96, A, b+88, l2, o, aX+77019, A)
	a = m.M
	if aY < A {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 104795
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+104387, b+64)
	a = m.M
	goto a
j:
	if l2 != 1 {
		goto z
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 77019
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, z+91793, b)
	a = m.M
	goto a
y:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = 0
	aO = m.G1
	aP = Fn8217(m, l3, H, b+96, y, b+88, l2, o, aO+77019, y)
	a = m.M
	if aP < y {
		goto a
	}
	goto l
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	S = b + 100
	T = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[222])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[223])))
	if B != bc {
		goto E
	}
	U = 24
F:
	V = *(*int32)(unsafe.Add(a, uint32(t+U)))
	if V == 0 {
		goto m
	}
	bf = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, S, -2147483646, 0)
	a = m.M
	c = bf
G:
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
	if c == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
H:
	Z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[224])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[225])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, C, bi)
	a = m.M
	if j == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	d = j
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G22
	if bm == bn {
		goto J
	}
	ah = b + 100
	g = 0
	k = d
	ai = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	h = Fn8142(m, k, ah, ai)
	a = m.M
	if g == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[226])))
	if f == 0 {
		l = h
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
L:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[227])))
	u = m.Env.PyObject_VectorcallMethod(m, bq, b+96, int32(-2147483647), f)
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
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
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
	if u == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		i = ay
		goto k
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	i = aA
	goto k
m:
	bg = m.Env.PyObject_VectorcallDict(m, t, S, int32(-2147483646), int32(0))
	a = m.M
	c = bg
	goto G
E:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if bd&8 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+28))
	U = be
	goto F
q:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto i
	}
	F = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aD = F
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC
M:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	l = 0
	goto q
I:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto N
	}
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ab, bk)
	a = m.M
	if bl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ac = Fn8137(m, C)
	a = m.M
	if ac == 0 {
		goto h
	}
	d = ac
	goto o
J:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
P:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ah = b + 96
	g = E
	k = D
	ai = 2
	goto K
}
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, G, aN, o, H, x, I, y, aO, aP, z, aQ, aR, aS, aT int32
	var p, aU, aV, aW, A, aX, aY, aZ, q, a0, a1, a2, J, K, a3, a4 int32
	var a5, a6, a7, r, L, N, s, O, P, Q, e, a8, a9, ba, bb, R int32
	var S, T, t, B, bc, bd, be, U, V, bf, bg, c, W, X, Y, Z int32
	var bh, C, bi, j, aa, ab, bj, bk, bl, ac, d, bm, bn, D, E, ad int32
	var ae, af, ag, ah, g, k, ai, h, aj, ak, al, am, bo, f, an, bp int32
	var bq, u, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, l int32
	var aB, F, aC, aD, aE, aF, aG, aH, i, v, aI, aJ, w, aK, aL, n int32
	var br int64
	_, _, _, _ = aT, aW, a2, a7
	aM = m.G0
	b = aM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	G = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	br = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 104795
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, p+104387, b+16)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	Q = m.G1
	Fn8134(m, Q+73640, 525, Q+986)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
A:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	a8 = m.G1
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+40175)
	a = m.M
b:
	aH = m.G1
	Fn8134(m, aH+73640, 526, aH+986)
	a = m.M
	i = 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		n = i
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		n = i
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = i
	goto d
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J != 0 {
		goto A
	}
	K = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, K+91793, b+48)
	a = m.M
	goto a
x:
	A = 0
	aX = m.G1
	aY = Fn8217(m, l3, H, b+96, A, b+88, l2, o, aX+77019, A)
	a = m.M
	if aY < A {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 104795
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+104387, b+64)
	a = m.M
	goto a
j:
	if l2 != 1 {
		goto z
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 77019
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, z+91793, b)
	a = m.M
	goto a
y:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = 0
	aO = m.G1
	aP = Fn8217(m, l3, H, b+96, y, b+88, l2, o, aO+77019, y)
	a = m.M
	if aP < y {
		goto a
	}
	goto l
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	S = b + 100
	T = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[222])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[223])))
	if B != bc {
		goto E
	}
	U = 24
F:
	V = *(*int32)(unsafe.Add(a, uint32(t+U)))
	if V == 0 {
		goto m
	}
	bf = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, S, -2147483646, 0)
	a = m.M
	c = bf
G:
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
	if c == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
H:
	Z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[224])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[225])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, C, bi)
	a = m.M
	if j == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	d = j
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G22
	if bm == bn {
		goto J
	}
	ah = b + 100
	g = 0
	k = d
	ai = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	h = Fn8142(m, k, ah, ai)
	a = m.M
	if g == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[231])))
	if f == 0 {
		l = h
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
L:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[227])))
	u = m.Env.PyObject_VectorcallMethod(m, bq, b+96, int32(-2147483647), f)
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
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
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
	if u == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		i = ay
		goto k
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	i = aA
	goto k
m:
	bg = m.Env.PyObject_VectorcallDict(m, t, S, int32(-2147483646), int32(0))
	a = m.M
	c = bg
	goto G
E:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if bd&8 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+28))
	U = be
	goto F
q:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto i
	}
	F = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aD = F
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC
M:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	l = 0
	goto q
I:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto N
	}
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ab, bk)
	a = m.M
	if bl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ac = Fn8137(m, C)
	a = m.M
	if ac == 0 {
		goto h
	}
	d = ac
	goto o
J:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
P:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ah = b + 96
	g = E
	k = D
	ai = 2
	goto K
}
func Fn8259(m *base.Module) int32 {
	a := m.M
	var z, b, k, A, l, B, n, C, D, E, F, G, H, f, I, o int32
	var J, p, K, L, N, O, P, Q, g, R, q, S, r, T, U, V int32
	var W, X, Y, h, Z, s, aa, t, ab, ac, ad, ae, af, ag, i, ah int32
	var u, ai, v, w, aj, ak, al, am, an, j, ao, x, ap, y, aq, ar int32
	var as, at, au, av, c, e, d int32
	_, _, _, _, _, _, _, _, _, _, _, _ = B, G, J, P, S, X, aa, af, ai, an, ap, au
	z = m.G0
	b = z - 96
	m.G0 = b
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	B = m.Env.PyObject_GetOptionalAttr(m, A, l, b+92)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234]))) = n
		I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
		o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
		J = m.Env.PyObject_GetOptionalAttr(m, I, o, b+92)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if p != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236]))) = p
			R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
			q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237])))
			S = m.Env.PyObject_GetOptionalAttr(m, R, q, b+92)
			a = m.M
			r = *(*int32)(unsafe.Add(a, uint32(b)+92))
			if r != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238]))) = r
				Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
				s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
				aa = m.Env.PyObject_GetOptionalAttr(m, Z, s, b+92)
				a = m.M
				t = *(*int32)(unsafe.Add(a, uint32(b)+92))
				if t != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240]))) = t
					ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232])))
					u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
					ai = m.Env.PyObject_GetOptionalAttr(m, ah, u, b+92)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(b)+92))
					if v != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242]))) = v
						ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
						x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
						ap = m.Env.PyObject_GetOptionalAttr(m, ao, x, b+92)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+92))
						if y != 0 {
							c = m.G1
							e = m.G10
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247]))) = e
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248]))) = y
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249]))) = c + 871808
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250]))) = c + 871524
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251]))) = c + 871372
							*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252]))) = c + 871264
							d = 0
						} else {
							aq = m.Env.PyErr_Occurred(m)
							a = m.M
							if aq != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								ar = m.G1
								as = m.G14
								at = *(*int32)(unsafe.Add(a, uint32(as)))
								au = m.Env.PyErr_Format(m, at, ar+56908, b+80)
								a = m.M
							}
							av = m.G1
							*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[248]))) = 0
							d = -1
						}
					} else {
						w = -1
						aj = m.Env.PyErr_Occurred(m)
						a = m.M
						if aj != 0 {
							d = w
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
							ak = m.G1
							al = m.G14
							am = *(*int32)(unsafe.Add(a, uint32(al)))
							an = m.Env.PyErr_Format(m, am, ak+56908, b+64)
							a = m.M
							d = w
						}
					}
				} else {
					ab = m.Env.PyErr_Occurred(m)
					a = m.M
					if ab != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
						ac = m.G1
						ad = m.G14
						ae = *(*int32)(unsafe.Add(a, uint32(ad)))
						af = m.Env.PyErr_Format(m, ae, ac+56908, b+48)
						a = m.M
					}
					ag = m.G1
					*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[240]))) = 0
					d = -1
				}
			} else {
				T = m.Env.PyErr_Occurred(m)
				a = m.M
				if T != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
					U = m.G1
					V = m.G14
					W = *(*int32)(unsafe.Add(a, uint32(V)))
					X = m.Env.PyErr_Format(m, W, U+56908, b+32)
					a = m.M
				}
				Y = m.G1
				*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[238]))) = 0
				d = -1
			}
		} else {
			K = m.Env.PyErr_Occurred(m)
			a = m.M
			if K != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				L = m.G1
				N = m.G14
				O = *(*int32)(unsafe.Add(a, uint32(N)))
				P = m.Env.PyErr_Format(m, O, L+56908, b+16)
				a = m.M
			}
			Q = m.G1
			*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[236]))) = 0
			d = -1
		}
	} else {
		C = m.Env.PyErr_Occurred(m)
		a = m.M
		if C != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			D = m.G1
			E = m.G14
			F = *(*int32)(unsafe.Add(a, uint32(E)))
			G = m.Env.PyErr_Format(m, F, D+56908, b)
			a = m.M
		}
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[234]))) = 0
		d = -1
	}
	m.G0 = b + 96
	return d
}
func Fn8570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aM, c, aN, F, G, T, aO, aP, l, w, aQ, aR, aS, x, U int32
	var b, V, W, aT, aU, g, X, Y, Z, aV, aa, aW, ab, aX, y, aY int32
	var aZ, a0, ac, ad, a1, d, z, ae, a2, h, a3, A, af, a4, H, ag int32
	var a5, ah, ai, i, a6, a7, a8, a9, ba, B, aj, ak, bb, q, I, al int32
	var J, am, an, ao, ap, r, aq, K, L, N, bc, bd, O, ar, be, bf int32
	var s, as, at, bg, bh, t, au, C, e, av, aw, n, bi, ax, ay, bj int32
	var az, bk, aA, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var u, by, bz, bA, P, aB, D, E, aC, aD, aE, aF, f, aG, Q, aH int32
	var aI, j, k, aJ, aK, aL, v int32
	var bB int64
	var o, bC, bD, bE, bF, bG, p, R float64
	_, _ = aS, a0
	S = 0
	aM = m.G0
	c = aM - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	aN = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bB
	if l3 == S {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 34894
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 104795
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, y+104387, c)
	a = m.M
d:
	aL = m.G1
	Fn8524(m, aL+34877, 23, aL+1979)
	a = m.M
	v = 0
f:
	m.G0 = c + 80
	return v
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		v = j
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		v = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = j
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 1
	j = b
	k = b
	goto c
a:
	aG = m.G1
	Fn8524(m, aG+34877, f, aG+1979)
	a = m.M
	Q = 0
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aH == Q {
		v = Q
		goto f
	}
	j = Q
	k = aH
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto A
	}
	if 1073741823 < z {
		goto p
	}
	ae = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a2 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[254])))
	a3 = m.G5
	if h == a3 {
		goto q
	}
	A = 1
	if d == h {
		e = A
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G23
	if af != a4 {
		goto B
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(H) {
		goto C
	}
	ag = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_ge(o, base.F64_convert_i32_s(a5*(ag-H&3))) != 0 {
		e = ag
		goto b
	}
i:
	e = 0
b:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto D
	}
	bi = m.G24
	if n != bi {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= ax {
		j = b
		k = b
		goto c
	}
	aI = ax
	goto n
F:
	a1 = m.Env.PyObject_GetAttr(m, g, aa)
	a = m.M
	d = a1
	goto o
G:
	if l == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 1
H:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = W
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	g = m.Env.PyObject_VectorcallMethod(m, aU, c+64, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto s
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	Z = 38
	if g == 0 {
		f = Z
		goto a
	}
	aV = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[256])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ab == 0 {
		goto F
	}
	aX = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, g, aa)
	a = m.M
	d = aX
	goto o
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	b = x
	goto j
m:
	aO = m.G1
	aP = Fn8565(m, l3, l1+l2<<2, c+64, c+60, l2, F, aO+34894)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aP < 0 {
		goto G
	}
	if l2 != 0 {
		b = l
		goto j
	}
	if l != 0 {
		b = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 34894
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 104795
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+104387, c+32)
	a = m.M
	goto d
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	goto m
t:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	f = aF
	goto a
u:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		f = E
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	if aD != 0 {
		f = E
		goto a
	}
	aE = D
	aF = E
	goto t
v:
	D = d
	E = 38
	goto u
g:
	e = int32(uint32(C^-1) >> 31)
	goto b
k:
	if t != 0 {
		goto K
	}
	e = 1
	goto b
L:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = bg - bh
	goto k
A:
	if 1073741823 < z {
		f = Z
		goto a
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	at = 38
	if as != 0 {
		f = at
		goto a
	}
	aE = g
	aF = at
	goto t
h:
	if s < 0 {
		goto v
	}
	e = s
	goto b
q:
	be = m.Env.PyObject_RichCompare(m, d, h, int32(5))
	a = m.M
	bf = Fn8571(m, be)
	a = m.M
	s = bf
	goto h
B:
	bb = m.G24
	if af != bb {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q != I {
		goto M
	}
	r = int32(uint32(q) >> 3)
N:
	if r == 0 {
		e = A
		goto b
	}
	if r == 1 {
		goto L
	}
	aq = r<<2 + 8
	K = r
	L = d + aq
	N = h + aq
O:
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bc - bd
	if uint32(K) < 2 {
		t = O
		goto k
	}
	ar = -4
	if O == 0 {
		K = K + -1
		L = L + ar
		N = N + ar
		goto O
	}
	t = O
	goto k
C:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto P
	}
	if base.F64_ge(o, float64(0)) == 0 {
		goto i
	}
	e = A
	goto b
P:
	ah = H & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto Q
	}
	ai = 1
	if uint32(ai) < uint32(ah) {
		e = ai
		goto b
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto i
	}
R:
	i = m.Env.PyObject_RichCompare(m, d, h, int32(5))
	a = m.M
	if i == 0 {
		goto v
	}
	a6 = m.G12
	if i == a6 {
		goto w
	}
	a7 = m.G11
	if i == a7 {
		goto w
	}
	a8 = m.G5
	if i != a8 {
		goto S
	}
w:
	a9 = m.G12
	B = base.B2i32(i == a9)
T:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		s = B
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		s = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = B
	goto h
Q:
	if ah == 0 {
		goto i
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) != 0 {
		e = A
		goto b
	}
	goto R
S:
	ba = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	B = ba
	goto T
M:
	al = 3
	J = q & al
	am = I & al
	if !(uint32(J) <= uint32(am)) {
		C = -1
		goto g
	}
	if !(uint32(am) <= uint32(J)) {
		C = 1
		goto g
	}
	an = 3
	ao = int32(uint32(q) >> (uint(an) % 32))
	ap = (ao - int32(uint32(I)>>(uint(an)%32))) * (1 - J)
	if ap != 0 {
		C = ap
		goto g
	}
	r = ao
	goto N
K:
	if q&2 != 0 {
		goto U
	}
	au = t
V:
	C = au
	goto g
U:
	au = 0 - t
	goto V
D:
	bj = m.G23
	if n != bj {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az < 1073741824 {
		aI = az
		goto n
	}
	j = b
	k = b
	goto c
E:
	ay = m.Env.PyNumber_Long(m, b)
	a = m.M
	if ay != 0 {
		j = ay
		k = b
		goto c
	}
	f = 39
	goto a
W:
	bk = m.G24
	if n != bk {
		goto X
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(aA) {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = base.F64_convert_i32_s(bl * (1 - aA&3))
x:
	bx = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	u = bx
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	if u != 0 {
		goto aa
	}
	f = 41
	goto a
e:
	if base.F64_ne(p, float64(-1)) != 0 {
		R = p
		goto x
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		R = float64(-1)
		goto x
	}
	f = 41
	goto a
Y:
	bG = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	p = bG
	goto e
X:
	bm = m.G25
	if n != bm {
		goto ab
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bn&64 == 0 {
		goto ac
	}
	bo = m.Env.PyUnicode_AsUTF8AndSize(m, b, c+64)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bC = Fn8572(m, b, bo, bp)
	a = m.M
	p = bC
	goto e
ab:
	bq = m.G39
	if n != bq {
		goto ad
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = Fn8572(m, b, b+16, br)
	a = m.M
	p = bE
	goto e
ac:
	bD = Fn8573(m, b)
	a = m.M
	p = bD
	goto e
ad:
	bs = m.G40
	if n == bs {
		bt = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bF = Fn8572(m, b, bt, bu)
		a = m.M
		p = bF
		goto e
	}
	bv = m.Env.PyNumber_Float(m, b)
	a = m.M
	u = bv
	goto Z
aa:
	by = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bz = m.G23
	if by == bz {
		j = u
		k = b
		goto c
	}
	bA = Fn8574(m, c+76)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 <= bA {
		j = P
		k = b
		goto c
	}
	aB = 41
	if P == 0 {
		f = aB
		goto a
	}
	D = P
	E = aB
	goto u
}
func Fn8855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aU, b, e, aV, B, C, J, aW, aX, l, w, aY, aZ, a0, x int32
	var K, f, L, a1, D, a2, q, N, y, a3, a4, a5, O, P, Q, a6 int32
	var a7, a8, R, c, a9, S, ba, T, bb, bc, d, E, U, r, bd, be int32
	var h, V, F, W, X, Y, Z, bf, aa, bg, ab, bh, bi, g, bj, ac int32
	var bk, ad, bl, bm, n, ae, af, o, bn, G, ag, bo, bp, ah, bq, br int32
	var H, I, ai, aj, ak, al, s, p, am, an, ao, z, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, i, j, k, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, t, A, aN, aO, aP, aQ, aR, aS, aT int32
	var u int32
	var bs int64
	_, _ = a0, a5
	v = 0
	aU = m.G0
	b = aU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == v {
		u = v
		goto c
	}
	aV = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 79901
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104795
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, y+104387, b)
	a = m.M
b:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aT = m.G1
	Fn8637(m, aT+79874, 824, aT+2181)
	a = m.M
	u = v
c:
	m.G0 = b + 96
	return u
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		u = t
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		u = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = t
	goto c
a:
	aM = m.G1
	Fn8637(m, aM+79874, 830, aM+2181)
	a = m.M
	t = 0
	goto e
g:
	a9 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[260])))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if T == 0 {
		goto z
	}
	bb = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	d = bb
A:
	if d != 0 {
		goto B
	}
	E = 0
	i = E
	j = E
	k = E
d:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if i == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if j == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
C:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto D
	}
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, Q, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	R = Fn8640(m, D)
	a = m.M
	if R == 0 {
		goto a
	}
	c = R
	goto g
E:
	if l == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	L = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[258])))
	D = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[259])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if q == 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		c = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	c = q
	goto g
m:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	f = x
	goto j
n:
	aW = m.G1
	aX = Fn8768(m, l3, l1+l2<<2, b+64, e, b+60, l2, B, aW+79901, 1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX < 0 {
		goto E
	}
	if l2 != 0 {
		f = l
		goto j
	}
	if l != 0 {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 79901
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104795
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, w+104387, b+32)
	a = m.M
	goto b
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
z:
	bc = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	d = bc
	goto A
B:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
H:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483647), r)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto k
	}
	F = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		X = F
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto k
	}
	X = W
I:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if h == 0 {
		Z = 0
		i = Z
		j = Z
		k = r
		goto d
	}
	bf = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[262])))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ab == 0 {
		goto J
	}
	bh = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, aa)
	a = m.M
	g = bh
K:
	if g != 0 {
		goto L
	}
	i = h
	j = 0
	k = r
	goto d
J:
	bi = m.Env.PyObject_GetAttr(m, f, aa)
	a = m.M
	g = bi
	goto K
L:
	bj = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[263])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ad == 0 {
		goto M
	}
	bl = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	n = bl
N:
	if n != 0 {
		goto O
	}
	i = h
	j = 0
	k = g
	goto d
M:
	bm = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	n = bm
	goto N
O:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		i = h
		j = n
		k = r
		goto d
	}
	bn = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(bn)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		ah = G
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
	bo = m.G14
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ah = bp
P:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ah
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G22
	if bq == br {
		goto Q
	}
	s = c
	p = 0
	am = b + 64 | 4
	an = -2147483643
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ao = 0
	z = Fn8623(m, s, am, an, ao)
	a = m.M
	if p == ao {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if z == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = aB
		goto e
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = aD
	goto e
Q:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	s = H
	p = I
	am = b + 64
	an = 6
	goto R
}
func Fn9061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, N, aW, s, O, A, P, B, Q, C, aX, aY, D, R, E int32
	var S, t, aZ, a0, a1, F, a2, a3, T, G, H, U, a4, V, W, I int32
	var k, l, a5, a6, a7, a8, X, Y, a9, n, ba, J, bb, p, Z, aa int32
	var bc, bd, be, ab, c, bf, ac, bg, ad, bh, bi, d, bj, ae, bk, af int32
	var bl, bm, e, bn, bo, K, L, ag, ah, ai, aj, g, f, ak, al, am int32
	var bp, j, an, u, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, h, i, aF, aG, aH, aI, aJ, aK, aL, o, v int32
	var aM, aN, w, aO, aP, q, x, bq, br, bs, y, aQ, aR, z, aS, aT int32
	var aU, r int32
	var bt int64
	_, _ = a1, bs
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	bt = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+104387, b)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aU = m.G1
	Fn8910(m, aU+88149, 258, aU+1306)
	a = m.M
	r = 0
f:
	m.G0 = b + 96
	return r
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, x+104387, b+32)
	a = m.M
	goto d
A:
	q = k + 2
	goto b
B:
	q = k + 3
	goto b
g:
	Y = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[266])))
	J = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[267])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if p == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	c = p
n:
	bf = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[268])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ad == 0 {
		goto D
	}
	bh = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, n, ac)
	a = m.M
	d = bh
E:
	if d != 0 {
		goto F
	}
	h = 0
	i = c
c:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	aL = m.G1
	Fn8910(m, aL+88149, 260, aL+1306)
	a = m.M
	o = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = o
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		r = o
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		r = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = o
	goto f
q:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto G
	}
	G = l2
	H = b + 56 + l2<<2
	U = T
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a4 == 0 {
		q = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto H
	}
	I = V
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = I
	l = b + 56 + I<<2
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a5 == 0 {
		q = k
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a6 != 0 {
		goto J
	}
	q = k + 1
	goto b
x:
	F = 0
	a2 = m.G1
	a3 = Fn9038(m, l3, O, b+64, F, b+56, l2, s, a2+88334, F)
	a = m.M
	if a3 < F {
		goto d
	}
	goto q
l:
	if l2 != 2 {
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
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = 0
	aX = m.G1
	aY = Fn9038(m, l3, O, b+64, C, b+56, l2, s, aX+88334, C)
	a = m.M
	if aY < C {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto q
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a7 == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a8 == 0 {
		goto B
	}
	X = k + 4
	if X != 2 {
		k = X
		l = l + 16
		goto I
	}
	goto g
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto O
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, aa, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ab = Fn8913(m, J)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto n
D:
	bi = m.Env.PyObject_GetAttr(m, n, ac)
	a = m.M
	d = bi
	goto E
F:
	bj = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[269])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if af == 0 {
		goto P
	}
	bl = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, ae)
	a = m.M
	e = bl
Q:
	if e != 0 {
		goto R
	}
	h = 0
	i = c
	goto c
P:
	bm = m.Env.PyObject_GetAttr(m, n, ae)
	a = m.M
	e = bm
	goto Q
R:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G22
	if bn == bo {
		goto S
	}
	g = c
	f = 0
	ak = b + 64 | 4
	al = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	am = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	j = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[271])))
	if j == 0 {
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
V:
	u = m.Env.PyObject_Vectorcall(m, g, ak, al, j)
	a = m.M
	if f == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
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
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if u == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		o = aA
		goto p
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	o = aC
	goto p
S:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
W:
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
X:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto w
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	g = K
	f = L
	ak = b + 64
	al = 2
	goto T
U:
	if f == 0 {
		h = e
		i = g
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		h = e
		i = g
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		h = e
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
	i = g
	goto c
}
