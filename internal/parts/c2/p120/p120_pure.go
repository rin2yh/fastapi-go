//go:build !arm64 && !amd64

package p120

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p119"
	"unsafe"
)

func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	bf = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+122245, b)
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
	Fn646(m, ay+70457, 200, ay+3939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 70493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, p+122245, b+32)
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
	aG = Fn693(m, K, b+64, x, b+124, aF+70493)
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
	aJ = Fn694(m, l3, b+64, b+96, l2, i, aI+70493, 1)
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
func Fn705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	bf = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70493
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+122245, b)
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
	Fn646(m, ay+70409, 265, ay+3939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 70493
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, p+122245, b+32)
	a = m.M
	goto b
s:
	g = d + 2
	goto a
t:
	g = d + 3
	goto a
e:
	a3 = m.G21
	ah = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ah {
		goto u
	}
	a4 = m.G21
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
	a5 = m.G21
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		h = a5
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = m.G21
	if 1073741823 < ao {
		h = a6
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	a7 = m.G21
	if ap != 0 {
		h = a7
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a8 = m.G21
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
	aG = Fn693(m, K, b+64, x, b+124, aF+70493)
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
	aJ = Fn694(m, l3, b+64, b+96, l2, i, aI+70493, 1)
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
func Fn1459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6109
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122245, b)
	a = m.M
a:
	x = m.G1
	Fn1351(m, x+6079, 112, x+4081)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn1351(m, u+6079, 114, u+4081)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn1453(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+6109, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 6109
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122245, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	be = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 98193
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 122704
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+122245, b+16)
	a = m.M
b:
	ay = m.G1
	Fn2115(m, ay+98099, 37, ay+2373)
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
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6])))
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
	S = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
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
	Fn2224(m)
	a = m.M
n:
	Fn2095(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a7 = m.G18
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn2225(m, k, a8)
	a = m.M
	if a9 != 0 {
		goto D
	}
	Fn2226(m, k, h, s, i)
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
	Fn2115(m, av+98099, e, av+2373)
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
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[9])))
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
	aC = Fn2223(m, l3, l1+l2<<2, b+72, b+68, l2, z, aB+98193)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 98193
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 122704
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+122245, b+48)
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
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, a3+35994, b)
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
	Fn2115(m, F+98099, 44, F+2373)
	a = m.M
	Fn2227(m, k, b+88, b+92, b+84)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	n = Fn2107(m, bc, b+76, -2147483647)
	a = m.M
	if n == al {
		goto j
	}
	am = 0
	bd = m.G5
	Fn2149(m, n, am, am, bd)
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
	Fn2226(m, k, h, s, i)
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
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bd = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 50252
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 122704
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+122245, b+16)
	a = m.M
a:
	aC = m.G1
	Fn2709(m, aC+50202, 445, aC+4148)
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
	aR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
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
	Fn2709(m, au+50202, l, au+4148)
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
	L = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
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
	aG = Fn2835(m, l3, l1+l2<<2, b+72, z, b+68, l2, x, aF+50252, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 50252
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 122704
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+122245, b+48)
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
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, a8+64768, b)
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
	Fn2709(m, at+50202, 453, at+4148)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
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
	Fn2709(m, aa+50202, 448, aa+4148)
	a = m.M
	g = 0
	goto d
A:
	V = 0
	aT = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[15])))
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
	aX = m.G25
	if X == aX {
		be = *(*float64)(unsafe.Add(a, uint32(e)+8))
		A = base.F64_ne(be, float64(-1))
		goto h
	}
	Y = 0
	aY = m.Env.PyObject_RichCompare(m, e, W, int32(3))
	a = m.M
	Z = Fn2843(m, aY)
	a = m.M
	if Y <= Z {
		A = Z
		goto h
	}
	k = Y
	l = 450
	goto b
