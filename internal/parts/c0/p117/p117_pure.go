//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p116"
	"unsafe"
)

func Fn267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G10
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+15312)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, v, az, w, x, J, y, K, z, L, A, N, B, aA, aB int32
	var O, aC, P, aD, Q, g, R, aE, S, aF, T, h, aG, C, aH, D int32
	var i, U, V, j, W, E, F, G, X, H, Y, aI, Z, aJ, aa, I int32
	var aK, ab, aL, ac, c, aM, ad, ae, aN, aO, aP, d, e, aQ, aR, k int32
	var l, af, ag, n, ah, ai, o, aj, ak, p, al, am, an, q, aS, aT int32
	var aU, r, ao, ap, s, aq, ar, t, as, at, u, au, av, aw, f int32
	var ax, aV, aW int64
	_, _, _ = aM, aP, aU
	ay = m.G0
	b = ay - 112
	m.G0 = b
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	v = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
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
		goto n
	case 3:
		goto o
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 76461
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 24710
	aM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	ad = c + 5792
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 2 {
		goto w
	}
	ae = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, c+98279, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aw = m.G1
	Fn393(m, aw+76442, 2352, aw+1936)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 76461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+98279, b+32)
	a = m.M
	goto d
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = Fn709(m, aQ, aR, e, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		f = k
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		f = k
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = k
	goto c
k:
	D = 0
	switch l2 + -2 {
	case 0:
		E = D
		F = D
		goto q
	case 1:
		V = D
		goto r
	case 2:
		goto y
	default:
		goto t
	}
l:
	B = 0
	aA = m.G1
	aB = Fn529(m, l3, l1+l2<<2, b+64, B, b+96, l2, w, aA+76461, B)
	a = m.M
	if aB < B {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto z
	}
	aC = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < P {
		goto A
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = P + 1
A:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		h = R
		goto B
	}
	aE = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < S {
		goto C
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = S + 1
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	h = T
B:
	if 1 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aG == 0 {
		an = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		d = h
		e = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aH == 0 {
		an = C
		goto p
	}
	d = h
	e = g
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto n
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if F != 0 {
		I = F
		goto J
	}
	aI = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Z {
		goto K
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Z + 1
K:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	I = aa
J:
	if E != 0 {
		d = E
		e = I
		goto a
	}
	aK = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ab {
		goto L
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = ab + 1
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	d = ac
	e = I
	goto a
r:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	E = V
	F = j
	goto q
y:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	V = i
	goto r
u:
	ad = c + 6863
	goto v
w:
	ae = 2
	goto x
}
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, v, az, w, x, J, y, K, z, L, A, N, B, aA, aB int32
	var O, aC, P, aD, Q, g, R, aE, S, aF, T, h, aG, C, aH, D int32
	var i, U, V, j, W, E, F, G, X, H, Y, aI, Z, aJ, aa, I int32
	var aK, ab, aL, ac, c, aM, ad, ae, aN, aO, aP, d, e, aQ, aR, k int32
	var l, af, ag, n, ah, ai, o, aj, ak, p, al, am, an, q, aS, aT int32
	var aU, r, ao, ap, s, aq, ar, t, as, at, u, au, av, aw, f int32
	var ax, aV, aW int64
	_, _, _ = aM, aP, aU
	ay = m.G0
	b = ay - 112
	m.G0 = b
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	v = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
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
		goto n
	case 3:
		goto o
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 82197
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 24710
	aM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	ad = c + 5792
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 2 {
		goto w
	}
	ae = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, c+98279, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aw = m.G1
	Fn393(m, aw+82178, 3825, aw+1936)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 82197
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+98279, b+32)
	a = m.M
	goto d
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = Fn786(m, aQ, aR, e, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		f = k
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		f = k
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = k
	goto c
k:
	D = 0
	switch l2 + -2 {
	case 0:
		E = D
		F = D
		goto q
	case 1:
		V = D
		goto r
	case 2:
		goto y
	default:
		goto t
	}
l:
	B = 0
	aA = m.G1
	aB = Fn529(m, l3, l1+l2<<2, b+64, B, b+96, l2, w, aA+82197, B)
	a = m.M
	if aB < B {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto z
	}
	aC = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < P {
		goto A
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = P + 1
A:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		h = R
		goto B
	}
	aE = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < S {
		goto C
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = S + 1
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	h = T
B:
	if 1 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aG == 0 {
		an = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		d = h
		e = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aH == 0 {
		an = C
		goto p
	}
	d = h
	e = g
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto n
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if F != 0 {
		I = F
		goto J
	}
	aI = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Z {
		goto K
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Z + 1
K:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	I = aa
J:
	if E != 0 {
		d = E
		e = I
		goto a
	}
	aK = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ab {
		goto L
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = ab + 1
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	d = ac
	e = I
	goto a
r:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	E = V
	F = j
	goto q
y:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	V = i
	goto r
u:
	ad = c + 6863
	goto v
w:
	ae = 2
	goto x
}
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, k, B, s, C, t, D, al, am, u, E, v, F int32
	var l, an, ao, ap, aq, ar, G, w, x, H, as, I, J, y, f, g int32
	var at, au, av, aw, K, d, L, h, N, ax, ay, c, O, P, Q, R int32
	var az, aA, n, S, T, U, V, W, X, Y, aB, o, z, Z, e, aa int32
	var ab, ac, ad, i, p, aC, aD, aE, q, ae, af, r, ag, ah, ai, j int32
	var aF int64
	_, _ = ap, aE
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 69445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+98279, b)
	a = m.M
c:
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
	Fn941(m, ai+69425, 78, ai+825)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 69445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+98279, b+32)
	a = m.M
	goto b
s:
	i = f + 2
	goto a
t:
	i = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	Q = m.G1
	Fn941(m, Q+69425, 79, Q+825)
	a = m.M
	e = 0
f:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if h == 0 {
		j = e
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = e
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto w
	}
	w = l2
	x = b + 72 + l2<<2
	H = G
x:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		i = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto x
	}
	y = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = y
	g = b + 72 + y<<2
y:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		i = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto z
	}
	i = f + 1
	goto a
p:
	aq = m.G1
	ar = Fn1073(m, l3, B, b+56, b+72, l2, k, aq+69445)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G1
	am = Fn1073(m, l3, B, b+56, b+72, l2, k, al+69445)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
z:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto t
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto e
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W <= 1073741823 {
		goto G
	}
	e = c
	goto f
o:
	if 1073741823 < z {
		e = o
		goto f
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
	goto f
F:
	Y = m.G1
	Fn941(m, Y+69425, 80, Y+825)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 0
	z = aB
	goto o
G:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	o = c
	z = X
	goto o
}
func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, A, ak, k, B, s, C, t, D, al, am, u, E, v, F int32
	var l, an, ao, ap, aq, ar, G, w, x, H, as, I, J, y, f, g int32
	var at, au, av, aw, K, d, L, h, N, ax, ay, c, O, P, Q, R int32
	var az, aA, n, S, T, U, V, W, X, Y, aB, o, z, Z, e, aa int32
	var ab, ac, ad, i, p, aC, aD, aE, q, ae, af, r, ag, ah, ai, j int32
	var aF int64
	_, _ = ap, aE
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 69404
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+98279, b)
	a = m.M
c:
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
	Fn941(m, ai+69384, 122, ai+825)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 69404
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+98279, b+32)
	a = m.M
	goto b
s:
	i = f + 2
	goto a
t:
	i = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c != 0 {
		goto v
	}
	Q = m.G1
	Fn941(m, Q+69384, 123, Q+825)
	a = m.M
	e = 0
f:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if h == 0 {
		j = e
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = e
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto w
	}
	w = l2
	x = b + 72 + l2<<2
	H = G
x:
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as == 0 {
		i = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto x
	}
	y = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = y
	g = b + 72 + y<<2
y:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		i = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto z
	}
	i = f + 1
	goto a
p:
	aq = m.G1
	ar = Fn1073(m, l3, B, b+56, b+72, l2, k, aq+69404)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G1
	am = Fn1073(m, l3, B, b+56, b+72, l2, k, al+69404)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
z:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto t
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto e
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W <= 1073741823 {
		goto G
	}
	e = c
	goto f
o:
	if 1073741823 < z {
		e = o
		goto f
	}
	Z = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
	goto f
F:
	Y = m.G1
	Fn941(m, Y+69384, 124, Y+825)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 0
	z = aB
	goto o
G:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	o = c
	z = X
	goto o
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, b, aO, aP, aQ, aR, aS, f, P, aT, aU, aV, s, aW, aX int32
	var Q, R, t, aY, S, u, C, T, U, aZ, g, D, e, a0, V, a1 int32
	var E, W, F, X, Y, G, H, Z, j, I, aa, ab, a2, a3, a4, k int32
	var ac, ad, ae, af, ag, ah, h, ai, aj, v, ak, al, am, a5, J, a6 int32
	var o, an, ao, a7, a8, a9, ap, d, ba, w, aq, bb, bc, bd, be, ar int32
	var bf, as, bg, bh, l, bi, bj, K, L, at, au, av, aw, ax, p, n int32
	var ay, bk, az, aA, aB, aC, aD, aE, aF, x, aG, aH, y, q, r, z int32
	var A, aI, aJ, i, aK, aL, N, bl, aM, B, O int32
	_, _ = aV, bd
	aN = m.G0
	c = aN - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aO {
	case 0:
		goto v
	case 1:
		goto w
	default:
		O = 0
	}
k:
	m.G0 = c + 32
	return O
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn952(m, l0)
	a = m.M
	O = B
	goto k
a:
	N = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bl == N {
		B = N
		goto b
	}
	aM = m.G1
	Fn1083(m)
	a = m.M
	Fn941(m, aM+29334, 134, aM+825)
	a = m.M
	B = N
	goto b
c:
	if i == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		i = A
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		i = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = A
	goto c
d:
	if q == 0 {
		i = r
		goto c
	}
	z = q
	A = r
	goto l