K:
	a3 = m.G22
	if f == a3 {
		goto u
	}
	a4 = m.G21
	if f == a4 {
		goto u
	}
	a5 = m.G5
	if f != a5 {
		goto M
	}
u:
	a6 = m.G22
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
func Fn2932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a6 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45471
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, u+122245, b)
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
	Fn2709(m, az+45411, 504, az+4148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 45471
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, y+122245, b+32)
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
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[19])))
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
	c = Fn2871(m, d, f)
	a = m.M
	if c == 0 {
		k = d
		l = p
		goto a
	}
	aT = m.G22
	if c == aT {
		goto l
	}
	aU = m.G21
	if c == aU {
		goto l
	}
	aV = m.G5
	if c != aV {
		goto B
	}
l:
	aW = m.G22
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
	ag = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[20])))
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
	a1 = m.G21
	a2 = m.G22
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
	aI = Fn2835(m, l3, L, b+56, G, b+72, l2, t, aH+45471, G)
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
	aD = Fn2835(m, l3, L, b+56, D, b+72, l2, t, aC+45471, D)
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
	Fn2709(m, ao+45411, l, ao+4148)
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[19])))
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
func Fn2944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a9 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 19431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122704
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, r+122245, b)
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
	Fn2709(m, T+19417, 725, T+4148)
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
	Fn2709(m, aB+19417, 727, aB+4148)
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
	f = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[25])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[26])))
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
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, U, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	V = Fn2728(m, B)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto g
i:
	P = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[23])))
	B = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[24])))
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
	aQ = m.G22
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < N {
		goto E
	}
	aR = m.G22
	*(*int32)(unsafe.Add(a, uint32(aR))) = N + 1
E:
	O = m.G22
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
	aJ = Fn2835(m, l3, l1+l2<<2, b+56, x, b+72, l2, v, aI+19431, x)
	a = m.M
	if aJ < x {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G != 0 {
		y = G
		goto F
	}
	aK = m.G22
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < H {
		goto G
	}
	aL = m.G22
	*(*int32)(unsafe.Add(a, uint32(aL))) = H + 1
G:
	I = m.G22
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 19431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+122245, b+32)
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
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[27])))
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
	a8 = m.G27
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
	ao = Fn2720(m, j, al, am, an)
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
func Fn2989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 67465
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+122245, b)
	a = m.M
a:
	aD = m.G1
	Fn2709(m, aD+67452, 1123, aD+4148)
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
	Fn2709(m, aw+67452, av, aw+4148)
	a = m.M
	l = 0
	goto d
n:
	g = 0
	goto b
e:
	au = m.G1
	Fn2709(m, au+67452, 1126, au+4148)
	a = m.M
	goto n
f:
	aT = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[30])))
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
	aY = m.G27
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
	i = Fn2720(m, o, W, X, C)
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
	a0 = m.G27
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
	c = Fn2720(m, p, ah, ai, aj)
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
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, N, aR)
	a = m.M
	if aS == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	O = Fn2728(m, z)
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
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29])))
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
	aH = Fn2835(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, aG+67465, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 67465
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+122245, b+32)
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
	Fn2709(m, at+67452, 1126, at+4148)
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
	ao = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[31])))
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
func Fn3295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a7 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 52915
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+122245, b)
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
	Fn3186(m, aF+52888, 76, aF+2222)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 52915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+122245, b+32)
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
	aV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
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
	a1 = m.G27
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
	h = Fn3185(m, j, ae, af, ag)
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
	k = Fn3296(m, h, aU)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[36])))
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
	Fn3186(m, aw+52888, 78, aw+2222)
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
	aO = Fn3269(m, l3, K, b+56, C, b+72, l2, q, aN+52915, C)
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
	aJ = Fn3269(m, l3, K, b+56, z, b+72, l2, q, aI+52915, z)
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
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Y, aY)
	a = m.M
	if aZ == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn3193(m, G)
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
func Fn3318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	be = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[37])))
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
	aP = Fn3269(m, l3, l1+l2<<2, b+56, 0, b+52, J, x, aO+52852, K)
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
	X = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34])))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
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
	a3 = m.G27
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
	C = Fn3185(m, p, ah, ai, aj)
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
	Fn3186(m, aE+52824, 201, aE+2222)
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
	Fn3186(m, aL+52824, 195, aL+2222)
	a = m.M
	q = w
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 52852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122704
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+122245, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 52852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122704
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+122245, b)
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
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, ab, a0)
	a = m.M
	if a1 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ac = Fn3193(m, z)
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
	a6 = m.Env.Py_EnterRecursiveCall(m, a5+12537)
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
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+50997)
	a = m.M
	e = d
	f = D
	goto b
}
func Fn3322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 7735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+122245, b)
	a = m.M