e:
	q = y
	r = 0
	goto d
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	if v == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	am = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[11])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[12])))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a5, J, a6)
	a = m.M
	if o == 0 {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		d = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	d = o
n:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if w != 0 {
		goto y
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq + 55428
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, aq+63452, c+16)
	a = m.M
	q = h
	r = d
	goto d
f:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		B = ae
		goto b
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	B = ag
	goto b
p:
	aa = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aa != 0 {
		ah = Z
		h = j
		ai = aa
		aj = I
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		k = j
		goto f
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn963(m, ab, a3)
	a = m.M
	if a4 == 0 {
		y = j
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto f
h:
	a0 = m.G20
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != a0 {
		goto z
	}
	if V <= g {
		k = e
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(a1+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if W < 1073741824 {
		Y = W
		G = E
		goto q
	}
	H = E
r:
	ah = g + 1
	h = e
	ai = H
	aj = 0
	goto m
w:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if l2 == C {
		q = u
		r = C
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U != 0 {
		Z = T
		j = u
		I = U
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = T
	D = aZ
	e = u
	goto h
v:
	aP = m.G5
	if l2 == aP {
		goto A
	}
	if l2 == 0 {
		goto a
	}
	aQ = m.G1
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+30419)
	a = m.M
	goto a
A:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = P + 91938
		aT = m.G27
		aU = *(*int32)(unsafe.Add(a, uint32(aT)))
		aV = m.Env.PyErr_Format(m, aU, P+11032, c)
		a = m.M
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = m.G20
	if s == aW {
		goto B
	}
	aX = m.G21
	if s != aX {
		goto C
	}
B:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		g = Q
		D = s
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	g = Q
	D = s
	e = f
	goto h
C:
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if S != 0 {
		Z = -1
		j = t
		I = S
		goto p
	}
	z = t
	A = 0
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
	H = G
	goto r
z:
	if V <= g {
		k = e
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		H = F
		goto r
	}
	Y = X
	G = F
	goto q
x:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto D
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ao, a8)
	a = m.M
	if a9 == 0 {
		y = h
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	ap = Fn948(m, J)
	a = m.M
	if ap == 0 {
		y = h
		goto e
	}
	d = ap
	goto n
y:
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[13])))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if as == 0 {
		goto E
	}
	bg = m.T0[as].(func(*base.Module, int32, int32) int32)(m, w, ar)
	a = m.M
	l = bg
F:
	if l == 0 {
		q = h
		r = d
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G43
	if bi == bj {
		goto G
	}
	ax = c + 24
	p = d
	n = 0
	ay = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bk
	az = Fn966(m, p, ax, ay)
	a = m.M
	if n == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if az == 0 {
		y = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = az
	goto k
E:
	bh = m.Env.PyObject_GetAttr(m, w, ar)
	a = m.M
	l = bh
	goto F
G:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
I:
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
J:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ax = c + 20
	p = K
	n = L
	ay = 3
	goto H
}
func Fn1205(m *base.Module) int32 {
	a := m.M
	var Q, b, v, c, n, R, S, T, U, V, w, o, W, X, Y, Z int32
	var aa, x, e, ab, ac, ad, ae, af, ag, y, f, ah, ai, aj, ak, al int32
	var am, z, g, an, ao, ap, aq, ar, as, A, h, at, au, av, aw, ax int32
	var ay, B, i, az, aA, aB, aC, aD, aE, C, j, aF, aG, aH, aI, aJ int32
	var aK, D, p, aL, aM, aN, aO, aP, E, q, aQ, aR, aS, aT, aU, F int32
	var d, aV, aW, aX, aY, aZ, a0, a1, G, r, a2, a3, a4, a5, a6, H int32
	var k, a7, a8, a9, ba, bb, I, l, bc, bd, be, bf, bg, bh, J, K int32
	var L, t, N, u, O, P, s int32
	var bi int64
	Q = m.G0
	b = Q - 80
	m.G0 = b
	v = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		s = v
		goto b
	}
	n = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	S = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	V = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	w = Fn1227(m, b+64, b+68, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))) = w
	if w == 0 {
		goto a
	}
	o = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	x = Fn1227(m, b+60, b+68, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	y = Fn1227(m, b+56, b+68, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	z = Fn1227(m, b+52, b+68, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = z
	if z == 0 {
		goto a
	}
	g = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	A = Fn1227(m, b+48, b+68, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = A
	if A == 0 {
		goto a
	}
	h = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	B = Fn1227(m, b+44, b+68, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	C = Fn1227(m, b+40, b+68, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	D = Fn1227(m, b+36, b+68, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	E = Fn1227(m, b+32, b+68, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46]))) = E
	if E == 0 {
		goto a
	}
	q = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	F = Fn1227(m, b+28, b+68, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	G = Fn1227(m, b+24, b+68, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = G
	if G == 0 {
		goto a
	}
	r = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	H = Fn1227(m, b+20, b+68, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58]))) = H
	if H == 0 {
		goto a
	}
	k = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	bi = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	I = Fn1227(m, b+16, b+68, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	J = Fn1227(m, b+12, b+68, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68]))) = J
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		s = 0
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	t = 0
	if L == t {
		P = t
		goto c
	}
	s = t
b:
	m.G0 = b + 80
	return s
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = P
	goto b
a:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		s = v
		goto b
	}
	u = -1
	O = N + u
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		s = u
		goto b
	}
	P = u
	goto c
}
func Fn1596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ax, b, u, I, v, w, J, x, ay, az, K, aA, L, aB, N int32
	var y, O, aC, P, aD, Q, z, R, aE, S, aF, T, A, U, d, V int32
	var B, aG, e, aH, aI, aJ, f, W, X, C, Y, aK, g, aL, Z, aM int32
	var aN, aO, aa, aP, aQ, h, ab, ac, aR, D, E, F, G, aS, i, j int32
	var ad, ae, k, af, ag, l, ah, ai, n, aj, ak, o, al, am, p, aT int32
	var aU, aV, q, an, ao, r, ap, aq, s, ar, as, t, at, au, av, c int32
	var aw, aW, aX, aY int64
	_, _ = aJ, aV
	H = 0
	ax = m.G0
	b = ax - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	u = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == H {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 20318
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+98279, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	av = m.G1
	Fn1375(m, av+20304, 943, av+2201)
	a = m.M
	c = 0
b:
	m.G0 = b + 128
	return c
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i = Fn1597(m, aS, D, E, G, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		c = i
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		c = i
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		c = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = i
	goto b
m:
	if l2 != 1 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	aK = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	if g < 1073741824 {
		goto s
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
o:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = m.G30
	aa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aa {
		goto t
	}
	aP = m.G30
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa + 1
t:
	aQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	h = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	ac = m.G5
	aR = m.G30
	D = ac
	E = ac
	F = h
	G = aR
	goto h
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if f == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	x = 0
	ay = m.G1
	az = Fn1500(m, l3, l1+l2<<2, b+64, x, b+96, l2, v, ay+20318, x)
	a = m.M
	if az < x {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K != 0 {
		y = K
		goto v
	}
	aA = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < L {
		goto w
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = L + 1
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	y = N
v:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		z = O
		goto x
	}
	aC = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < P {
		goto y
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = P + 1
y:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	z = Q
x:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		A = R
		goto z
	}
	aE = m.G30
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < S {
		goto A
	}
	aF = m.G30
	*(*int32)(unsafe.Add(a, uint32(aF))) = S + 1
A:
	T = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	A = T
z:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U != 0 {
		B = U
		goto B
	}
	d = *(*int32)(unsafe.Add(a, uint32(I)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	B = d
B:
	if l2 != 0 {
		D = y
		E = z
		F = B
		G = A
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG != 0 {
		D = y
		E = z
		F = B
		G = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 20318
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, e+98279, b+32)
	a = m.M
	goto c
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	goto n
s:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	if g == 1073741823 {
		goto o
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = g + 2
	goto o
}
func Fn1606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, af, b, ag, t, u, z, v, ah, ai, h, k, aj, ak, al, l int32
	var A, c, B, C, am, an, d, D, E, F, G, H, ao, ap, e, I int32
	var w, J, K, L, aq, ar, as, at, n, au, av, aw, N, O, P, Q int32
	var R, S, T, x, ax, U, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, o, f, V, aJ, aK, aL, W, p, X, Y, Z, q, r, aa, ab int32
	var i, ac, g, s, ad, ae, j int32
	var aM int64
	_, _ = al, aw
	y = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ag = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 49400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+98279, b)
	a = m.M
a:
	Q = m.G1
	Fn1375(m, Q+49386, 1161, Q+2201)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		j = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		j = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = g
	goto d
b:
	ac = m.G1
	Fn1375(m, ac+49386, i, ac+2201)
	a = m.M
	g = 0
	goto c
i:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		i = r
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = r
	goto b
j:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if R == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G17
	if x != ax {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		f = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	f = c
l:
	V = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = Fn1549(m, b+64, 3, aL+6, W<<25>>31+int32(uint32(W)>>2)&7)
	a = m.M
	if p != 0 {
		goto t
	}
	q = f
	r = 1166
	goto i
u:
	P = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= P {
		R = P
		goto j
	}
	q = e
	r = 1165
	goto i
v:
	if h == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
w:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto m
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	F = 1165
	if d == 0 {
		i = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
x:
	H = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483646), int32(0))
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto f
	}
	w = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		K = w
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto f
	}
	K = J
y:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if e == 0 {
		i = F
		goto b
	}
	aq = m.G31
	if e == aq {
		goto n
	}
	ar = m.G30
	if e == ar {
		goto n
	}
	as = m.G5
	if e != as {
		goto u
	}
n:
	at = m.G31
	R = base.B2i32(e == at)
	goto j
g:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	c = l
	goto e
h:
	v = 0
	ah = m.G1
	ai = Fn1500(m, l3, l1+l2<<2, b+64, v, b+60, l2, t, ah+49400, v)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai < v {
		goto v
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 49400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+98279, b+32)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto h
r:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
B:
	g = c
	goto c
s:
	ay = m.G36
	if x != ay {
		goto C
	}
	az = m.G36
	aA = *(*int32)(unsafe.Add(a, uint32(az)+44))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = aB
o:
	if o == 0 {
		i = 1166
		goto b
	}
	f = o
	goto l
C:
	aC = m.G35
	if x == aC {
		aD = m.G35
		aE = *(*int32)(unsafe.Add(a, uint32(aD)+44))
		aF = m.T0[aE].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		o = aF
		goto o
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[78])))
	aI = m.Env.PyObject_Format(m, c, aH)
	a = m.M
	o = aI
	goto o
t:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		g = p
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		g = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	goto c
}
func Fn2263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aq, b, ar, u, v, F, w, as, at, h, r, au, av, aw, s int32
	var G, c, H, ax, x, ay, k, I, t, az, aA, aB, J, K, L, aC int32
	var aD, aE, N, d, aF, O, aG, P, aH, aI, i, Q, R, S, y, T int32
	var U, V, aJ, z, W, aK, aL, X, aM, A, aN, l, Y, Z, aO, aP int32
	var aQ, aa, e, aR, ab, aS, ac, aT, aU, j, ad, ae, af, ag, ah, ai int32
	var aj, aV, B, ak, aW, aX, al, C, D, n, o, p, am, aY, f, g int32
	var an, ao, ap, q int32
	var aZ int64
	_, _ = aw, aB
	E = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	ar = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == E {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 63539
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, t+98279, b)
	a = m.M
a:
	ap = m.G1
	Fn1958(m, ap+63519, 82, ap+1003)
	a = m.M
	q = 0
d:
	m.G0 = b + 80
	return q
b:
	if f == 0 {
		q = g
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		q = g
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		q = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = g
	goto d
c:
	Fn1910(m, n)
	a = m.M
	Fn1910(m, o)
	a = m.M
	am = m.G1
	Fn1958(m, am+63519, p, am+1003)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aY
	g = 0
	goto b
e:
	n = 0
	o = C
	p = D
	goto c
j:
	C = 0
	D = 83
	goto e
f:
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[82])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if P == 0 {
		goto s
	}
	aH = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	i = aH
t:
	Q = 83
	if i != 0 {
		goto u
	}
	n = d
	o = 0
	p = Q
	goto c
v:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto w
	}
	aC = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_GivenExceptionMatches(m, L, aD)
	a = m.M
	if aE == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	N = Fn1978(m, x)
	a = m.M
	if N == 0 {
		goto j
	}
	d = N
	goto f
x:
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
g:
	H = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[80])))
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[81])))
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ax, x, ay)
	a = m.M
	if k == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		d = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	d = k
	goto f
h:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	c = s
	goto g
i:
	w = 0
	as = m.G1
	at = Fn2256(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, as+63539, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at < w {
		goto x
	}
	if l2 != 0 {
		c = h
		goto g
	}
	if h != 0 {
		c = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 63539
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, r+98279, b+32)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
s:
	aI = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	i = aI
	goto t
u:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	y = 0
	T = Fn2264(m, c, i)
	a = m.M
	if T < y {
		n = y
		o = i
		p = Q
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if T == 0 {
		goto A
	}
	aJ = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[83])))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		f = c
		g = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[83])))
	f = c
	g = aL
	goto b
A:
	X = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[80])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[81])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if l == 0 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		e = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	e = l
m:
	aR = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[84])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ac == 0 {
		goto C
	}
	aT = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	j = aT
D:
	ad = 85
	if j == 0 {
		n = y
		o = e
		p = ad
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ag = 0
	ah = Fn2264(m, c, j)
	a = m.M
	if ag <= ah {
		goto E
	}
	n = j
	o = ag
	p = ad
	goto c
o:
	C = 0
	D = 85
	goto e
B:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto F
	}
	aO = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, Z, aP)
	a = m.M
	if aQ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	aa = Fn1978(m, A)
	a = m.M
	if aa == 0 {
		goto o
	}
	e = aa
	goto m
C:
	aU = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	j = aU
	goto D
E:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if ah == 0 {
		goto G
	}
	aV = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[85])))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ak {
		f = c
		g = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[85])))
	f = c
	g = aX
	goto b
G:
	al = m.Env.PyObject_Repr(m, c)
	a = m.M
	if al != 0 {
		f = c
		g = al
		goto b
	}
	C = 0
	D = 88
	goto e
}
func Fn2474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, A, am, j, B, r, C, s, D, t, an, ao, u, E, v int32
	var F, k, ap, aq, ar, w, as, at, G, x, y, H, au, I, J, z int32
	var d, e, av, aw, ax, ay, K, g, c, L, az, aA, l, N, O, P int32
	var Q, R, S, aB, aC, n, T, U, V, W, X, Y, Z, aa, ab, f int32
	var ac, ad, ae, af, h, o, aD, aE, aF, p, ag, ah, q, ai, aj, ak int32
	var i int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto h
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 67819
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ak = m.G1
	Fn1958(m, ak+67785, 1980, ak+1003)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 67819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+98279, b+32)
	a = m.M
	goto b
s:
	h = d + 2
	goto a
t:
	h = d + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l != 0 {
		goto v
	}
	aa = 1982
w:
	ab = m.G1
	Fn1958(m, ab+67785, aa, ab+1003)
	a = m.M
	f = 0
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if g == 0 {
		i = f
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		i = f
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = f
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto y
	}
	z = I
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av == 0 {
		h = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aw != 0 {
		goto A
	}
	h = d + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn2256(m, l3, B, b+56, w, b+72, l2, j, as+67819, w)
	a = m.M
	if at < w {
		goto b
	}
	goto l
g:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	an = m.G1
	ao = Fn2256(m, l3, B, b+56, t, b+72, l2, j, an+67819, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
A:
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ay == 0 {
		goto t
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto z
	}
	goto e
v:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
F:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if n == 0 {
		aa = 1983
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		f = X
		goto j
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	f = Z
	goto j
}
func Fn3232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aq, b, ar, u, v, B, as, at, g, o, au, av, aw, p, C int32
	var e, D, ax, w, ay, k, E, q, az, aA, aB, F, G, H, aC, aD int32
	var aE, I, c, aF, J, aG, K, aH, aI, d, r, L, aJ, aK, x, y int32
	var N, O, P, Q, l, R, i, S, T, f, U, V, W, X, z, aL int32
	var Y, aM, Z, aN, aO, aa, s, ab, aP, ac, aQ, ad, aR, aS, aT, aU int32
	var ae, af, ag, ah, ai, aj, ak, al, h, am, j, t, an, ao, ap, n int32
	var aV int64
	_, _ = aw, aB
	A = 0
	aq = m.G0
	b = aq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	ar = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == A {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+98279, b)
	a = m.M
b:
	ap = m.G1
	Fn3033(m, ap+79218, 167, ap+1449)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		n = j
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		n = j
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		n = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = j
	goto c
a:
	am = m.G1
	Fn3033(m, am+79218, h, am+1449)
	a = m.M
	j = 0
	goto d
e:
	h = 168
	goto a
f:
	aF = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[93])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if K == 0 {
		goto r
	}
	aH = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	d = aH
s:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto t
	}
	if 1073741823 < r {
		goto k
	}
	L = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = m.G43
	if aJ == aK {
		goto u
	}
	l = d
	R = b + 60
	i = 0
	S = -2147483648
v:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	f = Fn3032(m, l, R, S)
	a = m.M
	if i == T {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	z = 168
	if f == 0 {
		h = z
		goto a
	}
	aL = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[94])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+76))
	if Z == 0 {
		goto w
	}
	aN = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, e, Y, f)
	a = m.M
	aa = aN
x:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa < 0 {
		goto y
	}
	if 1073741823 < s {
		goto m
	}
	ab = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aP = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[95])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if ad == 0 {
		goto z
	}
	aR = m.G30
	aS = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, aR)
	a = m.M
	ae = aS
A:
	if 0 <= ae {
		goto B
	}
	h = 169
	goto a
C:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto D
	}
	aC = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_GivenExceptionMatches(m, H, aD)
	a = m.M
	if aE == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	I = Fn3040(m, w)
	a = m.M
	if I == 0 {
		goto e
	}
	c = I
	goto f
E:
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
h:
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	w = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ax, w, ay)
	a = m.M
	if k == 0 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	c = k
	goto f
i:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	e = p
	goto h
j:
	as = m.G1
	at = Fn3205(m, l3, l1+l2<<2, b+56, b+52, l2, u, as+81865)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at < 0 {
		goto E
	}
	if l2 != 0 {
		e = g
		goto h
	}
	if g != 0 {
		e = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+98279, b+32)
	a = m.M
	goto b
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
r:
	aI = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	d = aI
	goto s
n:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
t:
	aj = 168
	if 1073741823 < r {
		h = aj
		goto a
	}
	ak = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		h = aj
		goto a
	}
	al = c
	goto n
u:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
I:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	l = x
	R = b + 56
	i = y
	S = 1
	goto v
w:
	aO = m.Env.PyObject_SetAttr(m, e, Y, f)
	a = m.M
	aa = aO
	goto x
y:
	if 1073741823 < s {
		h = z
		goto a
	}
	ai = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai == 0 {
		al = f
		goto n
	}
	h = z
	goto a
z:
	aT = m.G30
	aU = m.Env.PyObject_SetAttr(m, e, ac, aT)
	a = m.M
	ae = aU
	goto A
B:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		j = af
		goto d
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	j = ah
	goto d
}
func Fn3243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 31172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+98279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn3033(m, aq+31148, 303, aq+1449)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 31172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+98279, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[98])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+797476+T<<2)+1572))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	p = Fn3207(m, aK, aJ+1686, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn3205(m, l3, F, b+56, b+72, l2, l, az+31172)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn3205(m, l3, F, b+56, b+72, l2, l, au+31172)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn3033(m, ac+31148, 303, ac+1449)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn3244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, aA, b, c, aB, aC, F, aD, aE, aF, u, G, aG, d, aH, aI int32
	var v, w, H, I, J, K, i, l, L, N, O, x, P, Q, R, S int32
	var T, U, y, j, aJ, aK, aL, aM, z, V, aN, e, aO, aP, W, X int32
	var k, Y, Z, aQ, aR, n, aa, ab, ac, ad, ae, af, A, ag, ah, q int32
	var ai, aj, o, p, ak, al, B, C, am, an, h, r, f, s, ao, ap int32
	var aq, ar, as, at, D, au, av, aS, aT, E, aw, aU, ax, g, aV, ay int32
	var aW, az int32
	t = 0
	aA = m.G0
	b = aA - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		az = t
	}