a:
	aB = m.G1
	Fn3186(m, aB+7707, 215, aB+2222)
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
	Fn3186(m, au+7707, 218, au+2222)
	a = m.M
	f = 0
	goto b
f:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = m.G27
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
	n = Fn3185(m, p, V, W, X)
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
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[38])))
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
	Fn3186(m, at+7707, x, at+2222)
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
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, P, aP)
	a = m.M
	if aQ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	Q = Fn3193(m, C)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	C = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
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
	aF = Fn3269(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aE+7735, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 7735
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+122245, b+32)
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[39])))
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
	i = Fn3301(m, h, G, G)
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
	am = Fn3271(m, n, i)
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
	Fn3186(m, ar+7707, 219, ar+2222)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36])))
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
func Fn3502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bl = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 58745
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27185
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, w+122245, b)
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
	Fn3370(m, aP+58738, 331, aP+3301)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 58745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27185
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, F+122245, b+32)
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
	a4 = m.G28
	if ah == a4 {
		goto B
	}
	a5 = m.G29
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
	a8 = m.G28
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
	Fn3370(m, aC+58738, A, aC+3301)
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
	aY = Fn3462(m, l3, W, b+56, b+72, l2, v, aX+58745)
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
	aT = Fn3462(m, l3, W, b+56, b+72, l2, v, aS+58745)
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
	ba = m.G18
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = Fn3408(m, ar, bb)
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
func Fn4379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 103556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+122245, b)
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
	Fn4266(m, aA+103376, 197, aA+1361)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 103556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+122245, b+32)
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
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[44])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[45])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[44])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[45])))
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
	aI = Fn4368(m, l3, K, b+64, b+80, l2, o, aH+103556)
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
	aD = Fn4368(m, l3, K, b+64, b+80, l2, o, aC+103556)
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
	Fn4266(m, an+103376, h, an+1361)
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
func Fn4423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 20028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122704
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, x+122245, b)
	a = m.M
b:
	Y = m.G1
	Fn4266(m, Y+19997, 872, Y+1361)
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
	Fn4266(m, aE+19997, g, aE+1361)
	a = m.M
	s = 0
	B = f
	goto j
l:
	aW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[49])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[50])))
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
	a3 = m.G28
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
	z = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[51])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[52])))
	if am < 1 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if a5 != 28 {
		goto n
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[52]))) = ao
	k = *(*int32)(unsafe.Add(a, uint32(an+933828+ao<<2)+2000))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	q = Fn4388(m, a9, a8+2257, ba, h, bb, bc, bd)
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
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	ay = Fn4260(m, bf, b+60, -2147483647)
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
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[47])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[48])))
	if O < 1 {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aQ != 12 {
		goto q
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[48]))) = Q
	n = *(*int32)(unsafe.Add(a, uint32(P+933828+Q<<2)+1964))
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
	aM = Fn4368(m, l3, l1+l2<<2, b+56, b+52, l2, D, aL+20028)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 20028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+122245, b+32)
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
	Fn4266(m, aB+32735, A, aB+1361)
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
func Fn4425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122704
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+122245, b)
	a = m.M