u:
	m.G0 = b + 16
	return az
g:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = aW
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3044(m, l0)
	a = m.M
	goto g
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aV == 0 {
		goto b
	}
	ay = m.G1
	Fn3213(m)
	a = m.M
	Fn3033(m, ay+31172, g, ay+1449)
	a = m.M
	goto b
h:
	y = T
	j = U
i:
	switch y {
	case 0:
		goto v
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		e = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aN
w:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = m.G43
	if aO == aP {
		goto x
	}
	h = e
	r = -2147483648
	f = 0
	s = b + 8
c:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	ap = Fn3032(m, h, s, r)
	a = m.M
	if f == ao {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if ap != 0 {
		goto y
	}
	g = 314
	goto a
t:
	if l2 != 0 {
		goto z
	}
	g = 313
	goto a
s:
	aC = m.G5
	if l2 == aC {
		goto A
	}
	F = 303
	if l2 == 0 {
		g = F
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+64609)
	a = m.M
	g = F
	goto a
A:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		d = u
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = aG
B:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = m.G43
	if aH == aI {
		goto C
	}
	i = 0
	l = d
	L = -2147483648
	N = b + 8
D:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	x = Fn3032(m, l, N, L)
	a = m.M
	if i == O {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if x != 0 {
		goto E
	}
	g = 311
	goto a
C:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
F:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
G:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	i = w
	l = v
	L = 1
	N = b + 4
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	T = 0
	U = x
	goto h
z:
	T = 1
	U = t
	goto h
H:
	y = 0
	j = aS
	goto i
I:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aw {
		ax = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aw + 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = aU
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	Fn2999(m, aT)
	a = m.M
	goto b
x:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
K:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
L:
	B = 1
	C = b + 4
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		h = o
		r = B
		f = p
		s = C
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		h = o
		r = B
		f = p
		s = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = o
	r = B
	f = p
	s = C
	goto c
M:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
N:
	g = 312
	goto a
m:
	if X != 0 {
		goto I
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
O:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	n = m.Env.PyObject_VectorcallMethod(m, aR, b+4, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ac = 313
	if n == 0 {
		g = ac
		goto a
	}
	ad = Fn3212(m, l0, n, b+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if ad == 1 {
		goto M
	}
	if ad != 0 {
		g = ac
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = 1
	goto i
P:
	W = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if W < 0 {
		goto N
	}
	X = W
	goto m
v:
	aJ = m.G31
	if j == aJ {
		goto q
	}
	aK = m.G30
	if j == aK {
		goto q
	}
	aL = m.G5
	if j != aL {
		goto P
	}
q:
	aM = m.G31
	X = base.B2i32(j == aM)
	goto m
y:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	goto H
}
func Fn3601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, w, H, x, I, au, av, y, J, z, K int32
	var n, aw, ax, ay, az, aA, L, A, B, N, aB, O, P, C, f, g int32
	var aC, aD, aE, aF, Q, R, o, D, E, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, v int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 5450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+98279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn3470(m, ar+5429, 125, ar+1529)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 5450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+98279, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[108])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[109])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 32 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[109]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+800420+U<<2)+936))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	p = Fn3603(m, aK, aJ+1943, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		j = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn3576(m, l3, G, b+56, b+72, l2, l, az+5450)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	au = m.G1
	av = Fn3576(m, l3, G, b+56, b+72, l2, l, au+5450)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn3470(m, ad+5429, 125, ad+1529)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn3623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, B, ar, C, s, t, D, u, E, as, at, F, j, G, v int32
	var au, k, av, aw, ax, l, H, I, n, J, w, x, K, o, L, c int32
	var y, N, ay, O, az, P, aA, d, aB, Q, R, S, aC, aD, aE, p int32
	var T, U, V, aF, e, aG, aH, z, A, W, X, Y, Z, f, aa, g int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, h, q, am, an, r int32
	var ao, ap, i int32
	var aI int64
	_, _, _ = ax, aB, aE
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aI = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 14645
	aB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	Q = d + 5792
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if l2 < 1 {
		goto u
	}
	R = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if l2 < 1 {
		goto w
	}
	S = d + 24710
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, d+98279, b)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	V = m.G1
	Fn3470(m, V+14560, 295, V+1529)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
l:
	if e == 0 {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G43
	if aG == aH {
		goto z
	}
	f = 0
	aa = b + 60
	g = c
	ab = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ac = Fn3467(m, g, aa, ab)
	a = m.M
	if f == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if ac == 0 {
		goto c
	}
	h = ac
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = h
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		i = h
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = h
	goto b
C:
	aF = m.Env.PyObject_GetAttr(m, y, O)
	a = m.M
	e = aF
	goto l
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
D:
	ay = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[117])))
	az = *(*int32)(unsafe.Add(a, uint32(y)+4))
	P = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if P == 0 {
		goto C
	}
	aA = m.T0[P].(func(*base.Module, int32, int32) int32)(m, y, O)
	a = m.M
	e = aA
	goto l
i:
	switch l2 + -1 {
	case 0:
		w = 0
		goto o
	case 1:
		goto E
	default:
		goto r
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
j:
	as = m.G1
	at = Fn3576(m, l3, l1+l2<<2, b+56, b+72, l2, s, as+14645)
	a = m.M
	if at < 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		v = F
		goto F
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	v = j
F:
	if l2 != 0 {
		c = v
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		c = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 14645
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, k+98279, b+32)
	a = m.M
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto j
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if w != 0 {
		c = w
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(C)+8))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto d
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	w = n
	goto o
s:
	Q = d + 6863
	goto t
u:
	R = 1
	goto v
w:
	S = d + 98896
	goto x
c:
	al = m.G1
	Fn3470(m, al+14560, 296, al+1529)
	a = m.M
	h = 0
	goto B
y:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
z:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
M:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
N:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	f = A
	aa = b + 56
	g = z
	ab = 2
	goto A
}
func Fn4037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 9690
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+98279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn3792(m, aq+9644, 699, aq+969)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+98279, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[121]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+802388+T<<2)+3116))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	p = Fn3991(m, aK, aJ+2153, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn3958(m, l3, F, b+56, b+72, l2, l, az+9690)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn3958(m, l3, F, b+56, b+72, l2, l, au+9690)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn3792(m, ac+9644, 699, ac+969)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, am, b, A, r, s, B, t, C, u, D, an, ao, E, ap, F int32
	var aq, G, h, ar, v, as, i, H, w, x, I, y, J, at, K, au int32
	var L, f, av, N, O, aw, ax, ay, d, az, P, g, e, aA, Q, aB int32
	var aC, c, R, aD, aE, S, T, z, U, V, W, X, j, Y, Z, aa int32
	var ab, ac, ad, ae, k, aF, aG, aH, l, af, ag, n, ah, ai, o, aj int32
	var ak, al, p int32
	var aI, aJ int64
	_, _, _ = av, ay, aH
	q = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 40018
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24710
	av = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	N = f + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto t
	}
	O = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, f+98279, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	al = m.G1
	Fn4117(m, al+39931, 93, al+1880)
	a = m.M
	p = 0
f:
	m.G0 = b + 96
	return p
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 40018
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24710
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+98279, b+32)
	a = m.M
	goto c
a:
	az = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[129])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if Q == 0 {
		goto v
	}
	aB = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	c = aB
w:
	if c == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aE, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto g
	}
	z = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		V = z
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto g
	}
	V = U
z:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if S != 0 {
		j = S
		goto A
	}
x:
	X = m.G1
	Fn4117(m, X+39931, 95, X+1880)
	a = m.M
	j = 0
A:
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
	if g == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		p = j
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		p = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = j
	goto f
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto o
	case 1:
		goto B
	default:
		goto q
	}
j:
	an = m.G1
	ao = Fn4188(m, l3, l1+l2<<2, b+64, b+80, l2, r, an+40018)
	a = m.M
	if ao < 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		h = E
		goto C
	}
	ap = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < F {
		goto D
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = F + 1
D:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	h = G
C:
	if 1 < uint32(l2) {
		d = h
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ar == 0 {
		ae = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = h
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if as == 0 {
		ae = v
		goto m
	}
	d = h
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	at = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < K {
		goto J
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = K + 1
J:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	d = L
	goto a
B:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	w = i
	goto o
r:
	N = f + 6863
	goto s
t:
	O = 2
	goto u
v:
	aC = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	c = aC
	goto w
}
func Fn4501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, w, J, x, K, y, aw, ax, z, L, A int32
	var N, n, ay, az, aA, B, aB, aC, O, C, D, P, aD, Q, R, E int32
	var f, g, aE, aF, aG, aH, S, T, o, F, G, U, aI, V, W, c int32
	var aJ, aK, X, Y, Z, aa, d, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, e, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, v int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 42653
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+98279, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn4344(m, at+42626, 148, at+1095)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 42653
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+98279, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 36 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134]))) = W
	c = *(*int32)(unsafe.Add(a, uint32(V+807844+W<<2)+1080))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	aJ = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	p = Fn4493(m, aM, aL+2467, aN, d, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = d
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		e = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae == 0 {
		aj = p
		ak = d
		goto m
	}
	e = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = e
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = e
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	B = 0
	aB = m.G1
	aC = Fn4471(m, l3, I, b+56, B, b+72, l2, l, aB+42653, B)
	a = m.M
	if aC < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aw = m.G1
	ax = Fn4471(m, l3, I, b+56, y, b+72, l2, l, aw+42653, y)
	a = m.M
	if ax < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	e = aj
	goto f
h:
	af = m.G1
	Fn4344(m, af+42626, 148, af+1095)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		e = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		e = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		d = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn4666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, I, ao, l, J, v, K, w, L, x, ap, aq, y, N, z int32
	var O, n, ar, as, at, A, au, av, P, B, C, Q, aw, R, S, D int32
	var e, f, ax, ay, az, aA, T, aB, i, d, aC, aD, aE, o, aF, g int32
	var E, U, aG, V, W, F, aH, aI, X, aJ, aK, aL, p, aM, Y, Z int32
	var G, aN, aO, aa, H, ab, aP, aQ, aR, q, aS, aT, ac, aU, aV, aW int32
	var aX, c, ad, h, r, ae, af, ag, ah, j, s, aY, aZ, a0, t, ai int32
	var aj, u, ak, al, am, k int32
	var a1 int64
	_, _ = at, a0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	a1 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto d
	}
	if l == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 30900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+98279, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	am = m.G1
	Fn4538(m, am+30871, 244, am+1246)
	a = m.M
	k = 0
f:
	m.G0 = b + 80
	return k
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 30900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24710
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+98279, b+32)
	a = m.M
	goto d
r:
	j = e + 2
	goto b
s:
	j = e + 3
	goto b
g:
	aB = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[142])))
	if aC == 0 {
		goto t
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aD&64 == 0 {
		goto u
	}
t:
	aE = m.G64
	o = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = m.G31
	if d == o {
		c = aF
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto v
	}
	E = d
w:
	if E == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(E)+128))
	aG = m.G31
	if U != o {
		E = U
		goto w
	}
	c = aG
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		h = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	h = c
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if i == 0 {
		k = h
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		k = h
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		k = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = h
	goto f
m:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto y
	}
	B = l2
	C = b + 72 + l2<<2
	Q = P
z:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == 0 {
		j = B
		goto b
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto z
	}
	D = R
y:
	if uint32(l2+1) < 3 {
		goto g
	}
	e = D
	f = b + 72 + D<<2
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if ax == 0 {
		j = e
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ay != 0 {
		goto B
	}
	j = e + 1
	goto b
o:
	A = 0
	au = m.G1
	av = Fn4639(m, l3, J, b+56, A, b+72, l2, l, au+30900, A)
	a = m.M
	if av < A {
		goto d
	}
	goto m
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto g
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ap = m.G1
	aq = Fn4639(m, l3, J, b+56, x, b+72, l2, l, ap+30900, x)
	a = m.M
	if aq < x {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
B:
	az = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if az == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aA == 0 {
		goto s
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto A
	}
	goto g
c:
	aX = m.G30
	c = aX
	goto a
G:
	aU = m.G65
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.G31
	if d == aV {
		c = aW
		goto a
	}
	goto c
u:
	q = 0
	aS = m.G23
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn4570(m, aT, q, q, q)
	a = m.M
	ac = m.G1
	Fn4538(m, ac+30871, 245, ac+1246)
	a = m.M
	h = q
	goto l
n:
	aL = m.G65
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = m.G31
	if d == p {
		c = aM
		goto a
	}
	if g == 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Y < 1 {
		goto c
	}
	Z = Y
	G = g + 16
I:
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	aO = m.G31
	if aN == p {
		c = aO
		goto a
	}
	aa = Z + -1
	if aa == 0 {
		goto c
	}
	Z = aa
	G = G + 4
	goto I
x:
	aJ = m.G14
	aK = m.G31
	if o == aJ {
		c = aK
		goto a
	}
	goto n
v:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V < 1 {
		goto G
	}
	W = V
	F = g + 16
J:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	aI = m.G31
	if aH == o {
		c = aI
		goto a
	}
	X = W + -1
	if X == 0 {
		goto n
	}
	W = X
	F = F + 4
	goto J
H:
	H = d
K:
	if H == 0 {
		goto L
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+128))
	aP = m.G31
	if ab != p {
		H = ab
		goto K
	}
	c = aP
	goto a
L:
	aQ = m.G14
	aR = m.G31
	if p == aQ {
		c = aR
		goto a
	}
	goto c
	goto c
}
func Fn4932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, H, aw, l, I, w, J, x, K, y, ax, ay, z, L, A int32
	var N, n, az, aA, aB, B, aC, aD, O, C, D, P, aE, Q, R, E int32
	var f, g, aF, aG, aH, aI, S, T, o, F, G, U, aJ, V, W, c int32
	var aK, aL, X, Y, Z, aa, d, ab, ac, aM, p, aN, aO, ad, aP, q int32
	var ae, af, i, ag, ah, ai, aj, ak, al, e, r, am, an, s, ao, ap int32
	var j, t, aQ, aR, aS, u, aq, ar, v, as, at, au, k int32
	var aT, h int64
	_, _, _ = aB, aK, aS
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 31172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	au = m.G1
	Fn4709(m, au+31125, 449, au+1425)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 31172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24710
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+98279, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[145])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[146])))
	if U < 1 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aJ != 52 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[146]))) = W
	c = *(*int32)(unsafe.Add(a, uint32(V+810052+W<<2)+2204))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aK = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aM = m.G2
	p = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	q = Fn4921(m, aN, aM+2696, aO, d, ad, ad, aP)
	a = m.M
	if q == 0 {
		i = d
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		e = q
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af == 0 {
		ak = q
		al = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		k = e
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		k = e
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if aE == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
y:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF == 0 {
		j = f
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aG != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	B = 0
	aC = m.G1
	aD = Fn4877(m, l3, I, b+56, B, b+72, l2, l, aC+31172, B)
	a = m.M
	if aD < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	ax = m.G1
	ay = Fn4877(m, l3, I, b+56, y, b+72, l2, l, ax+31172, y)
	a = m.M
	if ay < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aH == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aI == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = ak
	goto f
h:
	ag = m.G1
	Fn4709(m, ag+31125, 449, ag+1425)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		e = 0
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		e = aj
		goto f
	}
	ak = aj
	al = i
	goto m
l:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		d = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn5213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, as, b, at, y, z, H, au, av, f, t, aw, ax, ay, u, I int32
	var g, az, J, aA, K, aB, v, aC, aD, aE, L, N, aF, e, l, O int32
	var aG, A, aH, n, P, Q, B, aI, aJ, aK, C, R, c, aL, S, aM int32
	var T, aN, aO, h, U, V, D, E, W, X, Y, aP, F, aQ, o, Z int32
	var aa, aR, aS, aT, ab, d, aU, ac, aV, ad, aW, aX, i, ae, af, ag int32
	var w, ah, ai, x, aj, ak, aY, aZ, p, al, am, j, k, an, ao, q int32
	var r, ap, aq, ar, s int32
	var a0 int64
	_, _ = ay, aE
	G = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	at = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == G {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 73261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, v+98279, b)
	a = m.M
a:
	ar = m.G1
	Fn5106(m, ar+73236, 72, ar+883)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
h:
	l = 0
	if e == l {
		j = l
		k = l
		goto b
	}
	O = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
	A = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[154])))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aG, A, aH)
	a = m.M
	if n == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		c = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	c = n