b:
	Q = m.G1
	Fn4266(m, Q+71, 894, Q+1361)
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
	Fn4266(m, aB+71, e, aB+1361)
	a = m.M
	k = 0
	goto d
e:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = m.G27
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
	c = Fn4260(m, p, V, W)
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
	aV = m.G22
	if c == aV {
		goto l
	}
	aW = m.G21
	if c == aW {
		goto l
	}
	aX = m.G5
	if c != aX {
		goto z
	}
l:
	aY = m.G22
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
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[60])))
	D = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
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
	a5 = m.G27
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
	d = Fn4260(m, r, an, ao)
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
	a6 = m.G22
	if d == a6 {
		goto p
	}
	a7 = m.G21
	if d == a7 {
		goto p
	}
	a8 = m.G5
	if d != a8 {
		goto F
	}
p:
	a9 = m.G22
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
	aQ = m.G13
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
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[60])))
	A = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[61])))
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
	aH = Fn4368(m, l3, l1+l2<<2, b+56, b+52, l2, y, aG+102)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122704
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+122245, b+32)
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
	P = Fn4269(m, A)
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
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[63])))
	ay = Fn4260(m, bb, b+60, -2147483647)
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
	a1 = m.G13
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
	ai = Fn4269(m, D)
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
func Fn5206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 109954
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+122245, b)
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
	Fn4944(m, az+109903, 485, az+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 109954
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+122245, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[66])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[67])))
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
	Fn4944(m, aq+109903, 485, aq+3579)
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
	aI = Fn5146(m, l3, I, b+56, b+72, l2, o, aH+109954)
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
	aD = Fn5146(m, l3, I, b+56, b+72, l2, o, aC+109954)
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
	aW = m.G29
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
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+12537)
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
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+50997)
	a = m.M
	g = F
	h = c
	goto b
}
func Fn5216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 109894
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+122245, b)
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
	Fn4944(m, az+109843, 499, az+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 109894
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+122245, b+32)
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
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[68])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[67])))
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
	Fn4944(m, aq+109843, 499, aq+3579)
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
	aI = Fn5146(m, l3, I, b+56, b+72, l2, o, aH+109894)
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
	aD = Fn5146(m, l3, I, b+56, b+72, l2, o, aC+109894)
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
	aW = m.G29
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
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+12537)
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
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+50997)
	a = m.M
	g = F
	h = c
	goto b
}
func Fn5219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 108073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+122245, b)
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
	Fn4944(m, aD+108022, 504, aD+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 108073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+122245, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[70])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[71])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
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
	Fn4944(m, at+108022, 504, at+3579)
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
	aM = Fn5146(m, l3, H, b+64, b+56, l2, p, aL+108073)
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
	aH = Fn5146(m, l3, H, b+64, b+56, l2, p, aG+108073)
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
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn4947(m, E)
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
func Fn5220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 114861
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+122245, b)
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
	Fn4944(m, aD+114810, 505, aD+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 114861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+122245, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[74])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[75])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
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
	Fn4944(m, at+114810, 505, at+3579)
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
	aM = Fn5146(m, l3, H, b+64, b+56, l2, p, aL+114861)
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
	aH = Fn5146(m, l3, H, b+64, b+56, l2, p, aG+114861)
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
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn4947(m, E)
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
func Fn5221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 114395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+122245, b)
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
	Fn4944(m, aD+114344, 506, aD+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 114395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+122245, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[74])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[76])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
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
	Fn4944(m, at+114344, 506, at+3579)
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
	aM = Fn5146(m, l3, H, b+64, b+56, l2, p, aL+114395)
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
	aH = Fn5146(m, l3, H, b+64, b+56, l2, p, aG+114395)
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
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn4947(m, E)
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
func Fn5222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 113527
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+122245, b)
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
	Fn4944(m, aD+113476, 507, aD+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 113527
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+122245, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[74])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[77])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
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
	Fn4944(m, at+113476, 507, at+3579)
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
	aM = Fn5146(m, l3, H, b+64, b+56, l2, p, aL+113527)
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
	aH = Fn5146(m, l3, H, b+64, b+56, l2, p, aG+113527)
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
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn4947(m, E)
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
func Fn5223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 112537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+122245, b)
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
	Fn4944(m, aD+112486, 508, aD+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 112537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+122245, b+32)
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
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[69])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[74])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[78])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[72])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[73])))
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
	Fn4944(m, at+112486, 508, at+3579)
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
	aM = Fn5146(m, l3, H, b+64, b+56, l2, p, aL+112537)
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
	aH = Fn5146(m, l3, H, b+64, b+56, l2, p, aG+112537)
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
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn4947(m, E)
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
func Fn5224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 111539
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+122245, b)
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
	Fn4944(m, aF+111488, 509, aF+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 111539
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+122245, b+32)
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
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[69])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[79])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[72])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[73])))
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
	Fn4944(m, av+111488, n, av+3579)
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
	aO = Fn5146(m, l3, J, b+64, b+56, l2, q, aN+111539)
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
	aJ = Fn5146(m, l3, J, b+64, b+56, l2, q, aI+111539)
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
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn4947(m, G)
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
func Fn5225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 110651
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+122245, b)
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
	Fn4944(m, aF+110600, 512, aF+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 110651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+122245, b+32)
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
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[69])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[80])))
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[72])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[73])))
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
	Fn4944(m, av+110600, n, av+3579)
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
	aO = Fn5146(m, l3, J, b+64, b+56, l2, q, aN+110651)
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
	aJ = Fn5146(m, l3, J, b+64, b+56, l2, q, aI+110651)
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
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn4947(m, G)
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
func Fn5759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bm = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[81])))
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
	aO = Fn5725(m, l3, l1+l2<<2, b+96, b+92, H, x, aN+42307)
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
	y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 16293
	aU = m.G11
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, R+61685, b)
	a = m.M
	d = 219