i:
	aL = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[155])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if T == 0 {
		goto t
	}
	aN = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	h = aN
u:
	if h != 0 {
		goto v
	}
	am = c
w:
	j = 0
	k = am
b:
	Fn5088(m, e)
	a = m.M
	Fn5088(m, k)
	a = m.M
	Fn5088(m, j)
	a = m.M
	an = m.G1
	Fn5106(m, an+73236, 74, an+883)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ao == 0 {
		s = l
		goto c
	}
	q = ao
	r = l
j:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		s = r
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
x:
	aF = m.Env.PyObject_GetAttr(m, g, J)
	a = m.M
	e = aF
	goto h
y:
	if f == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	az = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[152])))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if K == 0 {
		goto x
	}
	aB = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, J)
	a = m.M
	e = aB
	goto h
f:
	if l2 != 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	g = u
	goto e
g:
	au = m.G1
	av = Fn5200(m, l3, l1+l2<<2, b+64, b+76, l2, y, au+73261)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto y
	}
	if l2 != 0 {
		g = f
		goto e
	}
	if f != 0 {
		g = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 73261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, t+98279, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto g
s:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto B
	}
	B = 0
	aI = m.G11
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, Q, aJ)
	a = m.M
	if aK == B {
		j = B
		k = B
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	C = 0
	R = Fn5109(m, A)
	a = m.M
	if R == C {
		j = C
		k = C
		goto b
	}
	c = R
	goto i
t:
	aO = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	h = aO
	goto u
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	D = 0
	E = Fn5214(m, e, h)
	a = m.M
	if E < D {
		j = h
		k = D
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if E != 0 {
		x = E
		goto d
	}
	Y = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[153])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[154])))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aP, F, aQ)
	a = m.M
	if o == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		d = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	d = o
m:
	aU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[156])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ad == 0 {
		goto D
	}
	aW = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, d, ac)
	a = m.M
	i = aW
E:
	if i == 0 {
		j = d
		k = D
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ag = 0
	w = Fn5214(m, e, i)
	a = m.M
	if ag <= w {
		goto F
	}
	j = ag
	k = i
	goto b
o:
	am = 0
	goto w
d:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aY = m.G30
	aZ = m.G31
	if x != 0 {
		goto G
	}
	p = aY
H:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		q = g
		r = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	q = g
	r = p
	goto j
C:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto I
	}
	aR = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, aa, aS)
	a = m.M
	if aT == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ab = Fn5109(m, F)
	a = m.M
	if ab == 0 {
		goto o
	}
	d = ab
	goto m
D:
	aX = m.Env.PyObject_GetAttr(m, d, ac)
	a = m.M
	i = aX
	goto E
F:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		x = w
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		x = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = w
	goto d
G:
	p = aZ
	goto H
}
func Fn5293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, am, b, A, r, s, B, t, C, u, D, an, ao, E, ap, F int32
	var aq, G, h, ar, v, as, i, H, w, x, I, y, J, at, K, au int32
	var L, f, av, N, O, aw, ax, ay, d, az, P, g, e, aA, Q, aB int32
	var aC, c, R, aD, aE, S, T, z, U, V, W, X, j, Y, Z, aa int32
	var ab, ac, ad, ae, k, aF, aG, aH, l, af, ag, n, ah, ai, o, aj int32
	var ak, al, p int32
	var aI, aJ int64
	_, _, _ = av, ay, aH
	q = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 40018
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24710
	av = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	N = f + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if l2 < 2 {
		goto t
	}
	O = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, f+98279, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	al = m.G1
	Fn5247(m, al+39985, 19, al+910)
	a = m.M
	p = 0
f:
	m.G0 = b + 96
	return p
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 40018
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24710
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+98279, b+32)
	a = m.M
	goto c
a:
	az = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[159])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if Q == 0 {
		goto v
	}
	aB = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	c = aB
w:
	if c == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, aE, b+64, int32(-2147483645), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto g
	}
	z = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		V = z
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto g
	}
	V = U
z:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if S != 0 {
		j = S
		goto A
	}
x:
	X = m.G1
	Fn5247(m, X+39985, 21, X+910)
	a = m.M
	j = 0
A:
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
	if g == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		p = j
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		p = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = j
	goto f
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto o
	case 1:
		goto B
	default:
		goto q
	}
j:
	an = m.G1
	ao = Fn5288(m, l3, l1+l2<<2, b+64, b+80, l2, r, an+40018)
	a = m.M
	if ao < 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E != 0 {
		h = E
		goto C
	}
	ap = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < F {
		goto D
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = F + 1
D:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	h = G
C:
	if 1 < uint32(l2) {
		d = h
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ar == 0 {
		ae = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = h
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if as == 0 {
		ae = v
		goto m
	}
	d = h
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	at = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < K {
		goto J
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = K + 1
J:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	d = L
	goto a
B:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	w = i
	goto o
r:
	N = f + 6863
	goto s
t:
	O = 2
	goto u
v:
	aC = m.Env.PyObject_GetAttr(m, e, P)
	a = m.M
	c = aC
	goto w
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, ax, b, d, y, z, f, A, B, ay, w, x, C, D, E, az int32
	var aA, g, F, G, H, I, J, K, L, N, O, P, s, Q, t, aB int32
	var aC, aD, i, aE, R, aF, S, aG, aH, h, p, aI, T, aJ, U, aK int32
	var aL, c, V, W, e, aM, X, aN, aO, Y, aP, aQ, aR, aS, Z, u int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, k, l, aj, ak, q, r, al int32
	var am, o, an, ao, ap, aq, ar, v, aT, aU, aV, as, at, au, av, aw int32
	var n int32
	var aW int64
	_, _ = aD, aV
	j = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == j {
		n = j
		goto b
	}
	y = 1
	if y < l2 {
		goto r
	}
	z = y
s:
	f = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if f != 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		n = j
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		ar = j
		goto f
	}
	n = j
b:
	m.G0 = b + 80
	return n
a:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aw = m.G1
	Fn5357(m, aw+9444, 73, aw+1957)
	a = m.M
	n = j
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 9475
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+98279, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = ar
	goto b
t:
	ay = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	if l2 == 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
u:
	D = 1
	if l2 < D {
		goto w
	}
	E = D
x:
	az = m.G1
	aA = Fn5397(m, l3, l1+l2<<2, b+64, d, b+76, E, w, az+9475, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA < 0 {
		goto y
	}
	if 0 < l2 {
		i = g
		goto d
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto z
	}
	G = l2
	H = F
A:
	if g == 0 {
		goto i
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto A
	}
	K = I
z:
	if uint32(l2+6) < 7 {
		i = g
		goto d
	}
	L = K + -1
B:
	if g == 0 {
		goto i
	}
	N = L + 8
	if N != 0 {
		L = N
		goto B
	}
	i = g
d:
	aE = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[162])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if S == 0 {
		goto C
	}
	aG = m.T0[S].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	h = aG
D:
	p = 0
	if h == p {
		k = p
		l = p
		goto c
	}
	aI = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[163])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if U == 0 {
		goto E
	}
	aK = m.T0[U].(func(*base.Module, int32, int32) int32)(m, h, T)
	a = m.M
	c = aK
F:
	if c != 0 {
		goto G
	}
	k = 0
	l = h
c:
	Fn5346(m, l)
	a = m.M
	Fn5346(m, k)
	a = m.M
	aj = m.G1
	Fn5357(m, aj+9444, 74, aj+1957)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak == 0 {
		o = p
		goto e
	}
	q = ak
	r = p
k:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		o = r
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		o = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	o = r
e:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		n = o
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		n = o
		goto b
	}
	ar = o
	goto f
r:
	z = l2
	goto s
j:
	if l2 < 1 {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	i = s
	goto d
w:
	E = l2
	goto x
y:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 9475
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, t+98279, b)
	a = m.M
	goto a
C:
	aH = m.Env.PyObject_GetAttr(m, i, R)
	a = m.M
	h = aH
	goto D
E:
	aL = m.Env.PyObject_GetAttr(m, h, T)
	a = m.M
	c = aL
	goto F
G:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		k = c
		l = 0
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+64))
	if X == 0 {
		goto J
	}
	aN = m.G1
	aO = m.Env.Py_EnterRecursiveCall(m, aN+15237)
	a = m.M
	if aO != 0 {
		k = c
		l = e
		goto c
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		u = Y
		goto n
	}
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP != 0 {
		k = c
		l = e
		goto c
	}
	aQ = m.G1
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+46857)
	a = m.M
	k = c
	l = e
	goto c
n:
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
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		q = i
		r = ag
		goto k
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	q = i
	r = ai
	goto k
J:
	Z = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if Z == 0 {
		k = c
		l = e
		goto c
	}
	u = Z
	goto n
}
func Fn6151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, as, b, at, t, u, D, v, au, av, h, o, aw, ax, ay, p int32
	var E, d, F, G, az, aA, c, H, I, J, aB, aC, aD, aE, q, aF int32
	var aG, aH, K, L, N, O, P, Q, r, aI, aJ, f, aK, R, aL, S int32
	var aM, aN, g, s, T, aO, aP, w, x, U, V, W, X, Y, i, y int32
	var Z, aQ, aR, j, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, z, A, e, an, B, ao, k, l, ap, aq, ar, n int32
	var aS int64
	_, _ = ay, aH
	C = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	at = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == C {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 74425
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+98279, b)
	a = m.M
b:
	ar = m.G1
	Fn6097(m, ar+74385, 16, ar+1329)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		n = k
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = k
	goto c
a:
	an = m.G1
	Fn6097(m, an+74385, e, an+1329)
	a = m.M
	B = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == B {
		n = B
		goto c
	}
	k = B
	l = ao
	goto d
e:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = z
	goto a
r:
	if 1073741823 < s {
		e = r
		goto a
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	am = 18
	if al != 0 {
		e = am
		goto a
	}
	z = am
	A = f
	goto e
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		e = J
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	ak = 17
	if aj == 0 {
		z = ak
		A = c
		goto e
	}
	e = ak
	goto a
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if O != 0 {
		goto t
	}
	r = 18
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[166])))
	f = Fn6089(m, aJ)
	a = m.M
	if f == 0 {
		e = r
		goto a
	}
	aK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[167])))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if S == 0 {
		goto u
	}
	aM = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	g = aM
v:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto r
	}
	if 1073741823 < s {
		goto k
	}
	T = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = m.G43
	if aO == aP {
		goto w
	}
	Y = b + 60
	i = g
	y = 0
	Z = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	j = Fn6100(m, i, Y, Z)
	a = m.M
	Fn6080(m, y)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if j == 0 {
		e = r
		goto a
	}
	Fn6145(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		e = r
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	ae = 18
	if ad == 0 {
		z = ae
		A = j
		goto e
	}
	e = ae
	goto a
y:
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < 0 {
		goto s
	}
	O = N
	goto i
z:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
A:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	J = 17
	if c == 0 {
		e = J
		goto a
	}
	aB = m.G31
	if c == aB {
		goto n
	}
	aC = m.G30
	if c == aC {
		goto n
	}
	aD = m.G5
	if c != aD {
		goto y
	}
n:
	aE = m.G31
	O = base.B2i32(c == aE)
	goto i
g:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto f
h:
	v = 0
	au = m.G1
	av = Fn6144(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, au+74425, v)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < v {
		goto z
	}
	if l2 != 0 {
		d = h
		goto f
	}
	if h != 0 {
		d = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 74425
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+98279, b+32)
	a = m.M
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
t:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		k = af
		l = d
		goto d
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	k = ah
	l = d
	goto d
u:
	aN = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	g = aN
	goto v
w:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
D:
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
E:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	Y = b + 56
	i = w
	y = x
	Z = 2
	goto x
}
func Fn6152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, as, b, at, t, u, D, v, au, av, h, o, aw, ax, ay, p int32
	var E, d, F, G, az, aA, c, H, I, J, aB, aC, aD, aE, q, aF int32
	var aG, aH, K, L, N, O, P, Q, r, aI, aJ, f, aK, R, aL, S int32
	var aM, aN, g, s, T, aO, aP, w, x, U, V, W, X, Y, i, y int32
	var Z, aQ, aR, j, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, z, A, e, an, B, ao, k, l, ap, aq, ar, n int32
	var aS int64
	_, _ = ay, aH
	C = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	at = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == C {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 58496
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+98279, b)
	a = m.M
b:
	ar = m.G1
	Fn6097(m, ar+58456, 20, ar+1329)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		n = k
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = k
	goto c
a:
	an = m.G1
	Fn6097(m, an+58456, e, an+1329)
	a = m.M
	B = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == B {
		n = B
		goto c
	}
	k = B
	l = ao
	goto d
e:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = z
	goto a
r:
	if 1073741823 < s {
		e = r
		goto a
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	am = 22
	if al != 0 {
		e = am
		goto a
	}
	z = am
	A = f
	goto e
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		e = J
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	ak = 21
	if aj == 0 {
		z = ak
		A = c
		goto e
	}
	e = ak
	goto a
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if O != 0 {
		goto t
	}
	r = 22
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[166])))
	f = Fn6089(m, aJ)
	a = m.M
	if f == 0 {
		e = r
		goto a
	}
	aK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[167])))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if S == 0 {
		goto u
	}
	aM = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	g = aM
v:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto r
	}
	if 1073741823 < s {
		goto k
	}
	T = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = m.G43
	if aO == aP {
		goto w
	}
	Y = b + 60
	i = g
	y = 0
	Z = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	j = Fn6100(m, i, Y, Z)
	a = m.M
	Fn6080(m, y)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if j == 0 {
		e = r
		goto a
	}
	Fn6145(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		e = r
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	ae = 22
	if ad == 0 {
		z = ae
		A = j
		goto e
	}
	e = ae
	goto a
y:
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < 0 {
		goto s
	}
	O = N
	goto i
z:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
A:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	J = 21
	if c == 0 {
		e = J
		goto a
	}
	aB = m.G31
	if c == aB {
		goto n
	}
	aC = m.G30
	if c == aC {
		goto n
	}
	aD = m.G5
	if c != aD {
		goto y
	}
n:
	aE = m.G31
	O = base.B2i32(c == aE)
	goto i
g:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto f
h:
	v = 0
	au = m.G1
	av = Fn6144(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, au+58496, v)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < v {
		goto z
	}
	if l2 != 0 {
		d = h
		goto f
	}
	if h != 0 {
		d = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 58496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+98279, b+32)
	a = m.M
	goto b
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
t:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		k = af
		l = d
		goto d
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	k = ah
	l = d
	goto d
u:
	aN = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	g = aN
	goto v
w:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
D:
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
E:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	Y = b + 56
	i = w
	y = x
	Z = 2
	goto x
}
func Fn6357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, B, an, n, C, u, D, v, E, ao, F, ap, w, G, x int32
	var H, o, aq, ar, as, at, I, au, J, y, z, K, av, L, N, A int32
	var g, h, aw, ax, ay, az, O, d, j, p, P, aA, e, Q, aB, aC int32
	var c, R, S, T, aD, U, aE, V, aF, aG, W, q, X, Y, Z, aa int32
	var ab, ac, i, ad, ae, f, af, ag, k, r, aH, aI, aJ, s, ah, ai int32
	var t, aj, ak, al, l int32
	var aK int64
	_, _ = as, aJ
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	aK = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+98279, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	al = m.G1
	Fn6214(m, al+79642, 138, al+2050)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+98279, b+32)
	a = m.M
	goto b
r:
	k = g + 2
	goto a
s:
	k = g + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	P = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	e = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[174])))
	if e == p {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
u:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[175])))
	c = m.Env.PyObject_Vectorcall(m, aC, b+68, int32(-2147483647), e)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if c != 0 {
		goto v
	}
t:
	T = m.G1
	Fn6214(m, T+79642, 139, T+2050)
	a = m.M
	if d != 0 {
		i = p
		goto f
	}
	f = p
h:
	if j == 0 {
		l = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		l = f
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto d
l:
	J = (2 - l2) & 3
	if J == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 56 + l2<<2
	K = J
x:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if av == 0 {
		k = y
		goto a
	}
	L = y + 1
	N = K + -1
	if N != 0 {
		y = L
		z = z + 4
		K = N
		goto x
	}
	A = L
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = A
	h = b + 56 + A<<2
y:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if aw == 0 {
		k = g
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ax != 0 {
		goto z
	}
	k = g + 1
	goto a
o:
	at = m.G1
	I = 0
	au = Fn6335(m, l3, C, b+64, b+56, l2, n, at+81865, I)
	a = m.M
	if au < I {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	ao = m.G1
	F = 0
	ap = Fn6335(m, l3, C, b+64, b+56, l2, n, ao+81865, F)
	a = m.M
	if ap < F {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto j
z:
	ay = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ay == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if az == 0 {
		goto s
	}
	O = g + 4
	if O != 2 {
		g = O
		h = h + 16
		goto y
	}
	goto e
f:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		f = i
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		f = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = i
	goto h
v:
	aD = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[176])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if V == 0 {
		goto E
	}
	aF = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d, U, c)
	a = m.M
	W = aF
F:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if W < 0 {
		goto G
	}
	if 1073741823 < q {
		goto m
	}
	X = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto f
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto f
E:
	aG = m.Env.PyObject_SetAttr(m, d, U, c)
	a = m.M
	W = aG
	goto F
G:
	if 1073741823 < q {
		goto n
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = m.G1
	Fn6214(m, ac+79642, 139, ac+2050)
	a = m.M
	i = 0
	goto f
}
func Fn6362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, r, c, aP, aQ, C, aR, aS, aT, i, T, aU, aV, aW, s, aX int32
	var aY, U, V, D, t, W, aZ, X, u, Y, Z, aa, a0, j, E, h int32
	var a1, ab, a2, F, ac, G, ad, ae, H, I, af, n, J, ag, ah, a3 int32
	var a4, a5, ai, d, aj, ak, v, al, am, a6, an, K, a7, ao, a8, a9 int32
	var b, L, ap, ba, N, bb, p, aq, ar, bc, bd, be, as, k, at, au int32
	var av, aw, bf, O, bg, q, ax, ay, bh, bi, bj, az, o, aA, aB, aC int32
	var aD, aE, l, w, aF, aG, x, aH, aI, bk, bl, y, aJ, z, aK, aL int32
	var P, Q, A, aM, e, f, g, R, bm, aN, B, S int32
	_ = aW
	aO = m.G0
	r = aO - 16
	m.G0 = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aP {
	case 0:
		goto t
	case 1:
		goto u
	default:
		S = 0
	}
k:
	m.G0 = r + 16
	return S
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6225(m, l0)
	a = m.M
	S = B
	goto k
a:
	Fn6185(m, f)
	a = m.M
	Fn6185(m, e)
	a = m.M
	Fn6185(m, g)
	a = m.M
	R = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == R {
		B = R
		goto b
	}
	aN = m.G1
	Fn6370(m)
	a = m.M
	Fn6214(m, aN+29334, 156, aN+2050)
	a = m.M
	B = R
	goto b
c:
	aM = 0
	e = A
	f = aM
	g = aM
	goto a
f:
	e = P
	f = Q
	g = 0
	goto a
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	bk = m.G30
	bl = m.G31
	if x != 0 {
		goto v
	}
	y = bk
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = y
	goto k
h:
	w = Fn6369(m, b, l)
	a = m.M
	if w < 0 {
		e = b
		f = d
		g = l
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		x = w
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		x = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = w
	goto d
e:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		B = aC
		goto b
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	B = aE
	goto b
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	o = n
	goto e
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	if v == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	a6 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[177])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ao == 0 {
		goto z
	}
	a8 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, K, an)
	a = m.M
	b = a8
A:
	L = 0
	if b != 0 {
		goto B
	}
	e = 0
	f = d
	g = L
	goto a
o:
	ag = m.T0[J].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ag != 0 {
		ai = af
		d = n
		aj = ag
		ak = J
		goto n
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		o = n
		goto e
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = Fn6237(m, ah, a4)
	a = m.M
	if a5 != 0 {
		goto y
	}
	P = 0
	Q = n
	goto f
j:
	a1 = m.G20
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E != a1 {
		goto C
	}
	if ab <= j {
		o = h
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a2+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac < 1073741824 {
		ae = ac
		H = F
		goto p
	}
	I = F
q:
	ai = j + 1
	d = h
	aj = I
	ak = 0
	goto n
u:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	if l2 != 0 {
		goto D
	}
	e = 0
	f = u
	g = Y
	goto a
t:
	aQ = m.G5
	if l2 == aQ {
		goto E
	}
	C = 0
	if l2 == C {
		A = C
		goto c
	}
	aR = m.G1
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+30419)
	a = m.M
	A = C
	goto c
E:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(r))) = T + 91938
		aU = m.G27
		aV = *(*int32)(unsafe.Add(a, uint32(aU)))
		aW = m.Env.PyErr_Format(m, aV, T+11032, r)
		a = m.M
		A = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = m.G20
	if s == aX {
		goto F
	}
	aY = m.G21
	if s != aY {
		goto G
	}
F:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		j = U
		E = s
		h = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	j = U
	E = s
	h = i
	goto j
G:
	D = 0
	t = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if t == D {
		A = D
		goto c
	}
	W = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+112))
	if X == W {
		e = D
		f = t
		g = W
		goto a
	}
	af = -1
	n = t
	J = X
	goto o
D:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa != 0 {
		af = Z
		n = u
		J = aa
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = Z
	E = a0
	h = u
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	I = H
	goto q
C:
	if ab <= j {
		o = h
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(h+j<<2+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		I = G
		goto q
	}
	ae = ad
	H = G
	goto p
z:
	a9 = m.Env.PyObject_GetAttr(m, K, an)
	a = m.M
	b = a9
	goto A
B:
	ap = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[178])))
	N = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[179])))
	bb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, N, bb)
	a = m.M
	if p == 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		k = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
	k = p
r:
	at = Fn6369(m, b, k)
	a = m.M
	if 0 <= at {
		goto I
	}
	e = b
	f = d
	g = k
	goto a
H:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto J
	}
	bc = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ar, bd)
	a = m.M
	if be == 0 {
		e = b
		f = d
		g = L
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	as = Fn6217(m, N)
	a = m.M
	if as == 0 {
		e = b
		f = d
		g = L
		goto a
	}
	k = as
	goto r
I:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if at == 0 {
		x = 0
		goto d
	}
	aw = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[178])))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[180])))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bf, O, bg)
	a = m.M
	if q == 0 {
		goto K
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		l = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	l = q
	goto h
K:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto L
	}
	bh = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, ay, bi)
	a = m.M
	if bj == 0 {
		P = b
		Q = d
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	az = Fn6217(m, O)
	a = m.M
	if az == 0 {
		P = b
		Q = d
		goto f
	}
	l = az
	goto h
v:
	y = bl
	goto w
}
func Fn6389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, x, aN, L, q, N, h, j, O, aO, aP, aQ, P, Q, aR, aS int32
	var R, S, T, U, y, V, aT, W, b, z, B, i, aU, aV, X, aW int32
	var C, Y, D, Z, aa, E, F, ab, ac, aX, aY, aZ, ad, ae, G, af int32
	var A, ag, ah, a0, ai, H, a1, aj, a2, a3, c, k, l, ak, a4, I int32
	var a5, r, al, am, a6, a7, a8, an, n, ao, ap, aq, ar, a9, J, ba int32
	var s, as, at, bb, bc, bd, au, o, av, aw, ax, ay, az, aA, aB, be int32
	var bf, t, u, v, d, e, f, g, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var p, K, bg, aK, w, aL int32
	_ = aQ
	aM = m.G0
	x = aM - 16
	m.G0 = x
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aN != 0 {
		aL = 0
		goto t
	}
	L = 218
	if l2 == 0 {
		p = L
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = 0
	h = m.Env.PySet_New(m, N)
	a = m.M
	if h == N {
		p = L
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if j != 0 {
		goto u
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 91938
	aO = m.G27
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, O+11032, x)
	a = m.M
	P = 0
	t = 218
	u = P
	v = P
d:
	d = t
	e = u
	f = v
	g = 0
a:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if e == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		p = d
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		p = d
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = d
b:
	K = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bg == K {
		w = K
		goto e
	}
	aK = m.G1
	Fn6370(m)
	a = m.M
	Fn6214(m, aK+29334, p, aK+2050)
	a = m.M
	w = K
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6225(m, l0)
	a = m.M
	aL = w
t:
	m.G0 = x + 16
	return aL
u:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = m.G20
	if Q == aR {
		goto v
	}
	aS = m.G21
	if Q != aS {
		goto w
	}
v:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R <= 1073741823 {
		goto x
	}
	b = j
	z = 0
	B = 0
k:
	i = B
l:
	if z != 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = m.G20
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aU != aV {
		goto z
	}
	if X <= i {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aW+i<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if Y < 1073741824 {
		aa = Y
		E = C
		goto m
	}
	F = C
n:
	G = i + 1
	af = F
A:
	A = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = af
	if A == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a0 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[177])))
	H = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aj == 0 {
		goto B
	}
	a2 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, H, ai)
	a = m.M
	c = a2
C:
	k = 0
	l = 219
	if c == k {
		t = l
		u = b
		v = k
		goto d
	}
	ak = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[178])))
	I = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[179])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if r == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		n = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	n = r
o:
	ao = Fn6361(m, c, n)
	a = m.M
	if 0 <= ao {
		goto E
	}
	d = l
	e = b
	f = n
	g = c
	goto a
w:
	T = 218
	U = 0
	y = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if y != 0 {
		goto F
	}
	t = T
	u = 0
	v = U
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	S = 0
	b = j
	z = S
	B = S
	goto k
F:
	V = 0
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	if W == V {
		d = T
		e = y
		f = U
		g = V
		goto a
	}
	b = y
	z = W
	B = -1
	goto k
G:
	t = 218
	u = b
	v = k
	goto d
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		w = h
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		w = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	w = h
	goto e
y:
	ab = m.T0[z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		G = i
		af = ab
		goto A
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto f
	}
	aX = m.G22
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = Fn6237(m, ac, aY)
	a = m.M
	if aZ != 0 {
		goto H
	}
	t = 218
	u = b
	v = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
	F = E
	goto n
z:
	if X <= i {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		F = D
		goto n
	}
	aa = Z
	E = D
	goto m
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	a3 = m.Env.PyObject_GetAttr(m, H, ai)
	a = m.M
	c = a3
	goto C
D:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto I
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, am, a7)
	a = m.M
	if a8 == 0 {
		d = l
		e = b
		f = k
		g = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	an = Fn6217(m, I)
	a = m.M
	if an == 0 {
		d = l
		e = b
		f = k
		g = c
		goto a
	}
	n = an
	goto o
E:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if ao != 0 {
		goto J
	}
	ar = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[178])))
	J = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[180])))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a9, J, ba)
	a = m.M
	if s == 0 {
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		o = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	o = s
q:
	av = Fn6361(m, c, o)
	a = m.M
	if 0 <= av {
		goto L
	}
	d = l
	e = b
	f = o
	g = c
	goto a
c:
	be = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bf = m.Env.PySet_Add(m, h, be)
	a = m.M
	if bf == 0 {
		i = G
		goto l
	}
	goto G
J:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
K:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto M
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, at, bc)
	a = m.M
	if bd == 0 {
		d = l
		e = b
		f = k
		g = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	au = Fn6217(m, J)
	a = m.M
	if au == 0 {
		d = l
		e = b
		f = k
		g = c
		goto a
	}
	o = au
	goto q
L:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if av == 0 {
		i = G
		goto l
	}
	goto c
	goto c
}
func Fn6627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ak, b, al, x, y, E, am, an, h, l, ao, ap, aq, n, F int32
	var g, ar, G, as, H, at, o, au, av, aw, I, J, ax, c, i, z int32
	var ay, K, L, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, p, N int32
	var aK, q, A, O, e, aL, P, aM, Q, aN, aO, d, B, aP, R, S int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, r, a1, C, s, T int32
	var f, a2, a3, U, a4, a5, V, W, X, Y, Z, aa, ab, t, u, v int32
	var ac, ad, ae, af, ag, j, w, ah, ai, aj, k int32
	var a6 int64
	_, _ = aq, aw
	D = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	al = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == D {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+98279, b)
	a = m.M