a:
	aI = m.G1
	Fn5641(m, aI+42076, d, aI+2561)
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
	Fn5641(m, N+42076, 218, N+2561)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 42307
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 27185
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+122245, b+64)
	a = m.M
	goto b
h:
	if l2 != 0 {
		goto i
	}
	aQ = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82])))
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
	a0 = m.G27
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
	a3 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	a4 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[83])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 20686
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, aD+61685, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC + 20686
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, aC+61685, b+16)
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
	a5 = m.G21
	if o == a5 {
		goto E
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if u != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 48976
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, ak+61685, b+32)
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
	bd = m.G27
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
	as = Fn5634(m, p, ar, aq)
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
func Fn6253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bt = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+122245, b)
	a = m.M
b:
	ay = m.G1
	Fn6125(m, ay+96884, 86, ay+2338)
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
	d = Fn6131(m, n, b+64|4, -2147483648)
	a = m.M
	if d != 0 {
		goto u
	}
	R = 0
	h = n
	i = R
	j = R
a:
	Fn6104(m, h)
	a = m.M
	Fn6104(m, i)
	a = m.M
	Fn6104(m, j)
	a = m.M
	av = m.G1
	Fn6125(m, av+96884, 87, av+2338)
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
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[85])))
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
	aC = Fn6230(m, l3, l1+l2<<2, b+64, b+60, l2, z, aB+97689, K)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+122245, b+32)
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
	aN = m.G26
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
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[87])))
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
	aS = m.G25
	if B == aS {
		aT = m.G25
		aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
		aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		u = aV
		goto l
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[86])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[88])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+64))
	if ac == 0 {
		goto H
	}
	a6 = m.G1
	a7 = m.Env.Py_EnterRecursiveCall(m, a6+12537)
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
	bc = m.G26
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
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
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
	aq = Fn6244(m, b+64, 4, br+bs+H, am<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(am)>>(uint(H)%32))&ap|(al<<(uint(an)%32)>>(uint(ao)%32)+int32(uint32(al)>>(uint(H)%32))&ap))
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
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+50997)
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
	bh = m.G25
	if F == bh {
		bi = m.G25
		bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
		bk = m.T0[bj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		w = bk
		goto p
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[86])))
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
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	a7 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	aO = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto v
	}
	V = g + 6388
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 3 {
		goto x
	}
	W = 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+122245, b)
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
	Fn6343(m, aD+89580, 73, aD+3353)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+122245, b+32)
	a = m.M
	goto d
a:
	aS = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[95])))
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
	Fn6343(m, am+89580, H, am+3353)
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
	aI = Fn6388(m, l3, l1+l2<<2, b+64, b+96, l2, w, aH+92332)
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
	i = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[94])))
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
	k = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[94])))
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
	V = g + 6849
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
	ad = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[96])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[97])))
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
func Fn6682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 8934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+122245, b)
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
	Fn6592(m, ay+8897, 198, ay+1845)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 8934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27185
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+122245, b+32)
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
	R = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[100])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[101])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[102])))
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
	aV = m.G22
	if d == aV {
		goto n
	}
	aW = m.G21
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto F
	}
n:
	aY = m.G22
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
	aH = Fn6643(m, l3, G, b+56, y, b+72, l2, n, aG+8934, y)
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
	aC = Fn6643(m, l3, G, b+56, v, b+72, l2, n, aB+8934, v)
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
	Fn6592(m, ao+8897, 203, ao+1845)
	a = m.M
	goto s
l:
	an = m.G1
	Fn6592(m, an+8897, 202, an+1845)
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
	Fn6592(m, am+8897, 203, am+1845)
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
func Fn7511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[104])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+122245, b)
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
	Fn7458(m, ay+87639, 137, ay+1523)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+122245, b+32)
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
	m.Env.PyErr_SetString(m, aP, aN+50908)
	a = m.M
a:
	ap = m.G1
	Fn7458(m, ap+87639, 138, ap+1523)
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
	aH = Fn7503(m, l3, G, b+64, b+56, l2, n, aG+92332)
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
	aC = Fn7503(m, l3, G, b+64, b+56, l2, n, aB+92332)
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
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[105])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[106])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[108])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[109])))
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
func Fn7512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[104])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+122245, b)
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
	Fn7458(m, ay+87878, 148, ay+1523)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+122245, b+32)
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
	m.Env.PyErr_SetString(m, aP, aN+50908)
	a = m.M
a:
	ap = m.G1
	Fn7458(m, ap+87878, 149, ap+1523)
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
	aH = Fn7503(m, l3, G, b+64, b+56, l2, n, aG+92332)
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
	aC = Fn7503(m, l3, G, b+64, b+56, l2, n, aB+92332)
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
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[105])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[106])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[108])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[109])))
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
func Fn7513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[104])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+122245, b)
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
	Fn7458(m, ay+92060, 159, ay+1523)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+122245, b+32)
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
	m.Env.PyErr_SetString(m, aP, aN+50908)
	a = m.M
a:
	ap = m.G1
	Fn7458(m, ap+92060, 160, ap+1523)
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
	aH = Fn7503(m, l3, G, b+64, b+56, l2, n, aG+92332)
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
	aC = Fn7503(m, l3, G, b+64, b+56, l2, n, aB+92332)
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
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[105])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[106])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	e = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[108])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[109])))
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
func Fn7522(m *base.Module) int32 {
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
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116]))) = o
	if o == 0 {
		goto a
	}
	k = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	q = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	r = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	bA = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bA
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	u = m.Env.PyTuple_FromArray(m, b, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	x = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170]))) = x
	if x == 0 {
		goto a
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = m.G1
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[171]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173]))) = A
	if A == 0 {
		goto a
	}
	g = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	B = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179]))) = D
	if D == 0 {
		goto a
	}
	d = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	bC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bC
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu
	E = m.Env.PyTuple_FromArray(m, b, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bv
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[187]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[189]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[193]))) = L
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
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[195])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 82942
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+122245, b)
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
	Fn8000(m, az+82902, 1002, az+3548)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 82942
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 27185
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+122245, b+32)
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
	aO = m.G9
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[196])))
	if U == aO {
		goto A
	}
	aQ = m.G33
	if U != aQ {
		goto B
	}