a:
	aj = m.G1
	Fn6573(m, aj+85064, 67, aj+1816)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
i:
	i = 0
	if c == i {
		t = i
		u = i
		v = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G17
	if z != ay {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K <= 1073741823 {
		goto s
	}
	e = c
d:
	aL = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[184])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if Q == 0 {
		goto t
	}
	aN = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	d = aN
u:
	if d != 0 {
		goto v
	}
	ab = 0
w:
	t = e
	u = 0
	v = ab
c:
	Fn6557(m, u)
	a = m.M
	Fn6557(m, t)
	a = m.M
	Fn6557(m, v)
	a = m.M
	ac = m.G1
	Fn6573(m, ac+85064, 68, ac+1816)
	a = m.M
	j = i
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		k = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		k = j
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = j
	goto b
y:
	ax = m.Env.PyObject_GetAttr(m, g, G)
	a = m.M
	c = ax
	goto i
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
e:
	ar = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[182])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if H == 0 {
		goto y
	}
	at = m.T0[H].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	c = at
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto e
h:
	am = m.G1
	an = Fn6616(m, l3, l1+l2<<2, b+64, b+60, l2, x, am+85637)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < 0 {
		goto z
	}
	if l2 != 0 {
		g = h
		goto e
	}
	if h != 0 {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+98279, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	j = aa
	goto x
l:
	if 1073741823 < A {
		e = q
		goto d
	}
	O = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
	goto d
r:
	az = m.G36
	if z != az {
		goto D
	}
	aA = m.G36
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aC
m:
	if p != 0 {
		goto E
	}
	N = 0
	t = N
	u = c
	v = N
	goto c
s:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	q = c
	A = L
	goto l
D:
	aD = m.G35
	if z == aD {
		aE = m.G35
		aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
		aG = m.T0[aF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aG
		goto m
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[183])))
	aJ = m.Env.PyObject_Format(m, c, aI)
	a = m.M
	p = aJ
	goto m
E:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	A = aK
	goto l
t:
	aO = m.Env.PyObject_GetAttr(m, g, P)
	a = m.M
	d = aO
	goto u
v:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = m.G17
	if B != aP {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R <= 1073741823 {
		goto G
	}
	f = d
f:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = 25
	X = 31
	Y = 2
	Z = 7
	aa = Fn6625(m, b+64, 3, a4+a5+1, V<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(V)>>(uint(Y)%32))&Z|(U<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(U)>>(uint(Y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
	goto w
n:
	if 1073741823 < C {
		f = s
		goto f
	}
	T = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		f = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = s
	goto f
F:
	aQ = m.G36
	if B != aQ {
		goto H
	}
	aR = m.G36
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aT
o:
	if r != 0 {
		goto I
	}
	t = e
	u = d
	v = 0
	goto c
G:
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	C = S
	s = d
	goto n
H:
	aU = m.G35
	if B == aU {
		aV = m.G35
		aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
		aX = m.T0[aW].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aX
		goto o
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[183])))
	a0 = m.Env.PyObject_Format(m, d, aZ)
	a = m.M
	r = a0
	goto o
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	C = a1
	s = r
	goto n
}
func Fn7079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, s, ar, g, G, t, H, u, I, v, J, w, K, x, as int32
	var at, y, L, z, N, A, O, B, P, h, au, av, aw, C, ax, ay int32
	var Q, R, D, S, E, az, T, U, F, c, d, aA, aB, aC, aD, V int32
	var W, aE, X, aF, i, Y, Z, j, aa, ab, k, ac, ad, aG, l, ae int32
	var aH, af, aI, aJ, e, n, aK, aL, aM, o, ag, ah, p, ai, aj, q int32
	var ak, al, r, am, an, ao, f int32
	var ap, aN, aO int64
	_, _ = aw, aM
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	s = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto l
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24710
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, h+98279, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ao = m.G1
	Fn6817(m, ao+78227, 35, ao+2180)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+98279, b+32)
	a = m.M
	goto c
t:
	e = d + 2
	goto a
u:
	e = d + 3
	goto a
b:
	aE = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < X {
		goto v
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = X + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aG = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		f = aG
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = m.G5
	if 1073741823 < ae {
		f = aH
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	aI = m.G5
	if af != 0 {
		f = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aJ = m.G5
	f = aJ
	goto e
p:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto w
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
x:
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if az == 0 {
		e = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto x
	}
	F = T
w:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + F<<2
	d = F
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		e = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto z
	}
	e = d + 1
	goto a
q:
	C = 0
	ax = m.G1
	ay = Fn7073(m, l3, G, b+64, C, b+96, l2, g, ax+78436, C)
	a = m.M
	if ay < C {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	x = 0
	as = m.G1
	at = Fn7073(m, l3, G, b+64, x, b+96, l2, g, as+78436, x)
	a = m.M
	if at < x {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	V = 4
	W = d + V
	if W != V {
		c = c + 16
		d = W
		goto y
	}
	goto b
	goto b
}
func Fn7427(m *base.Module) int32 {
	a := m.M
	var J, b, p, K, q, L, r, N, O, P, Q, R, S, e, T, s int32
	var U, t, V, W, X, Y, Z, aa, f, ab, u, ac, v, ad, ae, af int32
	var ag, ah, ai, g, aj, w, ak, x, al, am, an, ao, ap, aq, h, ar int32
	var y, as, z, at, au, av, aw, ax, ay, i, az, A, aA, B, aB, aC int32
	var aD, aE, aF, aG, j, aH, C, aI, D, aJ, aK, aL, aM, aN, aO, k int32
	var aP, E, aQ, F, aR, aS, aT, aU, aV, aW, l, aX, G, aY, H, aZ int32
	var a0, a1, a2, a3, a4, n, a5, I, d, o, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, R, U, Z, ac, ah, ak, ap, as, ax, aA, aF, aI, aN, aQ, aV
	_, _ = aY, a3
	J = m.G0
	b = J - 144
	m.G0 = b
	p = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	L = m.Env.PyObject_GetOptionalAttr(m, K, q, b+140)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191]))) = r
		T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
		s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
		U = m.Env.PyObject_GetOptionalAttr(m, T, s, b+140)
		a = m.M
		t = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if t != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193]))) = t
			ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
			u = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
			ac = m.Env.PyObject_GetOptionalAttr(m, ab, u, b+140)
			a = m.M
			v = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if v != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195]))) = v
				aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
				w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
				ak = m.Env.PyObject_GetOptionalAttr(m, aj, w, b+140)
				a = m.M
				x = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if x != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197]))) = x
					ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
					y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
					as = m.Env.PyObject_GetOptionalAttr(m, ar, y, b+140)
					a = m.M
					z = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if z != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199]))) = z
						az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
						A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
						aA = m.Env.PyObject_GetOptionalAttr(m, az, A, b+140)
						a = m.M
						B = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if B != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201]))) = B
							aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
							C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
							aI = m.Env.PyObject_GetOptionalAttr(m, aH, C, b+140)
							a = m.M
							D = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if D != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203]))) = D
								aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
								E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
								aQ = m.Env.PyObject_GetOptionalAttr(m, aP, E, b+140)
								a = m.M
								F = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if F != 0 {
									l = m.G1
									*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205]))) = F
									aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
									G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
									aY = m.Env.PyObject_GetOptionalAttr(m, aX, G, b+140)
									a = m.M
									H = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if H != 0 {
										n = m.G1
										*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207]))) = H
										a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208])))
										I = Fn7466(m, a5)
										a = m.M
										*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209]))) = I
										if I != 0 {
											d = m.G1
											o = m.G9
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210]))) = o
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211]))) = o
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212]))) = o
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213]))) = d + 833732
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214]))) = d + 833516
											*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215]))) = d + 833280
											c = 0
										} else {
											c = -1
										}
									} else {
										aZ = m.Env.PyErr_Occurred(m)
										a = m.M
										if aZ != 0 {
										} else {
											*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
											a0 = m.G1
											a1 = m.G15
											a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
											a3 = m.Env.PyErr_Format(m, a2, a0+73342, b+128)
											a = m.M
										}
										a4 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[207]))) = 0
										c = -1
									}
								} else {
									aR = m.Env.PyErr_Occurred(m)
									a = m.M
									if aR != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
										aS = m.G1
										aT = m.G15
										aU = *(*int32)(unsafe.Add(a, uint32(aT)))
										aV = m.Env.PyErr_Format(m, aU, aS+73342, b+112)
										a = m.M
									}
									aW = m.G1
									*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[205]))) = 0
									c = -1
								}
							} else {
								aJ = m.Env.PyErr_Occurred(m)
								a = m.M
								if aJ != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
									aK = m.G1
									aL = m.G15
									aM = *(*int32)(unsafe.Add(a, uint32(aL)))
									aN = m.Env.PyErr_Format(m, aM, aK+73342, b+96)
									a = m.M
								}
								aO = m.G1
								*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[203]))) = 0
								c = -1
							}
						} else {
							aB = m.Env.PyErr_Occurred(m)
							a = m.M
							if aB != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
								aC = m.G1
								aD = m.G15
								aE = *(*int32)(unsafe.Add(a, uint32(aD)))
								aF = m.Env.PyErr_Format(m, aE, aC+73342, b+80)
								a = m.M
							}
							aG = m.G1
							*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[201]))) = 0
							c = -1
						}
					} else {
						at = m.Env.PyErr_Occurred(m)
						a = m.M
						if at != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
							au = m.G1
							av = m.G15
							aw = *(*int32)(unsafe.Add(a, uint32(av)))
							ax = m.Env.PyErr_Format(m, aw, au+73342, b+64)
							a = m.M
						}
						ay = m.G1
						*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[199]))) = 0
						c = -1
					}
				} else {
					al = m.Env.PyErr_Occurred(m)
					a = m.M
					if al != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
						am = m.G1
						an = m.G15
						ao = *(*int32)(unsafe.Add(a, uint32(an)))
						ap = m.Env.PyErr_Format(m, ao, am+73342, b+48)
						a = m.M
					}
					aq = m.G1
					*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[197]))) = 0
					c = -1
				}
			} else {
				ad = m.Env.PyErr_Occurred(m)
				a = m.M
				if ad != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
					ae = m.G1
					af = m.G15
					ag = *(*int32)(unsafe.Add(a, uint32(af)))
					ah = m.Env.PyErr_Format(m, ag, ae+73342, b+32)
					a = m.M
				}
				ai = m.G1
				*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[195]))) = 0
				c = -1
			}
		} else {
			V = m.Env.PyErr_Occurred(m)
			a = m.M
			if V != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
				W = m.G1
				X = m.G15
				Y = *(*int32)(unsafe.Add(a, uint32(X)))
				Z = m.Env.PyErr_Format(m, Y, W+73342, b+16)
				a = m.M
			}
			aa = m.G1
			*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[193]))) = 0
			c = -1
		}
	} else {
		N = m.Env.PyErr_Occurred(m)
		a = m.M
		if N != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			O = m.G1
			P = m.G15
			Q = *(*int32)(unsafe.Add(a, uint32(P)))
			R = m.Env.PyErr_Format(m, Q, O+73342, b)
			a = m.M
		}
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191]))) = 0
		c = -1
	}
	m.G0 = b + 144
	return c
}
func Fn7719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ap, b, aq, u, v, z, w, ar, as, f, r, at, au, av, s int32
	var A, c, aw, d, B, ax, C, ay, D, az, t, aA, aB, aC, E, F int32
	var aD, e, G, H, aE, I, aF, J, aG, aH, g, K, L, aI, N, aJ int32
	var O, aK, aL, j, k, l, n, P, Q, R, S, T, U, aM, aN, h int32
	var V, W, X, Y, Z, aa, ab, ac, aO, ad, ae, aP, aQ, aR, aS, af int32
	var ag, ah, ai, aj, i, ak, x, al, o, p, am, an, ao, q int32
	var aT int64
	_, _, _ = av, aC, aS
	y = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	aq = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aT
	if l3 == y {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 98896
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, t+98279, b+16)
	a = m.M
a:
	ao = m.G1
	Fn7465(m, ao+85592, 1089, ao+1473)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
h:
	G = 1090
	H = 0
	if e != 0 {
		goto s
	}
	k = 0
	l = H
	n = G
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if k == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	if l == 0 {
		i = n
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		i = n
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U == 0 {
		ai = l
		aj = n
		goto k
	}
	i = n
b:
	ak = m.G1
	Fn7465(m, ak+85592, i, ak+1473)
	a = m.M
	x = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == x {
		q = x
		goto c
	}
	o = x
	p = al
l:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		q = o
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		q = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto c
t:
	aD = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	e = aD
	goto h
u:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aw = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[217])))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
v:
	ax = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[218])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if D == 0 {
		goto t
	}
	az = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	e = az
	goto h
f:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	c = s
	goto e
g:
	w = 0
	ar = m.G1
	as = Fn7598(m, l3, l1+l2<<2, b+80, w, b+76, l2, u, ar+85637, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if as < w {
		goto u
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, r+98279, b+48)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
k:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	i = aj
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = m.Env.PyObject_VectorcallMethod(m, aN, b+80, int32(-2147483645), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ab = 1090
	if h == 0 {
		i = ab
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = m.G17
	if ac != aO {
		goto z
	}
	o = h
	p = c
	goto l
s:
	aE = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[219])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if J == 0 {
		goto A
	}
	aG = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	g = aG
B:
	if g == 0 {
		k = e
		l = H
		n = G
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto p
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aI = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[220])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if O == 0 {
		goto C
	}
	aK = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	j = aK
D:
	if j != 0 {
		goto y
	}
	k = 0
	l = g
	n = 1091
	goto i
A:
	aH = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	g = aH
	goto B
C:
	aL = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	j = aL
	goto D
z:
	ad = m.G5
	if h == ad {
		o = ad
		p = c
		goto l
	}
	ae = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, ae+24481, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		i = ab
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 1090
	if ag != 0 {
		i = ah
		goto b
	}
	ai = h
	aj = ah
	goto k
}
func Fn7790(m *base.Module) int32 {
	a := m.M
	var O, b, t, c, k, P, Q, R, S, T, u, l, U, V, W, X int32
	var Y, v, n, Z, aa, ab, ac, ad, w, o, ae, af, ag, ah, ai, x int32
	var h, aj, ak, al, am, an, ao, y, i, ap, z, aq, ar, as, at, A int32
	var j, au, B, av, aw, ax, ay, C, f, az, aA, aB, aC, aD, aE, aF int32
	var D, p, aG, aH, aI, aJ, aK, E, g, aL, aM, aN, aO, aP, aQ, aR int32
	var F, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, G, e, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, H, I, J, r, K int32
	var s, L, N, q int32
	var bf int64
	O = m.G0
	b = O - 96
	m.G0 = b
	t = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = t
		goto b
	}
	k = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	u = Fn7807(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227]))) = u
	if u == 0 {
		goto a
	}
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[224])))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[225])))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	v = Fn7807(m, b+40, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[230]))) = v
	if v == 0 {
		goto a
	}
	n = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	w = Fn7807(m, b+36, b+48, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235]))) = w
	if w == 0 {
		goto a
	}
	o = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[239])))
	x = Fn7807(m, b+32, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	y = Fn7807(m, b+28, b+48, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224])))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	A = Fn7807(m, b+24, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	C = Fn7807(m, b+20, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[255]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	D = Fn7807(m, b+16, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[263])))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[264])))
	E = Fn7807(m, b+12, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[265]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	F = Fn7807(m, b+8, b+48, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	bf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bf
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	G = Fn7807(m, b+4, b+48, a1, a0, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	H = Fn7807(m, b, b+48, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		q = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	r = 0
	if J == r {
		N = r
		goto c
	}
	q = r
b:
	m.G0 = b + 96
	return q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		q = t
		goto b
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		q = s
		goto b
	}
	N = s
	goto c
}
func Fn7836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G25
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+51657)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn7839(m, c)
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
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn7823(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G26
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+64273)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[290])))
	if a2 != a3 {
		goto E
	}
	ag = Fn7836(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G14
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G14
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn7828(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[291])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn7798(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn7822(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn7824(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+58006)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+41043)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+91044, b)
	a = m.M
	v = l
	goto ab
D:
	Fn7824(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn8119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ak, b, al, u, v, D, w, am, an, f, n, ao, ap, aq, o int32
	var E, x, F, ar, y, as, j, G, p, at, au, av, H, I, J, aw int32
	var ax, ay, K, e, az, aA, z, A, L, N, O, P, h, k, Q, R int32
	var c, S, T, U, V, B, aB, W, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, q, d, aN, X, aO, Y, Z, r, s, aa, ab, ac, ad int32
	var ae, i, af, ag, g, t, ah, ai, aj, l int32
	var aP int64
	_, _ = aq, av
	C = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	al = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == C {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52859
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+98279, b)
	a = m.M
a:
	aj = m.G1
	Fn7966(m, aj+52832, 111, aj+1698)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		l = g
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		l = g
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		l = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = g
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		g = i
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		g = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = i
	goto c
k:
	i = 0
	goto d
s:
	ae = m.G1
	Fn7966(m, ae+52832, 113, ae+1698)
	a = m.M
	goto k
e:
	ad = m.G1
	Fn7966(m, ad+52832, 112, ad+1698)
	a = m.M
	g = 0
	goto c
f:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G43
	if az == aA {
		goto t
	}
	h = 0
	k = e
	Q = b + 68
	R = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn7958(m, k, Q, R)
	a = m.M
	if h == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G17
	if B != aB {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		d = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
	d = c
m:
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = 2
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = Fn8120(m, b+64, 3, aO+Y, Z<<25>>31+int32(uint32(Z)>>(uint(Y)%32))&7)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto w
	}
	if 1073741823 < s {
		i = r
		goto d
	}
	aa = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		i = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = r
	goto d
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, J, ax)
	a = m.M
	if ay == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn7969(m, y)
	a = m.M
	if K == 0 {
		goto e
	}
	e = K
	goto f
z:
	if f == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	F = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[293])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[294])))
	as = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ar, y, as)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto f
i:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	x = o
	goto h
j:
	w = 0
	am = m.G1
	an = Fn8112(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, am+52859, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < w {
		goto z
	}
	if l2 != 0 {
		x = f
		goto h
	}
	if f != 0 {
		x = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 52859
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+98279, b+32)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
t:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
C:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	h = A
	k = z
	Q = b + 64
	R = 2
	goto u
v:
	aC = m.G36
	if B != aC {
		goto E
	}
	aD = m.G36
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = aF
o:
	if q == 0 {
		goto s
	}
	d = q
	goto m
E:
	aG = m.G35
	if B == aG {
		aH = m.G35
		aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
		aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		q = aJ
		goto o
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[296])))
	aM = m.Env.PyObject_Format(m, c, aL)
	a = m.M
	q = aM
	goto o
w:
	if 1073741823 < s {
		goto p
	}
	ab = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ac = m.G1
	Fn7966(m, ac+52832, 113, ac+1698)
	a = m.M
	goto k
}
func Fn8137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aC, b, aD, D, E, O, F, aE, aF, i, v, aG, aH, aI, w int32
	var P, j, Q, e, R, x, aJ, aK, aL, S, T, U, aM, aN, V, W int32
	var y, aO, X, Y, Z, c, G, f, d, aP, aQ, aa, aR, H, ab, I int32
	var ac, ad, J, K, ae, af, aS, aT, aU, ag, ah, ai, aj, z, g, ak int32
	var al, aV, am, aW, an, aX, aY, k, ao, aZ, ap, aq, l, n, r, o int32
	var ar, as, at, au, s, t, av, a0, L, A, B, aw, p, q, ax, ay int32
	var h, C, az, aA, aB, u int32
	var a1 int64
	_, _ = aI, aL
	N = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	aD = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == N {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 17289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, x+98279, b)
	a = m.M
a:
	aB = m.G1
	Fn7966(m, aB+17163, 162, aB+1698)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		u = h
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		u = h
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	if aA != 0 {
		u = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = h
	goto c
s:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aM = m.G20
	if U == aM {
		goto t
	}
	aN = m.G21
	if U != aN {
		goto u
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		W = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	W = 0
v:
	Z = 0
	c = j
	G = W
w:
	f = Z
	d = 0
f:
	if G != 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP != aQ {
		goto y
	}
	if aa <= f {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aR+f<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab < 1073741824 {
		ad = ab
		J = H
		goto m
	}
	K = H
n:
	z = f + 1
	g = K
z:
	if d == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	aV = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[298])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if an == 0 {
		goto A
	}
	aX = m.T0[an].(func(*base.Module, int32, int32) int32)(m, g, am)
	a = m.M
	k = aX
B:
	ao = 166
	if k != 0 {
		goto C
	}
	l = 0
	n = g
	r = c
	o = ao
h:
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
	if l == 0 {
		s = n
		t = o
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		s = n
		t = o
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		s = n
		t = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = n
	t = o
e:
	av = m.G1
	Fn7966(m, av+17163, t, av+1698)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	L = a0
	A = 0
	B = s
D:
	if 1073741823 < L {
		p = A
		q = B
		goto i
	}
	aw = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		p = A
		q = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = A
	q = B
i:
	if q == 0 {
		h = p
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		h = p
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = p
	goto b
E:
	if i == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	Q = 0
	e = m.Env.PyList_New(m, Q)
	a = m.M
	if e != 0 {
		goto s
	}
	R = m.G1
	Fn7966(m, R+17163, 164, R+1698)
	a = m.M
	h = Q
	goto b
k:
	if l2 != 1 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	j = w
	goto j
l:
	F = 0
	aE = m.G1
	aF = Fn8112(m, l3, l1+l2<<2, b+64, F, b+76, l2, D, aE+17289, F)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF < F {
		goto E
	}
	if l2 != 0 {
		j = i
		goto j
	}
	if i != 0 {
		j = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 17289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 98896
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, v+98279, b+32)
	a = m.M
	goto a
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto l
u:
	y = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if y == 0 {
		s = 0
		t = 165
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+112))
	if X != 0 {
		Z = -1
		c = y
		G = X
		goto w
	}
	Y = 0
	l = Y
	n = Y
	r = y
	o = 165
	goto h
d:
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
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai <= 1073741823 {
		goto H
	}
	p = e
	q = d
	goto i
x:
	ae = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		z = f
		g = ae
		goto z
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto d
	}
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = Fn7990(m, af, aT)
	a = m.M
	if aU != 0 {
		goto I
	}
	l = 0
	n = d
	r = c
	o = 165
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
	K = J
	goto n
y:
	if aa <= f {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		K = I
		goto n
	}
	ad = ac
	J = I
	goto m
I:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
H:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	L = aj
	A = e
	B = d
	goto D
A:
	aY = m.Env.PyObject_GetAttr(m, g, am)
	a = m.M
	k = aY
	goto B
C:
	aZ = m.Env.PyList_Extend(m, e, k)
	a = m.M
	if aZ == -1 {
		l = k
		n = g
		r = c
		o = ao
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		f = z
		d = g
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		f = z
		d = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = z
	d = g
	goto f
}
func Fn8209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ai, b, aj, w, x, F, y, ak, al, j, t, am, an, ao, u int32
	var G, f, z, A, g, v, ap, aq, ar, H, I, as, J, at, K, au int32
	var av, d, L, N, aw, p, ax, ay, B, az, aA, aB, e, aC, aD, aE int32
	var aF, aG, C, O, P, Q, aH, q, R, S, o, c, T, aI, U, aJ int32
	var V, aK, aL, r, W, X, Y, aM, Z, aN, aa, aO, aP, D, ab, ac int32
	var ad, ae, k, l, n, af, aQ, h, i, ag, ah, s int32
	var aR int64
	_, _ = ao, ar
	E = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == E {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 58049
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, v+98279, b)
	a = m.M
b:
	ad = m.G1
	Fn7966(m, ad+57673, 632, ad+1698)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
c:
	if h == 0 {
		s = i
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		s = i
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = i
	goto d
a:
	Fn7932(m, l)
	a = m.M
	Fn7932(m, k)
	a = m.M
	af = m.G1
	Fn7966(m, af+57673, n, af+1698)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aQ
	i = z
	goto c
j:
	k = ae
	l = 0
	n = A
	goto a
r:
	as = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[299])))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if K == 0 {
		goto s
	}
	au = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, J)
	a = m.M
	d = au
t:
	if d != 0 {
		goto u
	}
	k = 0
	l = g
	n = A
	goto a
v:
	if j == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	z = 0
	A = 634
	g = Fn8133(m, f, z, z)
	a = m.M
	if g != 0 {
		goto r
	}
	ae = 0
	goto j
h:
	if l2 != 1 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	f = u
	goto g
i:
	y = 0
	ak = m.G1
	al = Fn8112(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ak+58049, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < y {
		goto v
	}
	if l2 != 0 {
		f = j
		goto g
	}
	if j != 0 {
		f = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 58049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+98279, b+32)
	a = m.M
	goto b
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
s:
	av = m.Env.PyObject_GetAttr(m, g, J)
	a = m.M
	d = av
	goto t
u:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aw = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[300])))
	ax = m.G5
	if p != ax {
		goto y
	}
	ay = m.G5
	if d != ay {
		goto e
	}
	q = 1
f:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	o = 0
	c = Fn8133(m, f, o, o)
	a = m.M
	if q == o {
		goto z
	}
	T = 635
	if c != 0 {
		goto A
	}
	k = 0
	l = o
	n = T
	goto a
B:
	aH = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(aH != 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if e == 0 {
		ae = d
		goto j
	}
	aC = m.G31
	if e == aC {
		goto m
	}
	aD = m.G30
	if e == aD {
		goto m
	}
	aE = m.G5
	if e != aE {
		goto C
	}
m:
	aF = m.G31
	C = base.B2i32(e == aF)
D:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	Q = 0
	if C < Q {
		k = d
		l = Q
		n = A
		goto a
	}
	q = C
	goto f
y:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = m.G35
	if B == az {
		goto e
	}
	aA = m.G36
	if B != aA {
		goto E
	}
	if d != p {
		goto e
	}
	q = 1
	goto f
E:
	aB = m.G17
	if B != aB {
		goto e
	}
	if d != p {
		goto B
	}
	q = 1
	goto f
C:
	aG = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aG
	goto D
z:
	Y = 637
	if c != 0 {
		goto F
	}
	k = 0
	l = o
	n = Y
	goto a
A:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[301])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto G
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	r = aK
H:
	if r != 0 {
		goto I
	}
	k = c
	l = o
	n = T
	goto a
G:
	aL = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	r = aL
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(W <= 1073741823) {
		h = f
		i = r
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		h = f
		i = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = f
	i = r
	goto c
F:
	aM = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[302])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if aa == 0 {
		goto J
	}
	aO = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	D = aO
K:
	if D != 0 {
		goto L
	}
	k = 0
	l = c
	n = Y
	goto a
J:
	aP = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	D = aP
	goto K
L:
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
	h = f
	i = D
	goto c
}
func Fn8895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 33852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn8843(m, al+33816, 14, al+1735)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 33852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+98279, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[305])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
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
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn8889(m, l3, G, b+64, z, b+80, l2, l, as+33852, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn8889(m, l3, G, b+64, v, b+80, l2, l, an+33852, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn8828(m, c)
	a = m.M
	Y = m.G1
	Fn8843(m, Y+33816, 15, Y+1735)
	a = m.M
	g = 0
	goto n
}
func Fn8906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, F, l, G, s, H, t, I, u, J, v, an, ao, w int32
	var K, x, L, y, N, n, ap, aq, ar, z, as, at, O, P, A, B int32
	var au, C, D, d, e, av, aw, ax, ay, Q, az, R, h, i, f, aA int32
	var S, aB, aC, c, aD, T, U, V, W, X, Y, g, Z, aa, ab, ac int32
	var ad, ae, j, o, aE, aF, aG, p, af, ag, q, ah, ai, r, aj, ak int32
	var al, k int32
	var aH, aI int64
	_, _ = ar, aG
	E = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == E {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 33800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	al = m.G1
	Fn8843(m, al+33764, 28, al+1735)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 33800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+98279, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + B
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[308])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if S == 0 {
		goto w
	}
	aB = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = aB
x:
	if c == 0 {
		goto l
	}
	aD = m.Env.PyObject_SetItem(m, c, i, h)
	a = m.M
	if aD < 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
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
	if i == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		k = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
p:
	O = 3
	P = l2 & O
	if P == O {
		D = l2
		goto y
	}
	A = b + 80 + l2<<2
	B = 0
z:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		goto v
	}
	C = B + 1
	if P^C != 3 {
		A = A + 4
		B = C
		goto z
	}
	D = l2 + C
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + D<<2
	e = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aw != 0 {
		goto B
	}
	j = e + 1
	goto a
q:
	z = 0
	as = m.G1
	at = Fn8889(m, l3, G, b+64, z, b+80, l2, l, as+33800, z)
	a = m.M
	if at < z {
		goto b
	}
	goto p
i:
	if l2 != 3 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = 0
	an = m.G1
	ao = Fn8889(m, l3, G, b+64, v, b+80, l2, l, an+33800, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto j
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto k
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ay == 0 {
		goto u
	}
	Q = e + 4
	if Q != 3 {
		d = d + 16
		e = Q
		goto A
	}
	goto e
w:
	aC = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = aC
	goto x
l:
	Fn8828(m, c)
	a = m.M
	Y = m.G1
	Fn8843(m, Y+33764, 29, Y+1735)
	a = m.M
	g = 0
	goto n
}
func Fn8933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, d, p, f, q, ah, ai, aj, r, ak, al, b, s, t, c, u int32
	var am, an, ao, v, ap, h, aq, ar, as, w, at, x, y, au, av, aw int32
	var ax, z, A, ay, B, C, az, D, aA, E, aB, F, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, k, aM, G, aN, H, I, J, aO, K, L int32
	var aP, aQ, N, aR, O, P, aS, aT, Q, aU, R, S, T, aV, aW, U int32
	var V, aX, W, aY, X, aZ, Y, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, e, Z, ba, aa, ab, ac, i, j, l, ad, g int32
	var bb, bc, ae, n, bd, af, o, be float64
	_, _, _, _ = aj, ao, aK, a8
	ag = m.G0
	d = ag - 80
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if f != 0 {
		goto q
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 38059
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+63452, d)
	a = m.M