A:
	aR = Fn8158(m, q, V)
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
	Fn8000(m, aq+82902, 1013, aq+3548)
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
	aI = Fn8137(m, l3, I, b+80, b+56, l2, o, aH+82942)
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
	aD = Fn8137(m, l3, I, b+80, b+56, l2, o, aC+82942)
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
	aT = m.G26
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
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = 31
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = Fn8172(m, b+80, 3, a8+ab, ac<<25>>(uint(ab)%32)+int32(uint32(ac)>>2)&7)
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
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[199])))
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
	aU = m.G24
	if F != aU {
		goto P
	}
	aV = m.G24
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
	aY = m.G25
	if F == aY {
		aZ = m.G25
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
		a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		r = a1
		goto t
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[200])))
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
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	be = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[202])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 62941
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+122245, b)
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
	Fn8000(m, aE+62901, 2159, aE+3548)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 62941
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, y+122245, b+32)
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
	aT = m.G9
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[203])))
	if X == aT {
		goto y
	}
	aV = m.G33
	if X != aV {
		goto z
	}
y:
	aW = Fn8158(m, d, Y)
	a = m.M
	e = aW
A:
	if e == 0 {
		goto B
	}
	aY = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[204])))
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
	a2 = m.G22
	if c == a2 {
		goto m
	}
	a3 = m.G21
	if c == a3 {
		goto m
	}
	a4 = m.G5
	if c != a4 {
		goto E
	}
m:
	a5 = m.G22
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
	aN = Fn8137(m, l3, N, b+56, b+72, l2, q, aM+62941)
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
	aI = Fn8137(m, l3, N, b+56, b+72, l2, q, aH+62941)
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
	Fn8000(m, av+62901, 2168, av+3548)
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
	Fn8000(m, aq+62901, n, aq+3548)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[206])))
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
func Fn10000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9846(m, l0)
	a = m.M
	goto k
a:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == 0 {
		goto c
	}
	aM = m.G1
	Fn9965(m)
	a = m.M
	Fn9830(m, aM+36933, e, aM+2063)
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
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+36199)
	a = m.M
	e = F
	goto a
B:
	G = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207])))
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[209])))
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
	a6 = m.G27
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
	a7 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bl, int64(32))
	a8 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[210])))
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
	ba = m.G27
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
	j = Fn9827(m, q, ag, ah, ai)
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
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, I, aY)
	a = m.M
	if aZ == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	J = Fn9836(m, x)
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
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, N, a3)
	a = m.M
	if a4 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	O = Fn9836(m, y)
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
	bg = Fn9857(m, bf, b+28)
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
	Fn10001(m, t)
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
func Fn10718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	a5 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[212])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 122704
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+122245, b+16)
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
	Fn10618(m, J+88463, 255, J+1549)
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
	m.Env.PyErr_SetString(m, aT, aR+50908)
	a = m.M
b:
	aq = m.G1
	Fn10618(m, aq+88463, 256, aq+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, E+107563, b+48)
	a = m.M
	goto a
t:
	x = 0
	aG = m.G1
	aH = Fn10701(m, l3, C, b+96, x, b+88, l2, l, aG+92332, x)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o + 122704
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+122245, b+64)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto v
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 92332
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, w+107563, b)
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
	ay = Fn10701(m, l3, C, b+96, v, b+88, l2, l, ax+92332, v)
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
	r = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[214])))
	z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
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
	a0 = m.G26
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
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[216])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[217])))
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