d:
	ac = m.G1
	Fn8843(m, ac+2947, 137, ac+1735)
	a = m.M
	g = 0
b:
	m.G0 = d + 80
	return g
l:
	if 1073741823 < l {
		g = j
		goto b
	}
	ad = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = b
	l = i
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
r:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l1
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = f
	b = m.Env.PyObject_VectorcallMethod(m, al, d+72, int32(-2147483646), int32(0))
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto m
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if b == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c != 0 {
		goto s
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u + 38059
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+63452, d+16)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto d
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = m.G35
	if v != ap {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G35
	if h != aq {
		goto u
	}
	bb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ar = m.Env.PyFloat_FromDouble(m, base.F64_add(bb, bc))
	a = m.M
	e = ar
a:
	if e == 0 {
		goto c
	}
	Z = e
v:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	j = Z
	l = ba
	goto l
t:
	aL = m.G36
	if v != aL {
		goto w
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G36
	if k != aM {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(G) {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = aN * (1 - G&3)
	if H != 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I < 1073741824 {
		T = I
		goto n
	}
o:
	Z = c
	goto v
u:
	as = m.G36
	if h != as {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(w) {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = at * (1 - w&3)
	if x != 0 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y <= 1073741823 {
		goto D
	}
	g = b
	goto b
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if aw&1 == 0 {
		goto h
	}
	ax = m.G35
	z = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto h
	}
	ay = m.T0[A].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	e = ay
	goto a
i:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(n, bd))
	a = m.M
	e = av
	goto a
B:
	ae = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(ae, float64(-1)) != 0 {
		n = ae
		goto i
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au != 0 {
		goto c
	}
	n = float64(-1)
	goto i
C:
	n = base.F64_convert_i32_s(x)
	goto i
D:
	i = y + 1
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if B == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto e
	}
	az = m.G41
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	if az != D {
		e = D
		goto a
	}
	aA = m.G41
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < E {
		goto e
	}
	aB = m.G41
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
	if F != 0 {
		goto e
	}
	aC = m.G41
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 43
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aE
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 72
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, aH+98679, d+32)
	a = m.M
	goto c
w:
	a9 = m.Env.PyNumber_Add(m, b, c)
	a = m.M
	e = a9
	goto a
j:
	U = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if U == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto f
	}
	aX = m.G41
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	if aX != W {
		e = W
		goto a
	}
	aY = m.G41
	X = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < X {
		goto f
	}
	aZ = m.G41
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Y
	if Y != 0 {
		goto f
	}
	a0 = m.G41
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 43
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d + 72
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+98679, d+48)
	a = m.M
	goto c
k:
	be = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_add(o, be))
	a = m.M
	e = aW
	goto a
E:
	af = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(af, float64(-1)) != 0 {
		o = af
		goto k
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		goto c
	}
	o = float64(-1)
	goto k
F:
	o = base.F64_convert_i32_s(R)
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	goto o
x:
	aT = m.G35
	if k != aT {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(Q) {
		goto E
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aU * (1 - Q&3)
	if R != 0 {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= S {
		goto o
	}
	T = S
	goto n
p:
	aR = m.G36
	O = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	if O == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto j
	}
	aS = m.T0[P].(func(*base.Module, int32, int32) int32)(m, b, c)
	a = m.M
	e = aS
	goto a
y:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aQ&1 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N <= 1073741823 {
		goto G
	}
	g = b
	goto b
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(J) {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = aO * (1 - J&3)
	if K != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L <= 1073741823 {
		goto I
	}
	g = b
	goto b
H:
	aP = m.Env.PyLong_FromSsize_t(m, K+H)
	a = m.M
	e = aP
	goto a
I:
	i = L + 1
	goto g
G:
	i = N + 1
	goto g
}
func Fn9415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ah, b, ai, u, v, z, aj, ak, h, n, al, am, an, o, A int32
	var c, B, C, ao, ap, e, D, E, p, aq, ar, as, F, G, at, H int32
	var I, au, av, aw, ax, J, q, K, L, ay, w, N, az, aA, i, aB int32
	var aC, aD, O, P, Q, r, x, aE, aF, aG, R, S, aH, aI, d, T int32
	var U, aJ, aK, V, aL, W, aM, aN, aO, aP, j, s, t, X, Y, k int32
	var Z, aa, ab, ac, ad, f, g, ae, af, ag, l int32
	var aQ int64
	var aR float64
	_, _ = an, as
	y = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ai = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == y {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 37228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+98279, b)
	a = m.M
a:
	ag = m.G1
	Fn9254(m, ag+37202, 559, ag+1766)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		l = f
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
	goto d
q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		f = j
		g = c
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		f = j
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	g = c
	goto b
c:
	Z = m.G1
	Fn9254(m, Z+37202, k, Z+1766)
	a = m.M
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab != 0 {
		f = aa
		g = ab
		goto b
	}
	l = aa
	goto d
r:
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[312])))
	if e != H {
		goto s
	}
	q = 1
e:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if q == 0 {
		goto t
	}
	ay = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[315])))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		f = w
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[315])))
	f = aA
	g = c
	goto b
u:
	if h == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
v:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if e != 0 {
		goto r
	}
	k = 560
	goto c
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto f
h:
	aj = m.G1
	ak = Fn9343(m, l3, l1+l2<<2, b+64, b+60, l2, u, aj+37228)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak < 0 {
		goto u
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 37228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+98279, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto h
k:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		k = t
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = t
	goto c
s:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = m.G36
	if I == au {
		av = *(*int32)(unsafe.Add(a, uint32(e)+8))
		q = av & 1
		goto e
	}
	aw = m.G35
	if I == aw {
		aR = *(*float64)(unsafe.Add(a, uint32(e)+8))
		q = base.F64_eq(aR, float64(0))
		goto e
	}
	ax = m.Env.PyObject_RichCompare(m, e, H, int32(2))
	a = m.M
	J = Fn9355(m, ax)
	a = m.M
	if 0 <= J {
		q = J
		goto e
	}
	s = e
	t = 560
	goto k
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		aB = m.G1
		aC = m.G6
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		m.Env.PyErr_SetString(m, aD, aB+46286)
		a = m.M
		k = 562
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	P = b + 68
	Q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[313])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[314])))
	if x != aE {
		goto z
	}
	R = 24
A:
	S = *(*int32)(unsafe.Add(a, uint32(r+R)))
	if S == 0 {
		goto l
	}
	aH = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, P, -2147483646, 0)
	a = m.M
	d = aH
B:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d != 0 {
		goto C
	}
	k = 562
	goto c
l:
	aI = m.Env.PyObject_VectorcallDict(m, r, P, int32(-2147483646), int32(0))
	a = m.M
	d = aI
	goto B
z:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aF&8 == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)+28))
	R = aG
	goto A
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = m.G20
	if aJ != aK {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V <= aL>>1 {
		goto E
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+W<<2)))
	j = aN
n:
	if j != 0 {
		goto q
	}
	s = d
	t = 562
	goto k
D:
	aP = Fn9397(m, d)
	a = m.M
	j = aP
	goto n
E:
	aO = Fn9396(m, d)
	a = m.M
	j = aO
	goto n
}
func Fn9592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, ax, b, ay, z, A, H, B, az, aA, e, s, aB, aC, aD, t int32
	var I, c, aE, J, aF, K, aG, u, aH, aI, aJ, L, N, aK, f, O int32
	var C, P, Q, R, aL, g, S, aM, T, aN, U, aO, aP, i, D, V int32
	var aQ, aR, d, W, X, Y, Z, E, aa, aS, aT, ab, aU, aV, aW, aX int32
	var F, aY, aZ, j, ac, ad, v, k, ae, af, a0, ag, a1, ah, a2, a3 int32
	var h, ai, w, aj, ak, al, l, n, am, an, o, p, q, ao, ap, aq int32
	var ar, as, at, x, y, au, av, aw, r int32
	var a4 int64
	_, _, _ = aD, aJ, aX
	G = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ay = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	if l3 == G {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 19305
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 98896
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, u+98279, b+16)
	a = m.M
a:
	aw = m.G1
	Fn9448(m, aw+19264, 387, aw+741)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
h:
	O = 389
	C = 0
	if f == C {
		am = O
		goto i
	}
	P = m.Env.PyObject_Size(m, f)
	a = m.M
	if P == -1 {
		l = f
		n = O
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if P == 1 {
		goto q
	}
	aL = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[318])))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
r:
	aM = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[319])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if U == 0 {
		goto s
	}
	aO = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	i = aO
t:
	D = 391
	if i != 0 {
		goto u
	}
	V = 0
	ao = V
	ap = D
	aq = g
	ar = V
v:
	Fn9425(m, ao)
	a = m.M
	Fn9425(m, ar)
	a = m.M
	Fn9425(m, aq)
	a = m.M
	as = m.G1
	Fn9448(m, as+19264, ap, as+741)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		r = C
		goto d
	}
	x = at
	y = C
w:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		r = y
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		r = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = y
	goto d
x:
	aK = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	f = aK
	goto h
y:
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	aE = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[317])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if K == 0 {
		goto x
	}
	aG = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	f = aG
	goto h
f:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	c = t
	goto e
g:
	B = 0
	az = m.G1
	aA = Fn9537(m, l3, l1+l2<<2, b+72, B, b+68, l2, z, az+19305, B)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA < B {
		goto y
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 19305
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 98896
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+98279, b+48)
	a = m.M
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto g
c:
	ao = o
	ap = p
	aq = 0
	ar = q
	goto v
i:
	an = 0
	o = an
	p = am
	q = an
	goto c
b:
	o = l
	p = n
	q = 0
	goto c
q:
	a0 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[317])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ah == 0 {
		goto B
	}
	a2 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	h = a2
C:
	ai = 392
	if h == 0 {
		am = ai
		goto i
	}
	w = 0
	aj = Fn9539(m, h, w, w)
	a = m.M
	if aj == w {
		o = h
		p = ai
		q = w
		goto c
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
	x = c
	y = aj
	goto w
s:
	aP = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	i = aP
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	d = m.Env.PyObject_VectorcallMethod(m, aR, b+72, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	E = 0
	if d == E {
		l = E
		n = D
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G17
	if aa == aS {
		goto D
	}
	aT = m.G5
	if d != aT {
		ab = m.G1
		aU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ab + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
		aV = m.G10
		aW = *(*int32)(unsafe.Add(a, uint32(aV)))
		aX = m.Env.PyErr_Format(m, aW, ab+24481, b)
		a = m.M
		o = E
		p = D
		q = d
		goto c
	}
D:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	aY = m.G25
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	j = Fn9439(m, aZ, b+76, -2147483647, F)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	v = 390
	if j == 0 {
		l = F
		n = v
		goto b
	}
	k = 0
	Fn9481(m, j, k, k)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		l = k
		n = v
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		l = k
		n = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = k
	p = v
	q = 0
	goto c
B:
	a3 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	h = a3
	goto C
}
func Fn9996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, at, b, c, x, y, g, z, A, au, u, v, B, C, D, av int32
	var aw, e, E, F, G, H, I, J, K, L, N, O, n, P, o, ax int32
	var ay, az, d, aA, Q, aB, R, aC, aD, f, p, w, aE, aF, h, j int32
	var aG, S, aH, aI, T, aJ, aK, aL, aM, U, q, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, r, s, ag, l, ah, ai, aj, ak, al, am int32
	var an, t, aN, aO, aP, ao, ap, aq, ar, as, k int32
	var aQ int64
	_, _ = az, aP
	i = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == i {
		k = i
		goto b
	}
	x = 1
	if x < l2 {
		goto s
	}
	y = x
t:
	g = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if g != 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		k = i
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		an = i
		goto f
	}
	k = i
b:
	m.G0 = b + 80
	return k
a:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	as = m.G1
	Fn9771(m, as+56550, 1196, as+2156)
	a = m.M
	k = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 56573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+98279, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = an
	goto b
u:
	au = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 == 0 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
v:
	C = 1
	if l2 < C {
		goto x
	}
	D = C
y:
	av = m.G1
	aw = Fn9873(m, l3, l1+l2<<2, b+64, c, b+76, D, u, av+56573, 1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw < 0 {
		goto z
	}
	if 0 < l2 {
		d = e
		goto c
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto A
	}
	F = l2
	G = E
B:
	if e == 0 {
		goto i
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto B
	}
	J = H
A:
	if uint32(l2+6) < 7 {
		d = e
		goto c
	}
	K = J + -1
C:
	if e == 0 {
		goto i
	}
	L = K + 8
	if L != 0 {
		K = L
		goto C
	}
	d = e
c:
	aA = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[322])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if R == 0 {
		goto D
	}
	aC = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aC
E:
	p = 0
	if f == p {
		r = p
		s = p
		goto d
	}
	w = 0
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[323])))
	h = m.Env.PyNumber_Add(m, aF, g)
	a = m.M
	if h == w {
		r = w
		s = w
		goto d
	}
	j = m.Env.PyDict_Copy(m, c)
	a = m.M
	if j != 0 {
		goto F
	}
	r = 0
	s = h
d:
	Fn9747(m, f)
	a = m.M
	Fn9747(m, s)
	a = m.M
	Fn9747(m, r)
	a = m.M
	ag = m.G1
	Fn9771(m, ag+56550, 1197, ag+2156)
	a = m.M
	l = p
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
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
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		k = l
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		k = l
		goto b
	}
	an = l
	goto f
s:
	y = l2
	goto t
j:
	if l2 < 1 {
		goto G
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		d = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	d = n
	goto c
x:
	D = l2
	goto y
z:
	if e == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 56573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+98279, b)
	a = m.M
	goto a
D:
	aD = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aD
	goto E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+64))
	if S == 0 {
		goto H
	}
	aH = m.G1
	aI = m.Env.Py_EnterRecursiveCall(m, aH+15237)
	a = m.M
	if aI != 0 {
		goto e
	}
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, f, h, j)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if T != 0 {
		q = T
		goto n
	}
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ != 0 {
		goto e
	}
	aK = m.G1
	aL = m.G12
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+46857)
	a = m.M
e:
	r = j
	s = h
	goto d
n:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		l = ad
		goto k
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	l = af
	goto k
H:
	U = m.Env.PyObject_Call(m, f, h, j)
	a = m.M
	if U == 0 {
		goto e
	}
	q = U
	goto n
}
